package site

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin"
	"github.com/goliatone/go-cms/content"
	router "github.com/goliatone/go-router"
)

type allowEveryone struct{}

func (allowEveryone) Can(context.Context, string, string) bool { return true }

// A client of the data API reads a website entry, changes its title, and sends all
// of it back. Its record has the values of an entry several times.
func TestWebsiteSecretsStayOnTheServer(t *testing.T) {
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show %v", show), func(t *testing.T) { expectWebsiteSecrets(t, show) })
	}
}

func expectWebsiteSecrets(t *testing.T, show bool) {
	t.Helper()
	f := newPublicationFixture(t)
	f.ac.Locale = "en"
	ctx := f.ac.Context
	var cfg admin.Config
	webcheck(t, json.Unmarshal(fmt.Appendf(nil, `{"show_sensitive_values": %v}`, show), &cfg))
	cfg.BasePath, cfg.Title, cfg.DefaultLocale = "/ops", "Example", "en"
	cfg.AuthConfig = &admin.AuthConfig{AllowUnauthenticatedRoutes: true}
	adm, e := admin.New(cfg, admin.Dependencies{Authorizer: allowEveryone{}})
	webcheck(t, e)
	if _, ok := any(adm).(interface {
		HideEntryValues(ctx context.Context, panel *admin.Panel, schema, uiSchema, record map[string]any) (map[string]any, error)
	}); !ok {
		t.Skip("root module predates hidden values")
	}
	text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
	object := func(properties map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": properties}
	}
	id := f.cfg.Publication.Scope.ContentTypes[0]
	typ := admin.CMSContentType{ID: id.String(), Name: "Guide", Slug: "guide", Status: "active", Capabilities: map[string]any{"panel_slug": "guides"}, Schema: object(map[string]any{
		"title": text, "body": text, "token": secret, "login": object(map[string]any{"user": text, "pass": secret}),
		"rows": map[string]any{"type": "array", "items": object(map[string]any{"name": text, "pin": secret})},
	})}
	panel, e := admin.NewDynamicPanelFactory(adm).CreatePanelFromContentType(ctx, &typ)
	webcheck(t, e)
	def := f.cfg.Types[id]
	def.Panel = panel
	f.cfg.Types[id] = def
	p, e := OpenPublishing(ctx, f.cfg)
	webcheck(t, e)
	webcheck(t, p.BindPanels())
	server := router.NewHTTPServer()
	webcheck(t, adm.Initialize(server.Router()))

	values := func(locale string) map[string]any {
		return map[string]any{
			"body": "Body " + locale, "path": "/guide", "image": "/help/logo.png", "related": "/help/fr/other#start",
			"token": "hidden-value " + locale, "login": map[string]any{"user": "ada", "pass": "hidden-value pass " + locale, "legacy": "kept"},
			"rows": []any{map[string]any{"name": "a", "pin": "hidden-value a " + locale}, map[string]any{"name": "b", "pin": "hidden-value b " + locale}},
		}
	}
	snapshot := content.ContentVersionSnapshot{}
	for _, locale := range []string{"en", "fr"} {
		snapshot.Translations = append(snapshot.Translations, content.ContentVersionTranslationSnapshot{Locale: locale, Title: "Title " + locale, Content: values(locale)})
	}
	row, e := panel.Create(f.ac, map[string]any{"slug": "guide", "snapshot": snapshot})
	webcheck(t, e)
	address := "/ops/api/panels/guides/" + websiteField[string](t, row, "id")

	send := func(method, path string, body map[string]any) map[string]any {
		t.Helper()
		encoded, encodeErr := json.Marshal(body)
		webcheck(t, encodeErr)
		request := httptest.NewRequestWithContext(ctx, method, path+"?locale=en&csrf=ok", bytes.NewReader(encoded))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", "https://example.org")
		response := httptest.NewRecorder()
		server.WrappedRouter().ServeHTTP(response, request)
		if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "hidden-value") != show {
			t.Fatalf("expected %s %s to show secrets: %v, got status %d: %s", method, path, show, response.Code, response.Body)
		}
		answer := map[string]any{}
		webcheck(t, json.Unmarshal(response.Body.Bytes(), &answer))
		if method == http.MethodPut {
			return answer
		}
		return websiteField[map[string]any](t, answer, "data")
	}
	stored := func() map[string]map[string]any {
		t.Helper()
		out := map[string]map[string]any{}
		for _, locale := range []string{"en", "fr"} {
			ac := f.ac
			ac.Locale = locale
			record, readErr := panel.Get(ac, websiteField[string](t, row, "id"))
			webcheck(t, readErr)
			out[locale] = maps.Clone(websiteField[map[string]any](t, record, "content"))
			out[locale]["title"] = record["title"]
		}
		return out
	}
	expect := func(want map[string]map[string]any) {
		t.Helper()
		got, gotErr := json.Marshal(stored())
		webcheck(t, gotErr)
		wanted, wantErr := json.Marshal(want)
		webcheck(t, wantErr)
		if string(got) != string(wanted) {
			t.Fatalf("expected %s, got %s", wanted, got)
		}
	}
	before := stored()

	read := send(http.MethodGet, address, nil)
	translations := websiteField[[]any](t, websiteField[map[string]any](t, read, "snapshot"), "translations")
	translation, ok := translations[0].(map[string]any)
	if !ok {
		t.Fatalf("unexpected translation %v", translations[0])
	}
	translation["title"] = "Changed"
	read["title"] = "Changed"
	saved := send(http.MethodPut, address, read)
	before["en"]["title"] = "Changed"
	expect(before)

	// Forms send only the fields of one language.
	form := map[string]any{"revision": saved["revision"], "expected": saved["expected"], "editor_fields": map[string]any{
		"title": "Form", "body": "New", "login": map[string]any{"user": "eve"}, "token": nil,
	}}
	saved = send(http.MethodPut, address, form)
	before["en"]["title"], before["en"]["body"] = "Form", "New"
	delete(before["en"], "token")
	before["en"]["login"] = map[string]any{"user": "eve"}
	if !show { // The client did not know that there is more.
		before["en"]["login"] = map[string]any{"user": "eve", "pass": "hidden-value pass en"}
	}
	expect(before)

	saved = send(http.MethodPost, "/ops/api/panels/guides/actions/submit", map[string]any{"id": row["id"], "revision": saved["revision"], "expected": saved["expected"]})
	send(http.MethodPost, "/ops/api/panels/guides/actions/publish", map[string]any{"id": row["id"], "revision": saved["revision"], "expected": saved["expected"]})
	expect(before)
}
