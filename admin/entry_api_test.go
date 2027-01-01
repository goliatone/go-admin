package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin/internal/adminkeys"
	boot "github.com/goliatone/go-admin/admin/internal/boot"
	router "github.com/goliatone/go-router"
	"github.com/julienschmidt/httprouter"
)

// Every stored secret has this word, so that no answer may contain it.
const secretForTest = "hidden-value"

func objectForTest(properties map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": properties}
}

// secretSchemaForTest describes every field of secretEntryForTest.
func secretSchemaForTest() map[string]any {
	text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
	return objectForTest(map[string]any{
		"title": text, "token": secret,
		"marked": map[string]any{"type": "string", "x-formgen": map[string]any{"sensitive": true}},
		"login":  objectForTest(map[string]any{"user": text, "pass": secret}),
		"rows":   map[string]any{"type": "array", "items": objectForTest(map[string]any{"name": text, "pin": secret})},
	})
}

func secretEntryForTest() map[string]any {
	return map[string]any{
		"title": "Before", "token": secretForTest + " token", "marked": secretForTest + " marked",
		"login": map[string]any{"user": "ada", "pass": secretForTest + " pass"},
		"rows":  []any{map[string]any{"name": "one", "pin": secretForTest + " 1"}, map[string]any{"name": "two", "pin": secretForTest + " 2"}},
	}
}

// expectEntryForTest compares the keys that an entry should have.
func expectEntryForTest(t *testing.T, place string, got, want map[string]any) {
	t.Helper()
	for name, value := range want {
		if text, expected := jsonTextForTest(t, got[name]), jsonTextForTest(t, value); text != expected {
			t.Errorf("expected %s.%s %s, got %s", place, name, expected, text)
		}
	}
}

// dataServer answers the data addresses of an admin.
type dataServer struct {
	adm    *Admin
	server router.Server[*httprouter.Router]
}

func newDataServer(t *testing.T, show bool, register func(adm *Admin) error) dataServer {
	t.Helper()
	adm := mustNewAdmin(t, Config{BasePath: "/admin", DefaultLocale: "en", ShowSensitiveValues: show}, Dependencies{
		FeatureGate: featureGateFromKeys(FeatureCMS), Authorizer: allowAuthorizer{},
	})
	if err := register(adm); err != nil {
		t.Fatalf("register panels: %v", err)
	}
	site := dataServer{adm: adm, server: router.NewHTTPServer()}
	if err := adm.Initialize(site.server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}
	return site
}

func (s dataServer) send(t *testing.T, method, path, channel string, body any) *httptest.ResponseRecorder {
	t.Helper()
	text := ""
	if body != nil {
		text = jsonTextForTest(t, body)
	}
	request := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(text))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(adminkeys.HeaderAdminChannel, channel)
	answer := httptest.NewRecorder()
	s.server.WrappedRouter().ServeHTTP(answer, request)
	return answer
}

// withBlocksForTest adds a list of blocks from the library to a schema or an entry.
// The library does not know the last one.
func withBlocksForTest(schema, entry map[string]any) (map[string]any, map[string]any) {
	if schema != nil {
		blocks := map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "x-formgen": map[string]any{"widget": "block-library-picker"}}
		if listed, ok := schema["fields"].([]map[string]any); ok {
			schema["fields"] = append(listed, map[string]any{"name": "sections", "schema": blocks})
		} else {
			mustAs[map[string]any](schema["properties"])["sections"] = blocks
		}
	}
	entry["sections"] = []any{
		map[string]any{"_type": "card", "title": "Card", "code": secretForTest + " code"},
		map[string]any{"_type": "gone", "text": secretForTest + " text"},
	}
	return schema, entry
}

