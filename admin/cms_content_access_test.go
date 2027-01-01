package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	cms "github.com/goliatone/go-cms"
	router "github.com/goliatone/go-router"
	"github.com/julienschmidt/httprouter"
)

// headerAuth signs a request in with the rights that its header names.
type headerAuth struct{}

type headerRightsKey struct{}

func (headerAuth) Wrap(router.Context) error { return nil }

func (headerAuth) WrapHandler(next router.HandlerFunc) router.HandlerFunc {
	return func(c router.Context) error {
		rights := c.Header("X-Rights")
		if rights == "" {
			return c.Status(http.StatusUnauthorized).SendString("sign in")
		}
		c.SetContext(context.WithValue(c.Context(), headerRightsKey{}, strings.Split(rights, ",")))
		return next(c)
	}
}

func (headerAuth) Can(ctx context.Context, action, _ string) bool {
	rights, ok := ctx.Value(headerRightsKey{}).([]string)
	return ok && slices.Contains(rights, action)
}

type contentAccessHost struct {
	server            router.Server[*httprouter.Router]
	admin             *Admin
	memo, story, page string
}

func (h contentAccessHost) ask(t *testing.T, method, path, rights, body string) (int, string) {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if rights != "" {
		request.Header.Set("X-Rights", rights)
	}
	answer := httptest.NewRecorder()
	h.server.WrappedRouter().ServeHTTP(answer, request)
	return answer.Code, answer.Body.String()
}

// eachContentStorage runs a test with the content in memory and in go-cms.
func eachContentStorage(t *testing.T, signIn bool, run func(t *testing.T, host contentAccessHost)) {
	t.Helper()
	for _, storage := range []string{"memory", "go-cms"} {
		t.Run(storage, func(t *testing.T) { run(t, newContentAccessHost(t, storage, "page-1", signIn)) })
	}
}

// contentStorageForTest returns go-cms, or nothing for the content in memory.
func contentStorageForTest(t *testing.T, storage string) CMSContainer {
	t.Helper()
	if storage != "go-cms" {
		return nil
	}
	settings := cms.DefaultConfig()
	settings.DefaultLocale, settings.I18N.Locales = "en", []string{"en"}
	settings.Features.Widgets = true
	module, err := cms.New(settings)
	if err != nil {
		t.Fatal(err)
	}
	return NewGoCMSContainerAdapter(module)
}

