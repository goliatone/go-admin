package quickstart

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	fiber "github.com/gofiber/fiber/v2"
	"github.com/goliatone/go-admin/admin"
	"github.com/goliatone/go-admin/pkg/client"
	fggate "github.com/goliatone/go-featuregate/gate"
	router "github.com/goliatone/go-router"
)

type cmsFeatureGate struct{}

func (cmsFeatureGate) Enabled(_ context.Context, key string, _ ...fggate.ResolveOption) (bool, error) {
	return key == string(admin.FeatureCMS) || key == string(admin.FeatureCommands), nil
}

// secretSite is an example admin with pages and data addresses.
type secretSite struct {
	adm    *admin.Admin
	server router.Server[*fiber.App]
	repos  map[string]*admin.MemoryRepository
}

func newSecretSite(t *testing.T, show bool, register ...func(*admin.Admin)) secretSite {
	t.Helper()
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })
	cfg := NewAdminConfig("/admin", "Secrets", "en")
	cfg.AuthConfig = &admin.AuthConfig{AllowUnauthenticatedRoutes: true}
	showSensitiveValues(t, show)(&cfg)
	adm, err := admin.New(cfg, admin.Dependencies{FeatureGate: cmsFeatureGate{}, Authorizer: allowAllQuickstartAuthorizer{}})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	if _, ok := any(adm).(storedEntryValues); !ok {
		t.Skip("root module predates hidden values")
	}
	t.Cleanup(adm.Commands().Close)
	if err = adm.RegisterModule(admin.NewContentTypeBuilderModule()); err != nil {
		t.Fatalf("register module: %v", err)
	}
	document := func(properties map[string]any) map[string]any {
		return map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": properties}
	}
	if _, err = adm.ContentService().CreateBlockDefinition(context.Background(), admin.CMSBlockDefinition{
		ID: "card", Name: "Card", Slug: "card", Type: "card", Status: "active", Schema: document(storedValueFields()),
	}); err != nil {
		t.Fatalf("create block definition: %v", err)
	}
	entry := storedValueSchema()
	entry["$schema"] = document(nil)["$schema"]
	field := func(name, kind string) admin.Field { return admin.Field{Name: name, Label: name, Type: kind} }
	site := secretSite{adm: adm, repos: map[string]*admin.MemoryRepository{}}
	for name, panel := range map[string]*admin.PanelBuilder{
		"sites": (&admin.PanelBuilder{}).FormSchema(entry).
			DetailFields(field("title", "text"), field("password", "text"), field("vault", "text"), field("login", "text"), field("rows", "text")),
		"stories": (&admin.PanelBuilder{}).FormSchema(document(map[string]any{
			"title": map[string]any{"type": "string"},
			"sections": map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "x-formgen": map[string]any{
				"widget": "block-library-picker", "component.name": "block-library-picker",
			}},
		})).DetailFields(field("title", "text"), field("sections", "text")),
		"accounts": (&admin.PanelBuilder{}).FormFields(field("title", "text"), field("password", "password")).
			DetailFields(field("title", "text"), field("password", "text")),
	} {
		site.repos[name] = admin.NewMemoryRepository()
		if _, err = adm.RegisterPanel(name, panel.WithRepository(site.repos[name]).ListFields(field("title", "text"))); err != nil {
			t.Fatalf("register panel: %v", err)
		}
	}
	for _, panels := range register {
		panels(adm)
	}
	views, err := NewViewEngine(client.Templates(), WithViewReload(false), WithViewTemplateFuncs(DefaultTemplateFuncs(WithTemplateBasePath(cfg.BasePath))))
	if err != nil {
		t.Fatalf("create views: %v", err)
	}
	site.server = router.NewFiberAdapter(func(*fiber.App) *fiber.App {
		return fiber.New(fiber.Config{Immutable: true, Views: views, ErrorHandler: NewFiberErrorHandler(adm, cfg, true), DisableStartupMessage: true})
	})
	if err = RegisterContentEntryUIRoutes(site.server.Router(), cfg, adm, nil); err != nil {
		t.Fatalf("register pages: %v", err)
	}
	if err = adm.Initialize(site.server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}
	return site
}