// seedKindForTest stores a content type and a block of the library with secrets, and
// one entry with both.
func seedKindForTest(adm *Admin, kind CMSContentType) (created *CMSContentType, id string, err error) {
	ctx := WithContentChannel(context.Background(), kind.Channel)
	if _, err = adm.contentSvc.CreateBlockDefinition(ctx, CMSBlockDefinition{
		ID: "card", Name: "Card", Slug: "card", Type: "card", Status: "active", Channel: kind.Channel, Schema: objectForTest(map[string]any{
			"title": map[string]any{"type": "string"}, "code": map[string]any{"type": "string", "format": "password"},
		}),
	}); err != nil {
		return nil, "", err
	}
	if kind.Name == "" {
		kind.Name = kind.Slug
	}
	if kind.Schema == nil {
		kind.Schema = secretSchemaForTest()
	}
	kind.Status = "active"
	_, data := withBlocksForTest(kind.Schema, secretEntryForTest())
	if created, err = adm.contentTypeSvc.CreateContentType(ctx, kind); err != nil {
		return nil, "", err
	}
	if kind.Slug == CMSPageContentTypeSlug {
		page, failed := adm.contentSvc.CreatePage(ctx, CMSPage{Title: "Before", Slug: "first", Locale: "en", Status: "draft", Data: data})
		if failed != nil {
			return nil, "", failed
		}
		return created, page.ID, nil
	}
	entry, err := adm.contentSvc.CreateContent(ctx, CMSContent{
		Title: "Before", Slug: "first", Locale: "en", Status: "draft", ContentType: kind.Name, ContentTypeSlug: kind.Slug, Data: data,
	})
	if err != nil {
		return nil, "", err
	}
	return created, entry.ID, nil
}

// wrappedRepository is a store that go-admin does not know.
type wrappedRepository struct{ Repository }