func newContentAccessHost(t *testing.T, storage, pageID string, signIn bool) contentAccessHost {
	t.Helper()
	dependencies := Dependencies{FeatureGate: featureGateFromKeys(FeatureCMS), CMSContainer: contentStorageForTest(t, storage)}
	if signIn {
		dependencies.Authorizer = headerAuth{}
	}
	adm := mustNewAdmin(t, Config{BasePath: "/admin", DefaultLocale: "en", PreviewSecret: "a secret of this host"}, dependencies)
	if signIn {
		adm.WithAuth(headerAuth{}, nil)
	}
	document := func(properties map[string]any) map[string]any {
		return map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": properties}
	}
	text, hero := map[string]any{"type": "string"}, map[string]any{"_type": map[string]any{"const": "hero"}, "headline": map[string]any{"type": "string"}}
	if _, err := adm.ContentService().CreateBlockDefinition(t.Context(), CMSBlockDefinition{
		ID: "hero", Name: "hero", Slug: "hero", Type: "hero", Status: "active", Schema: document(hero),
	}); err != nil {
		t.Fatal(err)
	}
	schema := document(map[string]any{"title": text, "path": text, "blocks": map[string]any{
		"type": "array", "items": map[string]any{"oneOf": []any{map[string]any{"type": "object", "properties": hero}}},
	}})
	for _, slug := range []string{"memo", "story", "page"} {
		kind := CMSContentType{ID: slug, Name: slug, Slug: slug, Status: "active", Schema: schema}
		if _, err := adm.ContentTypeService().CreateContentType(t.Context(), kind); err != nil {
			t.Fatal(err)
		}
		repository, name := Repository(NewCMSContentTypeEntryRepository(adm.ContentService(), kind)), slug
		if slug == "page" {
			repository, name = NewCMSPageRepository(adm.ContentService()), "pages"
		}
		if _, err := adm.RegisterPanel(name, (&PanelBuilder{}).WithRepository(repository).
			Permissions(PanelPermissions{View: slug + ".view", Edit: slug + ".edit"})); err != nil {
			t.Fatal(err)
		}
	}
	host := contentAccessHost{server: router.NewHTTPServer(), admin: adm}
	for i, id := range []*string{&host.memo, &host.story} {
		slug := []string{"memo", "story"}[i]
		created, err := adm.ContentService().CreateContent(t.Context(), CMSContent{
			Title: "Draft " + slug, Slug: slug + "-draft", Locale: "en", Status: "draft", ContentType: slug, ContentTypeSlug: slug,
			Data: map[string]any{"title": "Draft " + slug, "blocks": []any{map[string]any{"_type": "hero", "headline": "Block of " + slug}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		*id = created.ID
	}
	page, err := adm.ContentService().CreatePage(t.Context(), CMSPage{
		ID: pageID, Title: "Draft page", Slug: "page-draft", Locale: "en", Status: "draft",
		Data: map[string]any{"path": "/page-draft", "blocks": []any{map[string]any{"_type": "hero", "headline": "Block of page"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	host.page = page.ID
	if err := adm.Initialize(host.server.Router()); err != nil {
		t.Fatal(err)
	}
	return host
}

func TestCMSContentRoutesRequireSignInAndReadPermission(t *testing.T) {
	eachContentStorage(t, true, func(t *testing.T, host contentAccessHost) {
		const unknown = "00000000-0000-4000-8000-000000000000"
		for _, one := range []struct {
			name, path, rights string
			status             int
			shows              string
		}{
			{"tree, not signed in", "content-tree", "", http.StatusUnauthorized, ""},
			{"tree, other right", "content-tree", "memo.view", http.StatusForbidden, ""},
			{"tree", "content-tree", "page.view", http.StatusOK, "Draft page"},
			{"blocks, not signed in", "content/" + host.story + "/blocks", "", http.StatusUnauthorized, ""},
			{"blocks, other right", "content/" + host.story + "/blocks", "memo.view", http.StatusForbidden, ""},
			{"blocks", "content/" + host.story + "/blocks", "story.view", http.StatusOK, "Block of story"},
			{"blocks, other language", "content/" + host.story + "/blocks?locale=es", "story.view", http.StatusOK, "Block of story"},
			{"blocks of a page, other right", "content/" + host.page + "/blocks", "story.view", http.StatusForbidden, ""},
			{"blocks of a page", "content/" + host.page + "/blocks", "page.view", http.StatusOK, "Block of page"},
			{"blocks of nothing", "content/" + unknown + "/blocks", "story.view", http.StatusNotFound, ""},
		} {
			status, body := host.ask(t, http.MethodGet, "/admin/api/"+one.path, one.rights, "")
			if status != one.status || !strings.Contains(body, one.shows) {
				t.Errorf("%s: got %d %s, want %d with %q", one.name, status, body, one.status, one.shows)
			}
			if one.status != http.StatusOK && (strings.Contains(body, "Draft") || strings.Contains(body, "Block of")) {
				t.Errorf("%s: a refusal shows content: %s", one.name, body)
			}
		}
	})
}

func TestCMSContentBlocksAskForBothEntriesOfASharedID(t *testing.T) {
	host := newContentAccessHost(t, "memory", "", true)
	if host.page != host.memo {
		t.Fatalf("the page %q and the memo %q no longer share an id", host.page, host.memo)
	}
	for rights, want := range map[string]int{"memo.view": http.StatusForbidden, "page.view": http.StatusForbidden, "memo.view,page.view": http.StatusOK} {
		if status, body := host.ask(t, http.MethodGet, "/admin/api/content/"+host.page+"/blocks", rights, ""); status != want {
			t.Errorf("%s: %d %s", rights, status, body)
		}
	}
}

func TestCMSContentRoutesAnswerHostsWithoutSignIn(t *testing.T) {
	eachContentStorage(t, false, func(t *testing.T, host contentAccessHost) {
		// Without an authorizer a panel refuses wherever it names a permission.
		for _, path := range []string{"content-tree", "content/" + host.story + "/blocks"} {
			if status, body := host.ask(t, http.MethodGet, "/admin/api/"+path, "", ""); status != http.StatusForbidden {
				t.Errorf("%s with a named permission: %d %s", path, status, body)
			}
		}
		for _, name := range []string{"story", "pages"} {
			panel, _ := host.admin.Registry().Panel(name)
			panel.permissions = PanelPermissions{}
		}
		for path, shows := range map[string]string{"content-tree": "Draft page", "content/" + host.story + "/blocks": "Block of story"} {
			if status, body := host.ask(t, http.MethodGet, "/admin/api/"+path, "", ""); status != http.StatusOK || !strings.Contains(body, shows) {
				t.Errorf("%s: %d %s", path, status, body)
			}
		}
	})
}

func TestPanelsReportUnknownContentEntriesAsNotFound(t *testing.T) {
	eachContentStorage(t, true, func(t *testing.T, host contentAccessHost) {
		const rights = "memo.view,memo.edit,page.view,page.edit"
		for _, id := range []string{"00000000-0000-4000-8000-000000000000", "nonsense"} {
			for path, methods := range map[string][]string{
				"panels/memo/" + id:              {http.MethodGet, http.MethodPut},
				"panels/pages/" + id:             {http.MethodGet, http.MethodPut},
				"panels/memo/" + id + "/preview": {http.MethodGet},
				"content/" + id + "/blocks":      {http.MethodGet},
			} {
				for _, method := range methods {
					status, body := host.ask(t, method, "/admin/api/"+path, rights, `{"title":"Changed"}`)
					if status != http.StatusNotFound || strings.Contains(body, "token") {
						t.Errorf("%s %s: %d %s", method, path, status, body)
					}
				}
			}
		}
	})
}

// closedEditorial lets nobody read past it.
type closedEditorial struct{ EditorialBinding }

func (closedEditorial) Read(AdminContext, string) (map[string]any, error) {
	return map[string]any{"id": "reviewed"}, nil
}

func TestCMSContentRoutesAndPreviewsRespectEditorialBindings(t *testing.T) {
	eachContentStorage(t, true, func(t *testing.T, host contentAccessHost) {
		for _, name := range []string{"story", "pages"} {
			panel, _ := host.admin.Registry().Panel(name)
			if err := panel.BindEditorial(closedEditorial{}); err != nil {
				t.Fatal(err)
			}
		}
		for _, path := range []string{"content-tree", "content/" + host.story + "/blocks", "panels/story/" + host.story + "/preview"} {
			status, body := host.ask(t, http.MethodGet, "/admin/api/"+path, "story.view,page.view", "")
			if status != http.StatusForbidden || strings.Contains(body, "token") {
				t.Errorf("%s: %d %s", path, status, body)
			}
		}
	})
}

func TestPanelPreviewRequiresReadPermissionAndMatchingEntry(t *testing.T) {
	eachContentStorage(t, true, func(t *testing.T, host contentAccessHost) {
		for _, one := range []struct {
			name, path, rights string
			status             int
		}{
			{"not signed in", "story/" + host.story, "", http.StatusUnauthorized},
			{"other right", "story/" + host.story, "memo.view", http.StatusForbidden},
			{"entry of another type", "memo/" + host.story, "memo.view", http.StatusNotFound},
			{"unknown entry", "memo/00000000-0000-4000-8000-000000000000", "memo.view", http.StatusNotFound},
			{"own right", "story/" + host.story, "story.view", http.StatusOK},
			{"own right as JWT", "story/" + host.story, "story.view", http.StatusOK},
		} {
			query := ""
			if strings.HasSuffix(one.name, "JWT") {
				query = "?format=jwt"
			}
			status, body := host.ask(t, http.MethodGet, "/admin/api/panels/"+one.path+"/preview"+query, one.rights, "")
			if status != one.status {
				t.Errorf("%s: %d %s, want %d", one.name, status, body, one.status)
				continue
			}
			var answer struct {
				Token string `json:"token"`
			}
			if status != http.StatusOK {
				if strings.Contains(body, "token") || strings.Contains(body, "Draft") {
					t.Errorf("%s: a refusal shows %s", one.name, body)
				}
				continue
			}
			if err := json.Unmarshal([]byte(body), &answer); err != nil {
				t.Fatal(err)
			}
			if token, err := host.admin.Preview().Validate(answer.Token); err != nil || token.ContentID != host.story || token.EntityType != "story" {
				t.Errorf("%s: token %+v, %v", one.name, token, err)
			}
		}
	})
}

func TestPanelUpdateRefusesEntryOfAnotherContentType(t *testing.T) {
	eachContentStorage(t, true, func(t *testing.T, host contentAccessHost) {
		const rights = "memo.view,memo.edit"
		status, body := host.ask(t, http.MethodPut, "/admin/api/panels/memo/"+host.story, rights, `{"title":"Changed"}`)
		if status != http.StatusNotFound || strings.Contains(body, "story") || strings.Contains(body, "Draft") {
			t.Errorf("entry of another type: %d %s", status, body)
		}
		stored, err := host.admin.ContentService().Content(t.Context(), host.story, "en")
		if err != nil || stored.Title != "Draft story" || !strings.EqualFold(stored.ContentTypeSlug, "story") {
			t.Errorf("the entry changed: %+v, %v", stored, err)
		}
		if status, body = host.ask(t, http.MethodPut, "/admin/api/panels/memo/"+host.memo, rights, `{"title":"Changed"}`); status != http.StatusOK || !strings.Contains(body, "Changed") {
			t.Errorf("own entry: %d %s", status, body)
		}
	})
}
