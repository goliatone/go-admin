package admin

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	auth "github.com/goliatone/go-auth"
	crud "github.com/goliatone/go-crud"
	router "github.com/goliatone/go-router"
	"github.com/julienschmidt/httprouter"
)

// quickstart/site looks for this method by its signature, and the JSON of a website
// contains sensitive values without it. Change both together.
var _ interface {
	HideContentValues(ctx context.Context, content CMSContentService, contentTypes CMSContentTypeService, entries []CMSContent) ([]CMSContent, error)
} = (*Admin)(nil)

// publicHost answers the public API. Each entry has secrets that the content type,
// a block, or only a panel names.
type publicHost struct {
	admin                  *Admin
	cms                    CMSContainer
	server                 router.Server[*httprouter.Router]
	published, draft, page string
}

// contentInMemory is the CMS of a host that has no other.
type contentInMemory struct {
	CMSContainer
	admin *Admin
}

func (c contentInMemory) ContentService() CMSContentService         { return c.admin.contentSvc }
func (c contentInMemory) ContentTypeService() CMSContentTypeService { return c.admin.contentTypeSvc }
func (contentInMemory) MenuService() CMSMenuService                 { return nil }

func newPublicHost(t *testing.T, storage string, open, show bool) publicHost {
	t.Helper()
	host := publicHost{cms: contentStorageForTest(t, storage), server: router.NewHTTPServer()}
	host.admin = mustNewAdmin(t, Config{
		BasePath: "/admin", DefaultLocale: "en", EnablePublicAPI: true, PreviewSecret: "a secret of this host",
		ShowSensitiveValues: show, Site: SiteConfig{AllowUnauthenticatedReads: open},
	}, Dependencies{FeatureGate: featureGateFromKeys(FeatureCMS), Authorizer: headerAuth{}, CMSContainer: host.cms})
	host.admin.WithAuth(headerAuth{}, nil)
	if host.cms == nil {
		host.cms = contentInMemory{admin: host.admin}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
	describe := func(properties map[string]any) map[string]any {
		schema := objectForTest(properties)
		schema["$schema"] = "https://json-schema.org/draft/2020-12/schema"
		return schema
	}
	_, err := host.admin.contentSvc.CreateBlockDefinition(t.Context(), CMSBlockDefinition{
		ID: "card", Name: "card", Slug: "card", Type: "card", Status: "active",
		Schema: describe(map[string]any{"_type": map[string]any{"const": "card"}, "title": text, "code": secret}),
	})
	must(err)
	blocks := map[string]any{"type": "array", "items": map[string]any{"type": "object"}}
	kinds := map[string]map[string]any{
		"article": {
			"title": text, "path": text, "note": text, "token": secret, "blocks": blocks,
			"login": objectForTest(map[string]any{"user": text, "pass": secret}),
		},
		"voucher": {"title": text, "path": text, "category": secret},
		"page":    {"title": text, "path": text, "token": secret, "blocks": blocks, "seo": objectForTest(map[string]any{"title": text, "key": secret})},
	}
	for _, slug := range []string{"article", "voucher", "page"} {
		_, err = host.admin.contentTypeSvc.CreateContentType(t.Context(), CMSContentType{ID: slug, Name: slug, Slug: slug, Status: "active", Schema: describe(kinds[slug])})
		must(err)
	}
	// The name of this panel is the one that the public API takes as well.
	_, err = host.admin.RegisterPanel("articles", host.admin.Panel("articles").WithRepository(NewMemoryRepository()).
		Permissions(PanelPermissions{View: "article.view"}).FormFields(Field{Name: "title", Type: "text"}, Field{Name: "note", Type: "password"}))
	must(err)
	_, err = host.admin.RegisterPanel("content", host.admin.Panel("content").WithRepository(NewCMSContentRepository(host.admin.contentSvc)).
		Permissions(PanelPermissions{View: "article.view"}))
	must(err)
	card := []any{map[string]any{"_type": "card", "title": "Shown card", "code": secretForTest + " code"}}
	for status, id := range map[string]*string{"published": &host.published, "draft": &host.draft} {
		created, failed := host.admin.contentSvc.CreateContent(t.Context(), CMSContent{
			Title: "Shown " + status, Slug: status, Locale: "en", Status: status, ContentType: "article", ContentTypeSlug: "article",
			Data: map[string]any{
				"title": "Shown " + status, "path": "/" + status, "note": secretForTest + " note", "token": secretForTest + " token",
				"login": map[string]any{"user": "ada", "pass": secretForTest + " pass"}, "blocks": card,
			},
		})
		must(failed)
		*id = created.ID
	}
	_, err = host.admin.contentSvc.CreateContent(t.Context(), CMSContent{
		Title: "Shown voucher", Slug: "voucher", Locale: "en", Status: "published", ContentType: "voucher", ContentTypeSlug: "voucher",
		Data: map[string]any{"title": "Shown voucher", "path": "/voucher", "category": secretForTest},
	})
	must(err)
	page, err := host.admin.contentSvc.CreatePage(t.Context(), CMSPage{
		ID: "page-1", Title: "Shown page", Slug: "page", Locale: "en", Status: "published", SEO: map[string]any{"title": "Shown seo", "key": secretForTest + " key"},
		Data: map[string]any{"title": "Shown page", "path": "/page", "token": secretForTest + " token", "blocks": card},
	})
	must(err)
	host.page = page.ID
	must(host.admin.Initialize(host.server.Router()))
	return host
}

func (h publicHost) get(t *testing.T, path, rights string) (int, string) {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if rights != "" {
		request = request.WithContext(auth.WithActorContext(request.Context(), &auth.ActorContext{ActorID: "reader"}))
		request.Header.Set("X-Rights", rights)
	}
	answer := httptest.NewRecorder()
	h.server.WrappedRouter().ServeHTTP(answer, request)
	return answer.Code, answer.Body.String()
}

// link returns the address of a preview link.
func (h publicHost) link(t *testing.T, kind, id string) string {
	t.Helper()
	token, err := h.admin.Preview().Generate(kind, id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return "/api/v1/preview/" + token
}

func eachPublicStorage(t *testing.T, run func(t *testing.T, storage string)) {
	t.Helper()
	for _, storage := range []string{"memory", "go-cms"} {
		t.Run(storage, func(t *testing.T) { run(t, storage) })
	}
}

// Everybody can read these answers, so no setting puts a secret into them.
func TestPublicAnswersHaveNoSensitiveValues(t *testing.T) {
	eachPublicStorage(t, func(t *testing.T, storage string) {
		for _, show := range []bool{false, true} {
			host := newPublicHost(t, storage, true, show)
			for path, shows := range map[string]string{
				"/api/v1/content/article":                           "Shown published",
				"/api/v1/content/article?slug=published":            "Shown published",
				"/api/v1/content/article/published":                 "Shown published",
				"/api/v1/site/content/article":                      "Shown published",
				"/api/v1/site/content/article/published":            "Shown published",
				"/api/v1/site/content/article?fields=title,data":    "Shown published",
				host.link(t, "articles", host.draft):                "Shown draft",
				host.link(t, "pages@default", host.page) + "?x=ada": "Shown page",
			} {
				status, body := host.get(t, path, "")
				if status != http.StatusOK || !strings.Contains(body, shows) || !strings.Contains(body, "Shown card") {
					t.Errorf("%s: %d %s", path, status, body)
				}
				if strings.Contains(body, secretForTest) || strings.Contains(body, entryHiddenKey) {
					t.Errorf("%s has secrets or says where they are: %s", path, body)
				}
				if !strings.Contains(path, "preview") && !strings.Contains(body, `"ada"`) {
					t.Errorf("%s lacks a value that is no secret: %s", path, body)
				}
			}
		}
	})
}

// An answer must not tell whether somebody has guessed a value.
func TestPublicAnswersDoNotConfirmSensitiveValues(t *testing.T) {
	eachPublicStorage(t, func(t *testing.T, storage string) {
		host := newPublicHost(t, storage, true, false)
		for _, path := range []string{
			"/api/v1/content/voucher?category=" + secretForTest,
			"/api/v1/site/content/voucher?category=" + secretForTest,
			"/api/v1/site/content/voucher?filter_category=" + secretForTest,
			"/api/v1/site/content/voucher?category=" + secretForTest + "&q=voucher",
		} {
			if status, body := host.get(t, path, ""); status != http.StatusOK || strings.Contains(body, "Shown voucher") {
				t.Errorf("%s confirms the value: %d %s", path, status, body)
			}
		}
		for _, path := range []string{"/api/v1/content/voucher", "/api/v1/site/content/voucher?q=voucher"} {
			if status, body := host.get(t, path, ""); status != http.StatusOK || !strings.Contains(body, "Shown voucher") {
				t.Errorf("%s does not find the entry: %d %s", path, status, body)
			}
		}
	})
}

// People who have signed in may see as much as in the admin.
func TestAnswersBehindASignInFollowTheSetting(t *testing.T) {
	eachPublicStorage(t, func(t *testing.T, storage string) {
		for _, show := range []bool{false, true} {
			host := newPublicHost(t, storage, false, show)
			for _, path := range []string{"/api/v1/content/article/published", "/api/v1/site/content/article", host.link(t, "articles", host.draft)} {
				if status, body := host.get(t, path, ""); status == http.StatusOK || strings.Contains(body, "Shown") {
					t.Errorf("%s without a sign-in: %d %s", path, status, body)
				}
				status, body := host.get(t, path, "admin.site.read")
				if status != http.StatusOK || !strings.Contains(body, `"ada"`) || strings.Contains(body, secretForTest) != show {
					t.Errorf("%s with the setting %v: %d %s", path, show, status, body)
				}
			}
			path := "/admin/api/content/" + host.published + "/blocks"
			status, body := host.get(t, path, "article.view")
			if status != http.StatusOK || !strings.Contains(body, "Shown card") || strings.Contains(body, secretForTest) != show {
				t.Errorf("%s with the setting %v: %d %s", path, show, status, body)
			}
			// The admin says what it leaves out.
			if strings.Contains(body, entryHiddenKey) == show {
				t.Errorf("%s with the setting %v has the wrong notes: %s", path, show, body)
			}
		}
	})
}

// Older blocks are records of their own, which do not name their type in the data.
func TestContentBlocksHideSecretsOfOlderBlocks(t *testing.T) {
	host := newPublicHost(t, "memory", true, false)
	entry, err := host.admin.contentSvc.CreateContent(t.Context(), CMSContent{
		Title: "Older", Slug: "older", Locale: "en", Status: "draft", ContentType: "article", ContentTypeSlug: "article", Data: map[string]any{"title": "Older"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for kind, data := range map[string]map[string]any{
		"card": {"title": "Shown card", "code": secretForTest + " code"}, "gone": {"text": secretForTest + " text"},
	} {
		if _, err := host.admin.contentSvc.SaveBlock(t.Context(), CMSBlock{ContentID: entry.ID, BlockType: kind, Locale: "en", Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	status, body := host.get(t, "/admin/api/content/"+entry.ID+"/blocks", "article.view")
	if status != http.StatusOK || !strings.Contains(body, "Shown card") || strings.Contains(body, secretForTest) || strings.Contains(body, `"_type"`) {
		t.Errorf("blocks: %d %s", status, body)
	}
}

// graphQLRequest is what the delivery services need to know of a request.
type graphQLRequest struct {
	crud.Context
	ctx context.Context
}

func (r graphQLRequest) UserContext() context.Context  { return r.ctx }
func (graphQLRequest) Query(string, ...string) string  { return "" }
func (graphQLRequest) Params(string, ...string) string { return "" }
func (graphQLRequest) QueryValues(string) []string     { return nil }
func (graphQLRequest) Queries() map[string]string      { return nil }
func (graphQLRequest) QueryInt(string, ...int) int     { return 0 }
func (graphQLRequest) Body() []byte                    { return nil }
func (graphQLRequest) BodyParser(any) error            { return nil }
func (r graphQLRequest) Status(int) crud.Response      { return r }
func (graphQLRequest) JSON(any, ...string) error       { return nil }
func (graphQLRequest) SendStatus(int) error            { return nil }

func TestGraphQLDeliveryHasNoSensitiveValues(t *testing.T) {
	eachPublicStorage(t, func(t *testing.T, storage string) {
		host := newPublicHost(t, storage, true, true)
		services, request := NewDeliveryServices(host.cms, DeliveryOptions{DefaultLocale: "en"}), graphQLRequest{ctx: t.Context()}
		answers := map[string]any{}
		var err error
		if answers["contents"], _, err = services.Contents.Index(request, nil); err != nil {
			t.Fatal(err)
		}
		if answers["content"], err = services.Contents.Show(request, host.published, nil); err != nil {
			t.Fatal(err)
		}
		if answers["pages"], _, err = services.Pages.Index(request, nil); err != nil {
			t.Fatal(err)
		}
		if answers["page"], err = services.Pages.Show(request, host.page, nil); err != nil {
			t.Fatal(err)
		}
		for name, answer := range answers {
			text := jsonTextForTest(t, answer)
			// Only the panel of the articles calls their note a secret, which these services do not know.
			text = strings.ReplaceAll(text, secretForTest+" note", "")
			if !strings.Contains(text, "Shown card") || strings.Contains(text, secretForTest) || strings.Contains(text, entryHiddenKey) {
				t.Errorf("%s: %s", name, text)
			}
		}
	})
}

// In memory, a page and another entry can share an id. A link to the page is no way
// to read the other one.
func TestPreviewOfAPageShowsNoOtherEntry(t *testing.T) {
	host := newContentAccessHost(t, "memory", "", true)
	if host.page != host.memo {
		t.Fatalf("the page %q and the memo %q no longer share an id", host.page, host.memo)
	}
	public := publicHost{admin: host.admin, server: router.NewHTTPServer()}
	host.admin.config.Site.AllowUnauthenticatedReads = true
	public.server.Router().Get("/api/v1/preview/:token", host.admin.handlePublicPreview)
	for kind, shows := range map[string]string{"pages": "Draft page", "page": "Draft page", "memo": "Draft memo"} {
		if status, body := public.get(t, public.link(t, kind, host.page), ""); status != http.StatusOK || !strings.Contains(body, shows) {
			t.Errorf("link for %q: %d %s", kind, status, body)
		}
	}
}

func TestPublicAnswersDoNotGuessWithoutTheCMS(t *testing.T) {
	host := newPublicHost(t, "memory", true, false)
	lost := failingCMS{host.admin.contentTypeSvc, host.admin.contentSvc}
	host.admin.contentTypeSvc = lost
	for _, path := range []string{"/api/v1/content/article", "/api/v1/site/content/article/published", host.link(t, "articles", host.draft)} {
		if status, body := host.get(t, path, ""); status < http.StatusInternalServerError || strings.Contains(body, "Shown") || strings.Contains(body, secretForTest) {
			t.Errorf("%s: %d %s", path, status, body)
		}
	}
}

func TestHideContentValuesCountsEveryDefinition(t *testing.T) {
	text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
	entry := func(kind string) CMSContent {
		return CMSContent{
			ID: "1", Title: "Shown title", Slug: "shown", Status: "published", ContentType: kind, ContentTypeSlug: kind,
			Data:     map[string]any{"title": "Shown title", "path": "/shown", "body": "Shown body", "token": secretForTest},
			Metadata: map[string]any{"token": secretForTest, "extra": "Shown extra"},
		}
	}
	for name, test := range map[string]struct {
		types          []CMSContentType
		panels         map[string]*Panel
		kind           string
		channel        string
		hidden, absent []string
	}{
		"nothing is known":       {nil, nil, "article", "", nil, nil},
		"content type":           {[]CMSContentType{{Slug: "article", Schema: objectForTest(map[string]any{"token": secret})}}, nil, "article", "", []string{"token"}, nil},
		"content type by its id": {[]CMSContentType{{ID: "7", Slug: "article", Schema: objectForTest(map[string]any{"token": secret})}}, nil, "7", "", []string{"token"}, nil},
		"content type in the other channel": {[]CMSContentType{
			{Slug: "article", Channel: "staging", Schema: objectForTest(map[string]any{"title": text})},
			{Slug: "article", Schema: objectForTest(map[string]any{"token": secret})},
		}, nil, "article", "staging", []string{"token"}, nil},
		"content type in the named default channel": {[]CMSContentType{{Slug: "article", Channel: "default", Schema: objectForTest(map[string]any{"token": secret})}}, nil, "article", "", []string{"token"}, nil},
		"title":                 {[]CMSContentType{{Slug: "article", Schema: objectForTest(map[string]any{"title": secret, "token": secret})}}, nil, "article", "", []string{"token", "title"}, nil},
		"panel of the type":     {nil, map[string]*Panel{"article": {formFields: []Field{{Name: "token", Type: "password"}}}}, "article", "", []string{"token"}, nil},
		"panel with the plural": {nil, map[string]*Panel{"articles": {formFields: []Field{{Name: "token", Type: "password"}}}}, "article", "", []string{"token"}, nil},
		"panel that the type names": {
			[]CMSContentType{{Slug: "article", Schema: objectForTest(map[string]any{"token": text}), Capabilities: map[string]any{"panel_slug": "news"}}},
			map[string]*Panel{"news": {formFields: []Field{{Name: "token", Type: "password"}}}}, "article", "", []string{"token"}, nil,
		},
		"panel in another channel": {nil, map[string]*Panel{"article@staging": {formFields: []Field{{Name: "token", Type: "password"}}}}, "article", "", []string{"token"}, nil},
		"panel for all entries":    {nil, map[string]*Panel{"content": {formFields: []Field{{Name: "token", Type: "password"}}}}, "article", "", []string{"token"}, nil},
		"panel of something else":  {nil, map[string]*Panel{"users": {formFields: []Field{{Name: "token", Type: "password"}}}}, "article", "", nil, nil},
		"unknown type":             {[]CMSContentType{{Slug: "other", Schema: objectForTest(map[string]any{"title": text})}}, nil, "article", "", []string{"token", "body", "extra"}, nil},
		"unknown type with a panel": {
			[]CMSContentType{{Slug: "other", Schema: objectForTest(map[string]any{"title": text})}},
			map[string]*Panel{"article": {formFields: []Field{{Name: "title"}, {Name: "body"}}}, "all": {repo: NewCMSContentRepository(nil), formFields: []Field{{Name: "title"}}}},
			"article", "", []string{"token", "extra"}, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			content := NewInMemoryContentService()
			for _, kind := range test.types {
				kind.Name = kind.Slug
				if _, err := content.CreateContentType(t.Context(), kind); err != nil {
					t.Fatal(err)
				}
			}
			adm := &Admin{registry: &Registry{panels: map[string]*Panel{}}}
			for name, panel := range test.panels {
				panel.name = name
				adm.registry.panels[name] = panel
			}
			if test.panels == nil {
				adm = nil // A website can do without an admin.
			}
			stored := entry(test.kind)
			before := jsonTextForTest(t, stored)
			shown, err := adm.HideContentValues(WithContentChannel(context.Background(), test.channel), content, content, []CMSContent{stored})
			if err != nil || len(shown) != 1 {
				t.Fatalf("got %d entries: %v", len(shown), err)
			}
			if after := jsonTextForTest(t, stored); after != before {
				t.Errorf("expected the entry itself unchanged, got %s", after)
			}
			want := entry(test.kind)
			for _, name := range test.hidden {
				delete(want.Data, name)
				delete(want.Metadata, name)
				if name == "title" {
					want.Title = ""
				}
			}
			if got, expected := jsonTextForTest(t, shown[0]), jsonTextForTest(t, want); got != expected {
				t.Errorf("expected %s, got %s", expected, got)
			}
		})
	}
}

// The CMS takes the blocks of an entry from "blocks", whatever its type says about
// that key. In each list of blocks, the secrets are also those of their definitions.
func TestBlocksOfEntriesHaveTheSecretsOfTheLibrary(t *testing.T) {
	text, secret, object := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}, map[string]any{"type": "object"}
	list := func(items any) map[string]any { return map[string]any{"type": "array", "items": items} }
	block := func(kind string) map[string]any {
		return objectForTest(map[string]any{"_type": map[string]any{"type": "string", "const": kind}, "title": text, "code": text})
	}
	picker := map[string]any{"type": "array", "items": object, "x-formgen": map[string]any{"widget": "block-library-picker"}}
	cards := []any{map[string]any{"_type": "card", "title": "Shown card", "code": secretForTest}}
	encoded, err := json.Marshal(cards)
	if err != nil {
		t.Fatal(err)
	}
	copies := list(map[string]any{"oneOf": []any{block("hero"), block("card")}})
	editor := mergeAnyMaps(copies, map[string]any{"x-formgen": map[string]any{"widget": "block"}})
	for name, test := range map[string]struct {
		blocks any // What the type says about them.
		stored any
		form   string // What a form shows of them, if it can be drawn.
	}{
		"not mentioned":          {nil, cards, "nothing"},
		"picker":                 {picker, cards, "cards"},
		"any objects":            {list(object), cards, "nothing"},
		"no entries described":   {map[string]any{"type": "array"}, cards, "nothing"},
		"only the block type":    {list(objectForTest(map[string]any{"_type": text})), cards, "nothing"},
		"plain rows":             {list(objectForTest(map[string]any{"title": text, "code": text})), cards, "nothing"},
		"only other blocks":      {list(map[string]any{"oneOf": []any{block("hero")}}), cards, "none"},
		"its own copy":           {copies, cards, "none"},
		"an editor for its copy": {editor, cards, "cards and notes"},
		"under another key":      {editor, cards, "cards and notes"},
		"texts":                  {list(text), cards, "nothing"},
		"an object":              {object, cards, "nothing"},
		"a text":                 {text, string(encoded), "nothing"},
		"picker, stored as text": {picker, string(encoded), "nothing"},
	} {
		t.Run(name, func(t *testing.T) {
			properties, key := map[string]any{"title": text}, "blocks"
			if name == "under another key" {
				key = "sections"
			}
			if test.blocks != nil {
				properties[key] = test.blocks
			}
			kind, id := CMSContentType{Name: "Article", Slug: "article", Status: "active", Schema: objectForTest(properties)}, ""
			data := map[string]any{"title": "Before", key: test.stored}
			site := newDataServer(t, false, func(adm *Admin) error {
				if _, err := adm.contentSvc.CreateBlockDefinition(t.Context(), CMSBlockDefinition{
					ID: "card", Name: "Card", Slug: "card", Type: "card", Status: "active", Schema: objectForTest(map[string]any{"title": text, "code": secret}),
				}); err != nil {
					return err
				}
				if _, err := adm.contentTypeSvc.CreateContentType(t.Context(), kind); err != nil {
					return err
				}
				entry, err := adm.contentSvc.CreateContent(t.Context(), CMSContent{
					Title: "Before", Slug: "first", Locale: "en", Status: "draft", ContentType: "article", ContentTypeSlug: "article", Data: maps.Clone(data),
				})
				if err != nil {
					return err
				}
				id = entry.ID
				_, err = adm.RegisterPanel("article", adm.Panel("article").WithRepository(NewCMSContentTypeEntryRepository(adm.contentSvc, kind)))
				return err
			})
			address := "/admin/api/panels/article/" + id
			answer := site.send(t, http.MethodGet, address, "", nil)
			if text := answer.Body.String(); answer.Code != http.StatusOK || !strings.Contains(text, "Shown card") || strings.Contains(text, secretForTest) {
				t.Errorf("expected blocks without secrets, got status %d: %s", answer.Code, text)
			}
			sent := extractMap(decodeJSONMap(t, answer)["data"])
			sent["title"], extractMap(sent["data"])["title"] = "After", "After"
			if answer = site.send(t, http.MethodPut, address, "", sent); answer.Code != http.StatusOK || strings.Contains(answer.Body.String(), secretForTest) {
				t.Errorf("expected a saved entry without secrets, got status %d: %s", answer.Code, answer.Body.String())
			}
			expectStoredForTest(t, site, "article", id, map[string]any{"title": "After", key: cards})

			if test.form == "none" {
				return
			}
			panel, _ := site.adm.Registry().Panel("article")
			form := entryFormForTest{admin: site.adm, panel: panel, schema: kind.Schema}
			html := form.open(t, data, nil)
			cards, notes, _ := strings.Cut(test.form, " and ")
			if strings.Contains(html, secretForTest) || strings.Contains(html, "Shown card") != (cards == "cards") || notes != "" && !strings.Contains(html, "data-stored-value") {
				t.Errorf("expected a form with %s and without secrets, got %s", test.form, html)
			}
			saved, changed := form.save(t, data, sentForTest(t, html))
			if stored, ok := saved[key]; len(changed) > 0 || ok && cards == "nothing" && jsonTextForTest(t, stored) != jsonTextForTest(t, test.stored) {
				t.Errorf("expected the stored blocks after a save, got %s", jsonTextForTest(t, saved))
			}
		})
	}
}