// Entries of the CMS have the secrets that their content type describes, even if
// their panel does not know that.
func TestDataAddressesHideSecretsOfContentTypes(t *testing.T) {
	title := Field{Name: "title", Label: "Title", Type: "text"}
	panel := func(name string, repository func(adm *Admin, kind CMSContentType) Repository, fields ...Field) func(*Admin, CMSContentType) error {
		return func(adm *Admin, kind CMSContentType) error {
			_, err := adm.RegisterPanel(name, adm.Panel(name).WithRepository(repository(adm, kind)).ListFields(title).FormFields(append(fields, title)...))
			return err
		}
	}
	entries := func(adm *Admin, kind CMSContentType) Repository {
		return NewCMSContentTypeEntryRepository(adm.contentSvc, kind)
	}
	everything := func(adm *Admin, _ CMSContentType) Repository { return NewCMSContentRepository(adm.contentSvc) }
	pages := func(adm *Admin, _ CMSContentType) Repository { return NewCMSPageRepository(adm.contentSvc) }
	wrapped := func(repository func(*Admin, CMSContentType) Repository) func(*Admin, CMSContentType) Repository {
		return func(adm *Admin, kind CMSContentType) Repository { return wrappedRepository{repository(adm, kind)} }
	}
	listed := map[string]any{"fields": []map[string]any{
		{"name": "title", "type": "text"}, {"id": "token", "type": "password"},
		{"name": "marked", "schema": map[string]any{"type": "string"}, "x-formgen": map[string]any{"sensitive": "true"}},
		{"name": "login", "type": "object", "fields": []map[string]any{{"name": "user"}, {"name": "pass", "type": "password"}}},
		{"name": "rows", "schema": map[string]any{"type": "array", "items": objectForTest(map[string]any{
			"name": map[string]any{"type": "string"}, "pin": map[string]any{"type": "string", "format": "password"},
		})}},
	}}
	// This definition does not say that one of its fields is secret.
	plain := func() map[string]any {
		schema := secretSchemaForTest()
		mustAs[map[string]any](schema["properties"])["token"] = map[string]any{"type": "string"}
		return schema
	}
	marked := map[string]any{"overrides": []any{map[string]any{"path": "/properties/token", "x-formgen": map[string]any{"sensitive": true}}}}
	misspelled := map[string]any{"overrides": append([]any{map[string]any{"path": "/properties/unknown", "x-formgen": map[string]any{"label": "?"}}}, mustAs[[]any](marked["overrides"])...)}
	for name, test := range map[string]struct {
		kind  CMSContentType
		panel func(*Admin, CMSContentType) error
		at    string
	}{
		"panel of the content type": {CMSContentType{Slug: "article"}, func(adm *Admin, kind CMSContentType) error {
			_, err := NewDynamicPanelFactory(adm).CreatePanelFromContentType(context.Background(), &kind)
			return err
		}, "article"},
		"panel in code":                  {CMSContentType{Slug: "article"}, panel("article", wrapped(entries)), "article"},
		"panel in code with own name":    {CMSContentType{Slug: "article"}, panel("news", entries), "news"},
		"panel for all types":            {CMSContentType{Slug: "article"}, panel("content", wrapped(everything)), "content"},
		"panel for all with own name":    {CMSContentType{Slug: "article"}, panel("library", everything), "library"},
		"type with capitals":             {CMSContentType{Slug: "article", Name: "ARTICLE"}, panel("content", everything), "content"},
		"pages":                          {CMSContentType{Slug: CMSPageContentTypeSlug}, panel("tree", pages), "tree"},
		"other channel":                  {CMSContentType{Slug: "article", Channel: "staging"}, panel("article@staging", wrapped(entries)), "article@staging"},
		"other channel with own name":    {CMSContentType{Slug: "article", Channel: "staging"}, panel("news", entries), "news"},
		"listed fields":                  {CMSContentType{Slug: "article", Schema: listed}, panel("content", everything), "content"},
		"only the panel marks it":        {CMSContentType{Slug: "article", Schema: plain()}, panel("article", entries, Field{Name: "token", Label: "Token", Type: "password"}), "article"},
		"only the display hints do":      {CMSContentType{Slug: "article", Schema: plain(), UISchema: marked}, panel("content", everything), "content"},
		"hints that no form understands": {CMSContentType{Slug: "article", Schema: plain(), UISchema: misspelled}, panel("content", everything), "content"},
	} {
		for _, show := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/show %v", name, show), func(t *testing.T) {
				id := ""
				site := newDataServer(t, show, func(adm *Admin) error {
					created, entry, err := seedKindForTest(adm, test.kind)
					if err != nil {
						return err
					}
					id = entry
					return test.panel(adm, *created)
				})
				// Entries are found in any channel, so the one in a request must not matter.
				for _, channel := range []string{"", "staging", "unknown"} {
					expectDataAddressesForTest(t, site, test.at, id, channel, show)
				}
			})
		}
	}
}

// expectDataAddressesForTest reads an entry like a client, changes its title, and
// sends all of it back.
func expectDataAddressesForTest(t *testing.T, site dataServer, name, id, channel string, show bool) {
	t.Helper()
	address := "/admin/api/panels/" + name
	read := func(path string) map[string]any {
		t.Helper()
		answer := site.send(t, http.MethodGet, path+"?locale=en", channel, nil)
		if answer.Code != http.StatusOK || !strings.Contains(answer.Body.String(), "ada") {
			t.Fatalf("expected the entry at %s in channel %q, got status %d: %s", path, channel, answer.Code, answer.Body.String())
		}
		if strings.Contains(answer.Body.String(), secretForTest) != show {
			t.Errorf("expected secrets at %s in channel %q: %v, got: %s", path, channel, show, answer.Body.String())
		}
		return decodeJSONMap(t, answer)
	}
	read(address)
	entry := extractMap(read(address + "/" + id)["data"])
	entry["title"] = "After"
	if data, ok := entry["data"].(map[string]any); ok {
		data["title"] = "After"
	}
	answer := site.send(t, http.MethodPut, address+"/"+id+"?locale=en", channel, entry)
	if answer.Code != http.StatusOK || strings.Contains(answer.Body.String(), secretForTest) != show {
		t.Errorf("expected the answer to a change in channel %q to have secrets: %v, got status %d: %s", channel, show, answer.Code, answer.Body.String())
	}
	_, want := withBlocksForTest(nil, secretEntryForTest())
	want["title"] = "After"
	expectStoredForTest(t, site, name, id, want)
}