func (s secretSite) send(t *testing.T, method, path string, body any) (int, string) {
	t.Helper()
	text := &bytes.Buffer{}
	if body != nil {
		if err := json.NewEncoder(text).Encode(body); err != nil {
			t.Fatalf("write request: %v", err)
		}
	}
	request := httptest.NewRequestWithContext(context.Background(), method, path, text)
	request.Header.Set("Content-Type", "application/json")
	response, err := s.server.WrappedRouter().Test(request, 60000)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer closeResponseBody(t, response)
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return response.StatusCode, string(answer)
}

func (s secretSite) stored(t *testing.T, panel string) map[string]any {
	t.Helper()
	record, err := s.repos[panel].Get(context.Background(), "1")
	if err != nil {
		t.Fatalf("get record: %v", err)
	}
	return deepCloneAnyMap(record)
}

func TestAdminKeepsSecretsOnTheServer(t *testing.T) {
	card := storedValues("card")
	card["_type"] = "card"
	entries := map[string]map[string]any{
		"sites":    storedValueEntry(),
		"stories":  {"title": "Story", "locale": "en", "sections": []any{card, map[string]any{"_type": "card", "title": "Plain"}}},
		"accounts": {"title": "Account", "locale": "en", "password": secretWord},
	}
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show %v", show), func(t *testing.T) { expectSecretsOf(t, entries, show) })
	}
}

func expectSecretsOf(t *testing.T, entries map[string]map[string]any, show bool) {
	t.Helper()
	site := newSecretSite(t, show)
	for panel, entry := range entries {
		if _, err := site.repos[panel].Create(context.Background(), deepCloneAnyMap(entry)); err != nil {
			t.Fatalf("seed entry: %v", err)
		}
		before, page, api := site.stored(t, panel), "/admin/content/"+panel, "/admin/api/panels/"+panel
		for path, hasSecrets := range map[string]bool{
			page: false, page + "/new": false, page + "/1/edit": show, api: show, api + "/1": show,
			page + "/1": show && panel != "stories", // It lists blocks by their titles.
		} {
			status, answer := site.send(t, http.MethodGet, path, nil)
			if status != http.StatusOK || !strings.Contains(answer, "title") {
				t.Fatalf("show %v: expected %s, got status %d: %s", show, path, status, answer)
			}
			if strings.Contains(answer, secretWord) != hasSecrets {
				t.Errorf("show %v: expected secrets in %s: %v, got: %s", show, path, hasSecrets, answer)
			}
		}

		// A client reads an entry, changes something, and sends all of it back.
		_, answer := site.send(t, http.MethodGet, api+"/1", nil)
		read := struct {
			Data map[string]any `json:"data"`
		}{}
		if err := json.Unmarshal([]byte(answer), &read); err != nil {
			t.Fatalf("read entry: %v", err)
		}
		for name := range read.Data {
			if _, ok := before[name]; !ok && name != entryHiddenKeyForTest {
				delete(read.Data, name) // Notes of the admin, such as which actions there are.
			}
		}
		read.Data["title"], before["title"] = "After", "After"
		status, answer := site.send(t, http.MethodPut, api+"/1", read.Data)
		if status != http.StatusOK || strings.Contains(answer, secretWord) != show {
			t.Errorf("show %v: expected the answer of %s to have secrets: %v, got status %d: %s", show, api, show, status, answer)
		}
		expectEntry(t, fmt.Sprintf("show %v: %s", show, panel), site.stored(t, panel), before)

		created := maps.Clone(entry)
		if status, answer = site.send(t, http.MethodPost, api, created); status >= http.StatusBadRequest || strings.Contains(answer, secretWord) != show {
			t.Errorf("show %v: expected the answer to a new entry to have secrets: %v, got status %d: %s", show, show, status, answer)
		}
	}
}

// Content types and blocks can be there for one channel only, but their entries are
// found in all of them. So the channel of a request must never show more of an entry.
func TestAdminKeepsSecretsInEveryChannel(t *testing.T) {
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show %v", show), func(t *testing.T) { expectSecretsInEveryChannel(t, show) })
	}
}

