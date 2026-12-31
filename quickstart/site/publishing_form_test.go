package site

import (
	"html"
	"io"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	fiber "github.com/gofiber/fiber/v3"
	"github.com/goliatone/go-admin/admin"
	"github.com/goliatone/go-admin/pkg/client"
	"github.com/goliatone/go-admin/quickstart"
	cms "github.com/goliatone/go-cms"
	"github.com/goliatone/go-cms/content"
)

func TestWebsiteFrameSandbox(t *testing.T) {
	w := httptest.NewRecorder()
	privateHeaders(w)
	csp := w.Header().Get("Content-Security-Policy")
	if !strings.HasPrefix(csp, "sandbox allow-same-origin;") || !strings.Contains(csp, "default-src 'none'") {
		t.Fatalf("unexpected private sandbox: %s", csp)
	}
	for _, name := range []string{"editor", "builds"} {
		data, err := fs.ReadFile(client.Templates(), "resources/website/"+name+".html")
		webcheck(t, err)
		frame := regexp.MustCompile(`<iframe\b[^>]*>`).Find(data)
		if !strings.Contains(string(frame), ` sandbox="allow-same-origin"`) {
			t.Errorf("%s frame must preserve the session without script privileges: %s", name, frame)
		}
	}
}

// Follow the actual schema form action. No locale cookie or language header
// should be necessary to create a translation selected on the New page.
func TestWebsiteCreateLocale(t *testing.T) {
	f := newPublicationFixture(t)
	settings := cms.DefaultConfig()
	settings.Features.Versioning = true
	settings.I18N.DefaultLocaleRequired = false
	module, e := cms.New(settings, cms.WithBunDB(f.db))
	webcheck(t, e)
	cfg := admin.Config{BasePath: "/ops", Title: "Guide", DefaultLocale: "en"}
	adm, e := admin.New(cfg, admin.Dependencies{})
	webcheck(t, e)
	schema := map[string]any{
		"type": "object", "properties": map[string]any{
			"title":      map[string]any{"type": "string"},
			"slug":       map[string]any{"type": "string"},
			"body":       map[string]any{"type": "string", "x-formgen:widget": "textarea"},
			"sections":   map[string]any{"type": "string", "x-formgen:widget": "textarea"},
			"references": map[string]any{"type": "string", "x-formgen:widget": "textarea"},
		},
		"required": []any{"title", "slug"},
	}
	_, e = f.db.NewUpdate().Model(&content.ContentType{ID: f.cfg.Publication.Scope.ContentTypes[0], Schema: schema}).Column("schema").WherePK().Exec(t.Context())
	webcheck(t, e)
	panel, e := adm.RegisterPanel("guides", adm.Panel("guides").WithRepository(admin.NewMemoryRepository()).FormSchema(schema))
	webcheck(t, e)
	config := f.cfg
	config.CMS = module
	id := config.Publication.Scope.ContentTypes[0]
	typ := config.Types[id]
	typ.Panel = panel
	config.Types[id] = typ
	service, e := OpenPublishing(f.ac.Context, config)
	webcheck(t, e)
	webcheck(t, service.BindPanels())
	views, e := quickstart.NewFiberV3ViewEngine(client.Templates(), quickstart.WithViewAdmin(adm), quickstart.WithViewBasePath(cfg.BasePath))
	webcheck(t, e)
	server, routes := quickstart.NewFiberV3Server(views, cfg, adm, false, quickstart.WithFiberV3Logger(false), quickstart.WithFiberV3Middleware(func(c fiber.Ctx) error { c.SetContext(f.ac.Context); return c.Next() }), quickstart.WithFiberV3ErrorHandler(func(c fiber.Ctx, err error) error { return c.Status(500).SendString(err.Error()) }))
	webcheck(t, quickstart.RegisterContentEntryUIRoutes(routes, cfg, adm, nil))
	server.Init()
	request := func(method, path, body string) (int, string, string) {
		req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", "https://example.org")
		resp, e := server.WrappedRouter().Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
		webcheck(t, e)
		defer func() { webcheck(t, resp.Body.Close()) }()
		raw, e := io.ReadAll(resp.Body)
		webcheck(t, e)
		return resp.StatusCode, string(raw), resp.Header.Get("Location")
	}
	code, form, _ := request("GET", "/ops/content/guides/new?locale=fr", "")
	action := regexp.MustCompile(`action="(/ops/content/guides[^"]*)"`).FindStringSubmatch(form)
	if code != 200 || len(action) != 2 || action[1] != "/ops/content/guides?locale=fr" || !strings.Contains(form, "Create entry") {
		t.Fatalf("new form %d %q %.250s", code, action, form)
	}
	code, body, location := request("POST", action[1], url.Values{"slug": {"livres"}, "title": {"Livres"}, "csrf": {"ok"}}.Encode())
	if code < 300 || code >= 400 || !strings.Contains(location, "locale=fr") {
		t.Fatalf("create %d %s %.250s", code, location, body)
	}
	code, form, _ = request("GET", location, "")
	if code != 200 || !strings.Contains(form, "Livres") || !strings.Contains(form, "Save draft") {
		t.Fatalf("reopen %d %.250s", code, form)
	}
	edit := regexp.MustCompile(`action="(/ops/content/guides/[^"]*)"`).FindStringSubmatch(form)
	if len(edit) != 2 || !strings.Contains(edit[1], "locale=fr") {
		t.Fatal("edit lost locale", edit)
	}
	markdown := "# Mes livres\n\n    une ligne\n</textarea><b>texte</b>\n"
	values := url.Values{"csrf": {"ok"}, "title": {"Mes livres"}, "body": {markdown},
		"sections":   {`[ { "Heading": "Lire" } ]`},
		"references": {`{"example": "A"}`},
	}
	for _, name := range []string{"expected", "revision"} {
		match := regexp.MustCompile(`name="` + name + `" value="([^"]+)"`).FindStringSubmatch(form)
		if len(match) != 2 {
			t.Fatal("missing field", name)
		}
		values.Set(name, match[1])
	}
	code, body, location = request("POST", edit[1], values.Encode())
	if code < 300 || code >= 400 || !strings.Contains(location, "locale=fr") {
		t.Fatalf("draft %d %s %.250s", code, location, body)
	}
	code, form, _ = request("GET", location, "")
	if code != 200 || !strings.Contains(form, "Mes livres") || !strings.Contains(form, "Draft revision 1") {
		t.Fatal("saved revision not visible", code)
	}
	// HTML drops the first newline after an opening textarea tag.
	for _, name := range []string{"body", "sections", "references"} {
		field := `name="` + name + `"`
		control := regexp.MustCompile(`(?s)<textarea [^>]*` + field + `[^>]*>\n(.*?)</textarea>`).FindStringSubmatch(form)
		if len(control) != 2 || html.UnescapeString(control[1]) != values.Get(name) || strings.Count(form, field) != 1 {
			t.Fatalf("%s lost text or escaped its control", name)
		}
	}
}