func expectStoredForTest(t *testing.T, site dataServer, name, id string, want map[string]any) {
	t.Helper()
	panel, _ := site.adm.Registry().Panel(name)
	stored, err := panel.repo.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	expectEntryForTest(t, "entry", extractMap(stored["data"]), want)
	if text := jsonTextForTest(t, stored); strings.Contains(text, entryHiddenKey) {
		t.Errorf("expected no notes in the stored entry, got %s", text)
	}
}

// The panel for all entries also has those whose content type is in another channel.
// Nobody knows then which of their values are secret.
func TestDataAddressesHideEntriesOfUnknownTypes(t *testing.T) {
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show %v", show), func(t *testing.T) {
			id := ""
			site := newDataServer(t, show, func(adm *Admin) error {
				if _, err := adm.contentTypeSvc.CreateContentType(context.Background(), CMSContentType{
					Name: "Note", Slug: "note", Status: "active", Schema: objectForTest(map[string]any{"title": map[string]any{"type": "string"}}),
				}); err != nil {
					return err
				}
				_, entry, err := seedKindForTest(adm, CMSContentType{Slug: "article", Channel: "staging"})
				if err != nil {
					return err
				}
				id = entry
				_, err = adm.RegisterPanel("content", adm.Panel("content").WithRepository(NewCMSContentRepository(adm.contentSvc)).
					FormFields(Field{Name: "title", Label: "Title", Type: "text"}, Field{Name: "marked", Label: "Marked", Type: "text"}))
				return err
			})
			address := "/admin/api/panels/content"
			for channel, known := range map[string]bool{"staging": true, "": false, "unknown": false} {
				for _, path := range []string{address, address + "/" + id} {
					answer := site.send(t, http.MethodGet, path+"?locale=en", channel, nil)
					text := strings.ReplaceAll(answer.Body.String(), secretForTest+" marked", "")
					if answer.Code != http.StatusOK || !strings.Contains(text, "Before") || strings.Contains(text, secretForTest) != show {
						t.Errorf("expected secrets at %s in channel %q: %v, got status %d: %s", path, channel, show, answer.Code, text)
					}
					if strings.Contains(text, `"ada"`) != (show || known) {
						t.Errorf("expected other values at %s in channel %q: %v, got %s", path, channel, show || known, text)
					}
					// The panel itself describes this field, so it is no secret there.
					if marked := strings.Contains(answer.Body.String(), secretForTest+" marked"); marked != (show || !known) {
						t.Errorf("expected the field of the panel at %s in channel %q: %v, got %s", path, channel, show || !known, answer.Body.String())
					}
				}
			}
			answer := site.send(t, http.MethodGet, address+"/"+id+"?locale=en", "", nil)
			entry := extractMap(decodeJSONMap(t, answer)["data"])
			if changed := site.send(t, http.MethodPut, address+"/"+id+"?locale=en", "", entry); changed.Code != http.StatusOK {
				t.Fatalf("send the entry back: status %d: %s", changed.Code, changed.Body.String())
			}
			_, want := withBlocksForTest(nil, secretEntryForTest())
			expectStoredForTest(t, site, "content", id, want)
		})
	}
}

// failingCMS has lost its database.
type failingCMS struct {
	CMSContentTypeService
	CMSContentService
}

func (failingCMS) ContentTypeBySlug(context.Context, string) (*CMSContentType, error) {
	return nil, errors.New("connection lost")
}

func (failingCMS) ContentTypes(context.Context) ([]CMSContentType, error) {
	return nil, errors.New("connection lost")
}