func expectSecretsInEveryChannel(t *testing.T, show bool) {
	t.Helper()
	ctx := context.Background()
	site := newSecretSite(t, show, func(adm *admin.Admin) {
		title := admin.Field{Name: "title", Label: "Title", Type: "text"}
		if _, err := adm.RegisterPanel("content", (&admin.PanelBuilder{}).WithRepository(admin.NewCMSContentRepository(adm.ContentService())).ListFields(title).FormFields(title)); err != nil {
			t.Fatalf("register panel: %v", err)
		}
		// Each type and its block have the same number as its entry.
		for i, channel := range []string{"", "staging"} {
			seedTale(t, adm, admin.WithContentChannel(ctx, channel), channel, fmt.Sprint(i+1))
		}
	})
	for _, entry := range []struct{ panel, id string }{{"tale-1", "1"}, {"tale-2@staging", "2"}, {"content", "1"}, {"content", "2"}} {
		for _, channel := range []string{"", "staging", "unknown"} {
			query := "?locale=en&channel=" + channel
			page, api := "/admin/content/"+entry.panel+"/"+entry.id, "/admin/api/panels/"+entry.panel
			inPages := show && entry.panel != "content" // Its pages have no field for them.
			for path, hasSecrets := range map[string]bool{
				page + query: inPages, page + "/edit" + query: inPages, api + "/" + entry.id + query: show,
				api + query: show && channel == "", // Entries without a field of this name are left out of the list.
			} {
				status, answer := site.send(t, http.MethodGet, path, nil)
				if status != http.StatusOK {
					t.Fatalf("show %v: expected %s, got status %d: %s", show, path, status, answer)
				}
				if strings.Contains(answer, secretWord) != hasSecrets {
					t.Errorf("show %v: expected secrets in %s: %v, got: %s", show, path, hasSecrets, answer)
				}
			}
		}
	}

	// The form of the other channel keeps what it does not show.
	path := "/admin/content/tale-2"
	_, form := site.send(t, http.MethodGet, path+"/2/edit?locale=en&channel=staging", nil)
	values := submittedByForm(t, form)
	values.Set("title", "After")
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, path+"/2?locale=en&channel=staging", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := site.server.WrappedRouter().Test(request, 60000)
	if err != nil {
		t.Fatalf("save form: %v", err)
	}
	defer closeResponseBody(t, response)
	if response.StatusCode != http.StatusFound {
		t.Fatalf("expected the form to be saved, got status %d", response.StatusCode)
	}
	stored, err := site.adm.ContentService().Content(ctx, "2", "en")
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	got := struct {
		Blocks []map[string]any `json:"blocks"`
		Pass   any              `json:"pass"`
	}{}
	if err = json.Unmarshal([]byte(jsonForTest(t, stored.Data)), &got); err != nil {
		t.Fatalf("read entry: %v", err)
	}
	for _, block := range got.Blocks {
		delete(block, "_schema") // Every save notes the version of the block.
	}
	if want := taleForTest("2"); stored.Title != "After" || jsonForTest(t, got) != jsonForTest(t, want) {
		t.Errorf("show %v: expected the new title and %s, got %q and %s", show, jsonForTest(t, want), stored.Title, jsonForTest(t, got))
	}
}

func taleForTest(number string) map[string]any {
	return map[string]any{"pass": secretWord, "blocks": []any{
		map[string]any{"_type": "box-" + number, "title": "Box", "token": secretWord},
	}}
}

func seedTale(t *testing.T, adm *admin.Admin, ctx context.Context, channel, number string) {
	t.Helper()
	text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
	document := func(properties map[string]any) map[string]any {
		return map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": properties}
	}
	if _, err := adm.ContentService().CreateBlockDefinition(ctx, admin.CMSBlockDefinition{
		ID: "box-" + number, Name: "Box", Slug: "box-" + number, Type: "box-" + number, Status: "active", Channel: channel, Schema: document(map[string]any{"title": text, "token": secret}),
	}); err != nil {
		t.Fatalf("create block definition: %v", err)
	}
	kind, err := adm.ContentTypeService().CreateContentType(ctx, admin.CMSContentType{
		Name: "Tale", Slug: "tale-" + number, Status: "active", Channel: channel, Schema: document(map[string]any{
			"title": text, "pass": secret,
			"blocks": map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "x-formgen": map[string]any{"widget": "block-library-picker"}},
		}),
	})
	if err != nil {
		t.Fatalf("create content type: %v", err)
	}
	if _, err = admin.NewDynamicPanelFactory(adm).CreatePanelFromContentType(ctx, kind); err != nil {
		t.Fatalf("create panel: %v", err)
	}
	if _, err = adm.ContentService().CreateContent(ctx, admin.CMSContent{
		Title: "Tale", Slug: "tale-" + number, Locale: "en", Status: "draft", ContentType: "tale-" + number, ContentTypeSlug: "tale-" + number, Data: taleForTest(number),
	}); err != nil {
		t.Fatalf("create entry: %v", err)
	}
}
