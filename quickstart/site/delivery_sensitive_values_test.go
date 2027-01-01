package site

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/goliatone/go-admin/admin"
	router "github.com/goliatone/go-router"
)

// contextViews is a template that prints all it gets.
type contextViews struct{}

func (contextViews) Load() error { return nil }

func (contextViews) Render(w io.Writer, _ string, bind any, _ ...string) error {
	_, err := fmt.Fprint(w, bind)
	return err
}

func needsContentValueHider(t *testing.T) {
	t.Helper()
	if _, ok := any((*admin.Admin)(nil)).(contentValueHider); !ok {
		t.Skip("root module predates public answers without sensitive values")
	}
}

// Anybody can ask a website for the context of its templates in JSON. The templates
// themselves get everything, because they decide what they show.
func TestSiteJSONHasNoSensitiveValues(t *testing.T) {
	needsContentValueHider(t)
	const stored = "hidden-value"
	for name, host := range map[string]struct {
		withAdmin bool
		channel   string
	}{"with an admin": {true, ""}, "without an admin": {false, "default"}} {
		t.Run(name, func(t *testing.T) {
			text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
			content := admin.NewInMemoryContentService()
			if _, err := content.CreateBlockDefinition(t.Context(), admin.CMSBlockDefinition{
				ID: "card", Name: "Card", Slug: "card", Type: "card", Status: "active", Channel: host.channel,
				Schema: map[string]any{"type": "object", "properties": map[string]any{"title": text, "code": secret}},
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := content.CreateContentType(t.Context(), admin.CMSContentType{
				ID: "post-type", Name: "Post", Slug: "post", Channel: host.channel,
				Schema: map[string]any{"type": "object", "properties": map[string]any{"path": text, "note": text, "token": secret}},
				Capabilities: map[string]any{"delivery": map[string]any{
					"enabled": true, "kind": "hybrid", "routes": map[string]any{"list": "/posts", "detail": "/posts/:slug"},
					"templates": map[string]any{"list": "site/posts", "detail": "site/post"},
				}},
			}); err != nil {
				t.Fatal(err)
			}
			for _, status := range []string{"published", "draft"} {
				if _, err := content.CreateContent(t.Context(), admin.CMSContent{
					ID: "post-" + status, Title: "Shown " + status, Slug: status, Locale: "en", Status: status, ContentType: "post", ContentTypeSlug: "post",
					Data: map[string]any{
						"path": "/posts/" + status, "summary": "Shown summary", "note": "a note for the admin", "token": stored + " token",
						"blocks": []any{map[string]any{"_type": "card", "title": "Shown card", "code": stored + " code"}},
					},
				}); err != nil {
					t.Fatal(err)
				}
			}
			var adm *admin.Admin
			link, preview := "", admin.NewPreviewService("a secret of this host")
			if host.withAdmin {
				// Released root modules lack the field, so JSON names it.
				var cfg admin.Config
				err := json.Unmarshal([]byte(`{"show_sensitive_values": true}`), &cfg)
				if err != nil {
					t.Fatal(err)
				}
				cfg.BasePath, cfg.DefaultLocale, cfg.PreviewSecret = "/admin", "en", "a secret of this host"
				if adm, err = admin.New(cfg, admin.Dependencies{}); err != nil {
					t.Fatal(err)
				}
				if _, err = adm.RegisterPanel("posts", adm.Panel("posts").WithRepository(admin.NewMemoryRepository()).FormFields(admin.Field{Name: "note", Type: "password"})); err != nil {
					t.Fatal(err)
				}
				token, err := preview.Generate("posts", "post-draft", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				link = "/posts/draft?preview_token=" + token
			}
			server := router.NewFiberAdapter(func(*fiber.App) *fiber.App { return fiber.New(fiber.Config{Views: contextViews{}}) })
			if err := RegisterSiteRoutes(server.Router(), adm, admin.Config{DefaultLocale: "en"}, SiteConfig{}, WithDeliveryServices(content, content)); err != nil {
				t.Fatal(err)
			}
			server.Init()
			ask := func(address, accept string) (int, string) {
				t.Helper()
				request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
				request.Header.Set("Accept", accept)
				answer, err := server.WrappedRouter().Test(request, -1)
				if err != nil {
					t.Fatal(err)
				}
				defer closeResponseBody(t, answer)
				body, err := io.ReadAll(answer.Body)
				if err != nil {
					t.Fatal(err)
				}
				return answer.StatusCode, string(body)
			}
			for _, path := range []string{"/posts/published", "/posts", link} {
				if path == "" {
					continue
				}
				mark := "?"
				if strings.Contains(path, "?") {
					mark = "&"
				}
				for address, accept := range map[string]string{path: "application/json", path + mark + "format=json": "text/html"} {
					status, body := ask(address, accept)
					if status != http.StatusOK || !strings.Contains(body, "Shown summary") || !strings.Contains(body, "Shown card") {
						t.Errorf("%s: %d %s", address, status, body)
					}
					if strings.Contains(body, stored) || strings.Contains(body, "_hidden") {
						t.Errorf("%s has secrets or says where they are: %s", address, body)
					}
					if strings.Contains(body, "a note for the admin") == host.withAdmin {
						t.Errorf("%s does not do what the panel says about the note: %s", address, body)
					}
				}
				if status, body := ask(path, "text/html"); status != http.StatusOK || !strings.Contains(body, stored+" token") || !strings.Contains(body, stored+" code") {
					t.Errorf("the template of %s lacks values: %d %s", path, status, body)
				}
			}
		})
	}
}

// Without its definitions nobody knows what an entry has to hide.
func TestSiteJSONDoesNotGuessWithoutTheCMS(t *testing.T) {
	needsContentValueHider(t)
	content := admin.NewInMemoryContentService()
	runtime := newDeliveryRuntime(ResolveSiteConfig(admin.Config{DefaultLocale: "en"}, SiteConfig{}), nil, content, &errorContentTypeService{err: http.ErrServerClosed})
	entry := admin.CMSContent{ID: "1", Title: "Shown", ContentTypeSlug: "post", Data: map[string]any{"token": "hidden-value"}}
	if shown, err := runtime.withoutSensitiveValues(t.Context(), &deliveryResolution{Record: &entry}); err == nil {
		t.Errorf("expected an error, got %+v", shown)
	}
}