func (failingCMS) BlockDefinitions(context.Context) ([]CMSBlockDefinition, error) {
	return nil, errors.New("connection lost")
}

// Without its definitions nobody knows what an entry of the CMS has to hide. Other
// panels do not need them.
func TestDataAddressesDoNotGuessWithoutTheCMS(t *testing.T) {
	title := Field{Name: "title", Label: "Title", Type: "text"}
	for name, test := range map[string]struct {
		repository func(adm *Admin, kind CMSContentType) Repository
		lost       func(adm *Admin, cms failingCMS)
		answers    bool
	}{
		"entries of any type": {func(adm *Admin, _ CMSContentType) Repository { return NewCMSContentRepository(adm.contentSvc) }, func(adm *Admin, cms failingCMS) {
			adm.contentTypeSvc = cms
		}, false},
		"entries of an unknown type": {func(adm *Admin, _ CMSContentType) Repository {
			return NewCMSContentTypeEntryRepository(adm.contentSvc, CMSContentType{Slug: "article"})
		}, func(adm *Admin, cms failingCMS) { adm.contentTypeSvc = cms }, false},
		"entries with blocks": {func(adm *Admin, kind CMSContentType) Repository {
			return NewCMSContentTypeEntryRepository(adm.contentSvc, kind)
		}, func(adm *Admin, cms failingCMS) { adm.contentSvc = cms }, false},
		"entries of a known type": {func(adm *Admin, kind CMSContentType) Repository {
			return NewCMSContentTypeEntryRepository(adm.contentSvc, kind)
		}, func(adm *Admin, cms failingCMS) { adm.contentTypeSvc = cms }, true},
		"entries of others": {func(*Admin, CMSContentType) Repository {
			repository := NewMemoryRepository()
			if _, err := repository.Create(context.Background(), map[string]any{"title": "Before", "login": "ada"}); err != nil {
				t.Fatalf("seed entry: %v", err)
			}
			return repository
		}, func(adm *Admin, cms failingCMS) { adm.contentTypeSvc, adm.contentSvc = cms, cms }, true},
	} {
		t.Run(name, func(t *testing.T) {
			id := ""
			site := newDataServer(t, false, func(adm *Admin) error {
				created, entry, err := seedKindForTest(adm, CMSContentType{Slug: "article"})
				if err != nil {
					return err
				}
				if id = entry; name == "entries of others" {
					id = "1"
				}
				_, err = adm.RegisterPanel("news", adm.Panel("news").WithRepository(test.repository(adm, *created)).FormFields(title))
				return err
			})
			test.lost(site.adm, failingCMS{site.adm.contentTypeSvc, site.adm.contentSvc})
			for _, path := range []string{"/admin/api/panels/news", "/admin/api/panels/news/" + id} {
				answer := site.send(t, http.MethodGet, path, "", nil)
				if (answer.Code == http.StatusOK) != test.answers || strings.Contains(answer.Body.String(), secretForTest) {
					t.Errorf("expected an answer without secrets at %s: %v, got status %d: %s", path, test.answers, answer.Code, answer.Body.String())
				}
			}
		})
	}
}

// cmsWithoutBlocks has no definitions of blocks at all.
type cmsWithoutBlocks struct{ CMSContentService }

func (cmsWithoutBlocks) BlockDefinitions(context.Context) ([]CMSBlockDefinition, error) {
	return nil, ErrNotFound
}

// A host can use the CMS without block definitions. What the fields of an entry say
// about its blocks counts all the same.
func TestEntriesDoNotNeedBlockDefinitions(t *testing.T) {
	adm, panel := &Admin{contentSvc: cmsWithoutBlocks{}}, &Panel{name: "article"}
	schema, stored := withBlocksForTest(objectForTest(map[string]any{"title": map[string]any{"type": "string"}, "blocked_by": map[string]any{"type": "string"}}),
		map[string]any{"title": "Before", "blocked_by": "Ada"})
	shown, err := adm.HideEntryValues(t.Context(), panel, schema, nil, stored)
	if text := jsonTextForTest(t, shown); err != nil || !strings.Contains(text, "Ada") {
		t.Errorf("expected the entry, got %s (%v)", text, err)
	}
	if _, shown, err = adm.PrepareEntryForm(t.Context(), panel, schema, nil, stored, nil, "en"); err != nil || toString(shown["blocked_by"]) != "Ada" {
		t.Errorf("expected the values of a form, got %v (%v)", shown, err)
	}
}

// secretPanelForTest returns the data addresses of a panel with one secret entry.
func secretPanelForTest(t *testing.T, show bool, configure func(*Panel)) (*panelBinding, *MemoryRepository) {
	t.Helper()
	repository := NewMemoryRepository()
	entry := secretEntryForTest()
	entry["status"], entry["locale"], entry["family_id"] = "draft", "en", "family"
	if _, err := repository.Create(context.Background(), entry); err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	panel := &Panel{name: "notes", repo: repository, formSchema: secretSchemaForTest()}
	configure(panel)
	return &panelBinding{admin: &Admin{config: Config{DefaultLocale: "en", ShowSensitiveValues: show}}, name: "notes", panel: panel}, repository
}

func TestDataAddressesHideSecretsInEveryAnswer(t *testing.T) {
	everyone := editorialForTest{}
	for name, test := range map[string]struct {
		panel  func(*Panel)
		answer func(*panelBinding, router.Context) (any, error)
	}{
		"list": {func(*Panel) {}, func(b *panelBinding, c router.Context) (any, error) {
			records, _, _, _, _, err := b.List(c, "en", boot.ListOptions{Page: 1, PerPage: 10})
			return records, err
		}},
		"translations in a list": {
			func(panel *Panel) {
				entry := secretEntryForTest()
				entry["id"], entry["status"], entry["locale"], entry["family_id"] = "1", "draft", "en", "family"
				panel.repo = &translationActionRepoStub{list: []map[string]any{entry}}
				panel.translationPolicy = readinessPolicyStub{ok: true, req: TranslationRequirements{Locales: []string{"en", "es"}}}
				panel.actions = []Action{{Name: CreateTranslationKey}}
			},
			func(b *panelBinding, c router.Context) (any, error) {
				records, _, _, _, _, err := b.List(c, "en", boot.ListOptions{
					Page: 1, PerPage: 10, Filters: map[string]any{"group_by": "family_id", "channel": "production"},
					Predicates: []boot.ListPredicate{{Field: "group_by", Operator: "eq", Values: []string{"family_id"}}},
				})
				if err == nil && (len(records) != 1 || len(extractMap(records[0]["parent"])) == 0) {
					return nil, fmt.Errorf("expected one family of translations, got %v", records)
				}
				return records, err
			},
		},
		"entry": {func(*Panel) {}, func(b *panelBinding, c router.Context) (any, error) { return b.Detail(c, "en", "1") }},
		"new entry": {func(*Panel) {}, func(b *panelBinding, c router.Context) (any, error) {
			return b.Create(c, "en", secretEntryForTest())
		}},
		"change": {func(*Panel) {}, func(b *panelBinding, c router.Context) (any, error) {
			return b.Update(c, "en", "1", map[string]any{"title": "Before"})
		}},
		"workflow": {
			func(panel *Panel) {
				panel.workflow, panel.actions = &translationWorkflowAliasStub{}, []Action{{Name: "publish"}}
			},
			func(b *panelBinding, c router.Context) (any, error) {
				response, err := b.Action(c, "en", "publish", map[string]any{"id": "1"})
				return response.Data["record"], err
			},
		},
		"website": {
			func(panel *Panel) {
				if err := panel.BindEditorial(everyone); err != nil {
					t.Fatalf("bind website: %v", err)
				}
			},
			func(b *panelBinding, c router.Context) (any, error) {
				response, err := b.Action(c, "en", "submit", map[string]any{"id": "1"})
				return response.Data, err
			},
		},
	} {
		for _, show := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/show %v", name, show), func(t *testing.T) {
				binding, _ := secretPanelForTest(t, show, test.panel)
				answer, err := test.answer(binding, newPanelBindingMockContext())
				if err != nil {
					t.Fatalf("expected an answer, got %v", err)
				}
				text := jsonTextForTest(t, answer)
				if !strings.Contains(text, "Before") || !strings.Contains(text, "ada") {
					t.Fatalf("expected the entry, got %s", text)
				}
				if strings.Contains(text, secretForTest) != show {
					t.Errorf("expected secrets in the answer: %v, got %s", show, text)
				}
			})
		}
	}
}

// editorialForTest is a website with one secret entry.
type editorialForTest struct{}

func (editorialForTest) AllowWrite(router.Context) bool { return true }

func (editorialForTest) Read(AdminContext, string) (map[string]any, error) {
	return secretEntryForTest(), nil
}

func (editorialForTest) Write(AdminContext, string, string, map[string]any) (map[string]any, error) {
	return secretEntryForTest(), nil
}

func TestNavigationAddressHidesSecrets(t *testing.T) {
	adm, server, id := newContentNavigationTestServer(t, map[string]any{
		"enabled": true, "eligible_locations": []string{"site.main"}, "allow_instance_override": true,
	}, map[string]bool{"page:read": true, "page:update": true})
	ctx := context.Background()
	kind, err := adm.contentTypeSvc.ContentTypeBySlug(ctx, "page")
	if err != nil {
		t.Fatalf("get content type: %v", err)
	}
	kind.Schema = secretSchemaForTest()
	if _, err = adm.contentTypeSvc.UpdateContentType(ctx, *kind); err != nil {
		t.Fatalf("update content type: %v", err)
	}
	panel, _ := adm.Registry().Panel("page")
	if _, err = panel.repo.Update(ctx, id, map[string]any{"data": secretEntryForTest()}); err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	site := dataServer{adm: adm, server: server}
	path := mustResolveURL(t, adm.URLs(), adminAPIGroupName(adm.config), "content.navigation", map[string]string{"type": "page", "id": id}, nil)
	answer := site.send(t, http.MethodPatch, path, "", map[string]any{"_navigation": map[string]any{"site.main": "show"}})
	if answer.Code != http.StatusOK || !strings.Contains(answer.Body.String(), "ada") || strings.Contains(answer.Body.String(), secretForTest) {
		t.Errorf("expected the entry without secrets, got status %d: %s", answer.Code, answer.Body.String())
	}
}

// A client that sends an entry back says nothing about secrets that it never saw.
func TestDataAddressesChangeOnlyTheSecretsThatAClientNames(t *testing.T) {
	stored := secretEntryForTest()
	rows := mustAs[[]any](stored["rows"])
	for name, test := range map[string]struct {
		change func(shown map[string]any) map[string]any
		want   map[string]any
	}{
		"everything back": {func(shown map[string]any) map[string]any { return shown }, stored},
		"one key":         {func(map[string]any) map[string]any { return map[string]any{"title": "After"} }, map[string]any{"title": "After", "token": stored["token"], "rows": rows}},
		"without notes":   {func(shown map[string]any) map[string]any { return mustAs[map[string]any](withoutNotesForTest(shown)) }, stored},
		"new value":       {func(map[string]any) map[string]any { return map[string]any{"token": "new"} }, map[string]any{"token": "new", "marked": stored["marked"]}},
		"no value":        {func(map[string]any) map[string]any { return map[string]any{"token": nil, "marked": ""} }, map[string]any{"token": nil, "marked": "", "login": stored["login"]}},
		"form sent by a script": {func(map[string]any) map[string]any {
			return map[string]any{"token": "", "token__hidden": "true", "marked": "", "marked__hidden": "true", "marked__clear": "true", "login": map[string]any{"user": "ada", "pass": "", "pass__hidden": "true"}}
		}, map[string]any{"token": stored["token"], "marked": "", "login": stored["login"], "token__hidden": nil, "marked__clear": nil}},
		"part of an object": {func(map[string]any) map[string]any { return map[string]any{"login": map[string]any{"user": "eve"}} }, map[string]any{"login": map[string]any{"user": "eve", "pass": secretForTest + " pass"}}},
		"object without one": {func(map[string]any) map[string]any {
			return map[string]any{"login": map[string]any{"user": "eve", "pass": nil}}
		}, map[string]any{"login": map[string]any{"user": "eve", "pass": nil}}},
		"rows moved": {func(shown map[string]any) map[string]any {
			list := mustAs[[]any](shown["rows"])
			return map[string]any{"rows": []any{list[1], map[string]any{"name": "new"}, list[0]}}
		}, map[string]any{"rows": []any{rows[1], map[string]any{"name": "new"}, rows[0]}}},
		"row removed": {func(shown map[string]any) map[string]any {
			return map[string]any{"rows": mustAs[[]any](shown["rows"])[1:]}
		}, map[string]any{"rows": rows[1:]}},
	} {
		t.Run(name, func(t *testing.T) {
			binding, repository := secretPanelForTest(t, false, func(*Panel) {})
			c := newPanelBindingMockContext()
			answer, err := binding.Detail(c, "en", "1")
			if err != nil {
				t.Fatalf("read entry: %v", err)
			}
			if _, err = binding.Update(c, "en", "1", test.change(mustAs[map[string]any](answer["data"]))); err != nil {
				t.Fatalf("change entry: %v", err)
			}
			record, err := repository.Get(context.Background(), "1")
			if err != nil {
				t.Fatalf("get entry: %v", err)
			}
			expectEntryForTest(t, "entry", record, test.want)
			if text := jsonTextForTest(t, record); strings.Contains(text, entryHiddenKey) {
				t.Errorf("expected no notes in the stored entry, got %s", text)
			}
		})
	}
}

func withoutNotesForTest(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for key, part := range typed {
			if key != entryHiddenKey {
				out[key] = withoutNotesForTest(part)
			}
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i := range typed {
			out[i] = withoutNotesForTest(typed[i])
		}
		return out
	default:
		return value
	}
}

func TestDataAddressesRefuseChangesThatWouldLoseSecrets(t *testing.T) {
	binding, repository := secretPanelForTest(t, false, func(*Panel) {})
	before, err := repository.Get(context.Background(), "1")
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	text := jsonTextForTest(t, before)
	_, err = binding.Update(newPanelBindingMockContext(), "en", "1", map[string]any{"title": "After", "rows": []any{map[string]any{"name": "one or two?"}}})
	if err == nil || !strings.Contains(err.Error(), TextCodeConflict) {
		t.Errorf("expected a conflict, got %v", err)
	}

	// Somebody who may only read entries cannot find out what is stored.
	binding.panel.authorizer = selectiveAuthorizer{allowed: map[string]bool{"notes.view": true}}
	binding.panel.permissions = PanelPermissions{View: "notes.view", Edit: "notes.edit"}
	for _, body := range []map[string]any{{"title": "After"}, {"rows": []any{map[string]any{"name": "one or two?"}}}} {
		if _, err = binding.Update(newPanelBindingMockContext(), "en", "1", body); !errors.Is(err, ErrForbidden) && !strings.Contains(fmt.Sprint(err), TextCodeForbidden) {
			t.Errorf("expected no permission to send %v, got %v", body, err)
		}
	}
	after, err := repository.Get(context.Background(), "1")
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	if got := jsonTextForTest(t, after); got != text {
		t.Errorf("expected the entry to stay %s, got %s", text, got)
	}
}
