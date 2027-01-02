package quickstart

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	fiber "github.com/gofiber/fiber/v2"
	"github.com/goliatone/go-admin/admin"
	"github.com/goliatone/go-admin/pkg/client"
	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	router "github.com/goliatone/go-router"
	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/mock"
	"golang.org/x/net/html"
)

// jsonForms saves entries through the form of a panel.
type jsonForms struct {
	repo    *admin.MemoryRepository
	handler *contentEntryHandlers
	query   map[string]string
}

// jsonAnswer is what a person gets after a save: another page, or the form again.
type jsonAnswer struct {
	status int
	saved  bool
	form   string
	view   router.ViewContext
	body   string
	err    error
}

// problems returns the list at the top of the form.
func (a jsonAnswer) problems(t *testing.T) []string {
	t.Helper()
	root, err := html.Parse(strings.NewReader(a.form))
	if err != nil {
		t.Fatalf("parse form: %v", err)
	}
	var found []string
	for node := range root.Descendants() {
		if node.Data == "li" && node.FirstChild != nil {
			found = append(found, strings.TrimSpace(node.FirstChild.Data))
		}
	}
	return found
}

// sends returns what the browser sends when nobody touches the form. The
// indentation of a text depends on the version of go-formgen.
func (a jsonAnswer) sends(t *testing.T) url.Values {
	t.Helper()
	return plainSpaces(submittedByForm(t, a.form))
}

func plainSpaces(values url.Values) url.Values {
	for _, texts := range values {
		for i := range texts {
			texts[i] = strings.Join(strings.Fields(texts[i]), " ")
		}
	}
	return values
}

func newJSONForms(t *testing.T, deps admin.Dependencies, configure func(*admin.PanelBuilder), options ...func(*admin.Config)) jsonForms {
	t.Helper()
	cfg := admin.Config{BasePath: "/admin", DefaultLocale: "en", AuthConfig: &admin.AuthConfig{AllowUnauthenticatedRoutes: true}}
	for _, option := range options {
		option(&cfg)
	}
	adm, err := admin.New(cfg, deps)
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	if _, ok := any(validator).(jsonFieldVisitor); !ok {
		t.Skip("root module predates the check of JSON fields")
	}
	forms := jsonForms{repo: admin.NewMemoryRepository()}
	panel := (&admin.PanelBuilder{}).WithRepository(forms.repo)
	configure(panel)
	if _, err = adm.RegisterPanel("pages", panel); err != nil {
		t.Fatalf("register panel: %v", err)
	}
	forms.handler = &contentEntryHandlers{
		admin: adm, cfg: cfg, formTemplate: "resources/content/form", formRenderer: validator,
		templateExists: func(string) bool { return true },
	}
	return forms
}

func (f jsonForms) send(t *testing.T, action func(router.Context, string) error, id, contentType, body string) jsonAnswer {
	t.Helper()
	answer := jsonAnswer{}
	ctx := router.NewMockContext()
	ctx.ParamsM["id"] = id
	ctx.HeadersM["Content-Type"] = contentType
	maps.Copy(ctx.QueriesM, f.query)
	ctx.On("Context").Return(context.Background())
	ctx.On("Body").Return([]byte(body)).Maybe()
	ctx.On("Redirect", mock.Anything).Run(func(mock.Arguments) { answer.saved = true }).Return(nil).Maybe()
	ctx.On("Render", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		answer.view = requireTestValue[router.ViewContext](t, args.Get(1), "view")
		answer.form = anyToString(answer.view["form_html"])
	}).Return(nil).Maybe()
	answer.err = action(ctx, "pages")
	answer.status, answer.body = ctx.StatusCodeM, ctx.ResponseBodyM
	return answer
}

func (f jsonForms) create(t *testing.T, values url.Values) jsonAnswer {
	t.Helper()
	return f.send(t, f.handler.createForPanel, "", "application/x-www-form-urlencoded", values.Encode())
}

func (f jsonForms) update(t *testing.T, id string, values url.Values) jsonAnswer {
	t.Helper()
	return f.send(t, f.handler.updateForPanel, id, "application/x-www-form-urlencoded", values.Encode())
}

func (f jsonForms) stored(t *testing.T, id string) map[string]any {
	t.Helper()
	record, err := f.repo.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get record: %v", err)
	}
	return record
}

// jsonFormSchema has JSON fields everywhere a form can have them, beside fields
// that take the same text as it is.
func jsonFormSchema() map[string]any {
	text, free := map[string]any{"type": "string"}, map[string]any{"type": "object"}
	named := func(title string, schema map[string]any) map[string]any {
		out := deepCloneAnyMap(schema)
		out["title"] = title
		return out
	}
	object := func(properties map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": properties}
	}
	return object(map[string]any{
		"title":    named("Title", text),
		"example":  named("Example", map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "json-editor"}}),
		"settings": named("Display settings", free),
		"tags":     named("Tags", map[string]any{"type": "array"}),
		"words":    named("Words", map[string]any{"type": "array", "items": text}),
		"seo":      named("Search", object(map[string]any{"data": named("Data", free), "note": text})),
		"links":    named("Links", map[string]any{"type": "array", "items": object(map[string]any{"label": text, "options": named("Options", free)})}),
		"sections": named("Sections", map[string]any{
			"type": "array", "x-formgen": map[string]any{"widget": "block"}, "items": map[string]any{"oneOf": []any{
				named("Hero", object(map[string]any{"_type": map[string]any{"const": "hero", "default": "hero"}, "layout": named("Layout", free)})),
			}},
		}),
	})
}

func newJSONSchemaForms(t *testing.T) jsonForms {
	t.Helper()
	return newJSONForms(t, admin.Dependencies{}, func(panel *admin.PanelBuilder) { panel.FormSchema(jsonFormSchema()) })
}

const brokenSettings = "{\r\n  \"theme\": \"dark\",\r\n  \"columns\": 4\r\n"

func TestContentEntryRefusesBrokenJSON(t *testing.T) {
	invalid, single := "Not saved: this isn't valid JSON.", "Not saved: this needs an object in { } or a list in [ ]."
	for name, test := range map[string]struct {
		values   url.Values
		problems []string
	}{
		"missing bracket":  {url.Values{"settings": {brokenSettings}}, []string{"Display settings – " + invalid + " Look at line 3."}},
		"comma too many":   {url.Values{"settings": {`{"theme":"dark",}`}}, []string{"Display settings – " + invalid}},
		"second line":      {url.Values{"settings": {"{\r\n  \"theme\" \"dark\",\r\n  \"columns\": 4\r\n}"}}, []string{"Display settings – " + invalid + " Look at line 2."}},
		"no JSON at all":   {url.Values{"settings": {"dark"}}, []string{"Display settings – " + invalid}},
		"huge number":      {url.Values{"settings": {"{\r\n\"columns\": 1e999\r\n}"}}, []string{"Display settings – " + invalid}},
		"single number":    {url.Values{"settings": {"5"}}, []string{"Display settings – " + single}},
		"single text":      {url.Values{"settings": {`"dark"`}}, []string{"Display settings – " + single}},
		"list":             {url.Values{"tags": {`["news", "sport"`}}, []string{"Tags – " + invalid}},
		"word in a list":   {url.Values{"tags": {"news"}}, []string{"Tags – " + invalid}},
		"object in object": {url.Values{"seo.data": {`{"a":`}, "seo.note": {"Kept"}}, []string{"Search › Data – " + invalid}},
		"object in row": {
			url.Values{"links[0].label": {"Home"}, "links[0].options": {"{}"}, "links[1].label": {"Shop"}, "links[1].options": {`{"new": yes}`}},
			[]string{"Links › 2 › Options – " + invalid},
		},
		"object in block": {
			url.Values{"sections": {`[{"_type":"hero","layout":{}},{"_type":"hero","layout":"{\"wide\": true"}]`}},
			[]string{"Sections › 2. Hero › Layout – " + invalid},
		},
		"two fields": {url.Values{"settings": {"{"}, "tags": {"["}}, []string{"Display settings – " + invalid, "Tags – " + invalid}},
	} {
		t.Run(name, func(t *testing.T) {
			forms := newJSONSchemaForms(t)
			before := map[string]any{"title": "Before", "settings": map[string]any{"theme": "dark"}, "tags": []any{"old"}}
			if _, err := forms.repo.Create(context.Background(), before); err != nil {
				t.Fatalf("seed entry: %v", err)
			}
			stored := forms.stored(t, "1")
			test.values.Set("title", "After")
			answers := map[string]jsonAnswer{"update": forms.update(t, "1", test.values), "create": forms.create(t, test.values)}
			if got := forms.stored(t, "1"); !reflect.DeepEqual(got, stored) {
				t.Errorf("expected the entry to stay %v, got %v", stored, got)
			}
			if _, total, err := forms.repo.List(context.Background(), admin.ListOptions{}); err != nil || total != 1 {
				t.Errorf("expected no new entry, got %d entries and error %v", total, err)
			}
			for action, answer := range answers {
				if answer.saved || answer.status != http.StatusUnprocessableEntity {
					t.Fatalf("%s: expected the form again, got status %d, saved %v", action, answer.status, answer.saved)
				}
				if got := answer.problems(t); !reflect.DeepEqual(got, test.problems) {
					t.Errorf("%s: expected problems %q, got %q", action, test.problems, got)
				}
				if isEdit := action == "update"; answer.view["is_edit"] != isEdit {
					t.Errorf("%s: expected is_edit %v, got %v", action, isEdit, answer.view["is_edit"])
				}
				sends := answer.sends(t)
				for field, typed := range plainSpaces(test.values) {
					if !reflect.DeepEqual(sends[field], typed) {
						t.Errorf("%s: expected the form to keep %s %q, got %q", action, field, typed, sends[field])
					}
				}
			}
		})
	}
}

func TestContentEntrySavesEverythingElse(t *testing.T) {
	for name, test := range map[string]struct {
		field string
		typed string
		want  any
	}{
		"object":               {"settings", `{"theme":"dark"}`, map[string]any{"theme": "dark"}},
		"list in an object":    {"settings", `[1, 2]`, []any{1.0, 2.0}},
		"emptied object":       {"settings", "", map[string]any{}},
		"blank object":         {"settings", " \r\n ", map[string]any{}},
		"null":                 {"settings", "null", nil},
		"list":                 {"tags", `["news"]`, []any{"news"}},
		"emptied list":         {"tags", "", []any{}},
		"null in a list":       {"tags", "null", nil},
		"word in a plain list": {"words", "{news", []any{"{news"}},
		"text":                 {"title", "{5", "{5"},
		"example in a text":    {"example", `{"theme":`, `{"theme":`},
		"unknown field":        {"other", "{broken", "{broken"},
	} {
		t.Run(name, func(t *testing.T) {
			forms := newJSONSchemaForms(t)
			if _, err := forms.repo.Create(context.Background(), map[string]any{"settings": map[string]any{"old": true}, "tags": []any{"old"}}); err != nil {
				t.Fatalf("seed entry: %v", err)
			}
			values := url.Values{test.field: {test.typed}}
			for id, answer := range map[string]jsonAnswer{"1": forms.update(t, "1", values), "2": forms.create(t, values)} {
				if !answer.saved {
					t.Fatalf("entry %s: expected it to be saved, got status %d and %q", id, answer.status, answer.problems(t))
				}
				if got, ok := forms.stored(t, id)[test.field]; !ok || !reflect.DeepEqual(got, test.want) {
					t.Errorf("entry %s: expected %#v, got %#v", id, test.want, got)
				}
			}
		})
	}
}

// Entries from before the check can have broken text. It stays as it is until
// somebody changes it, so that the other fields can be saved.
func TestContentEntryKeepsStoredBrokenJSON(t *testing.T) {
	broken := "{\n\n    \"theme\": \"dark\",\n  \"columns\": 4\n"
	// This is how go-formgen v0.35.1 and a browser send it back.
	drawn := "{\r\n          \"theme\": \"dark\",\r\n          \"columns\": 4"
	stored := map[string]any{
		"title":    "Before",
		"settings": broken,
		"tags":     "[1, 2",
		"seo":      map[string]any{"data": 5, "note": "Kept"},
		"links":    []any{map[string]any{"label": "Home"}, map[string]any{"label": "Shop", "options": "{yes"}},
		"sections": []any{map[string]any{"_type": "hero", "layout": "{no"}},
	}
	untouched := func() url.Values {
		return url.Values{
			"title":    {"After"},
			"settings": {drawn},
			"tags":     {"[1, 2"},
			"seo.data": {"5"}, "seo.note": {"Kept"},
			// Somebody removed the first row.
			"links[0].label": {"Shop"}, "links[0].options": {"{yes"},
			"sections": {`[{"_type":"hero","layout":"{no"}]`},
		}
	}
	want := map[string]any{
		"title": "After", "settings": broken, "tags": "[1, 2", "seo": stored["seo"], "sections": stored["sections"],
		"links": []any{map[string]any{"label": "Shop", "options": "{yes"}},
	}
	forms := newJSONSchemaForms(t)
	save := func(values url.Values) jsonAnswer {
		t.Helper()
		created, err := forms.repo.Create(context.Background(), deepCloneAnyMap(stored))
		if err != nil {
			t.Fatalf("seed entry: %v", err)
		}
		id := anyToString(created["id"])
		answer := forms.update(t, id, values)
		for name, value := range want {
			if !answer.saved {
				value = stored[name]
			}
			if got := forms.stored(t, id)[name]; !reflect.DeepEqual(got, value) {
				t.Errorf("expected %s %#v, got %#v", name, value, got)
			}
		}
		return answer
	}
	if answer := save(untouched()); !answer.saved {
		t.Errorf("expected the untouched text to pass, got %q", answer.problems(t))
	}
	for name, typed := range map[string]string{
		"settings":         drawn + ",",
		"tags":             "[1, 2, 3",
		"seo.data":         "6",
		"links[0].options": "{no",
		"sections":         `[{"_type":"hero","layout":"{yes"}]`,
	} {
		values := untouched()
		values.Set(name, typed)
		if answer := save(values); answer.saved || len(answer.problems(t)) != 1 {
			t.Errorf("%s: expected only the changed text to be refused, got saved %v and %q", name, answer.saved, answer.problems(t))
		}
	}
}

// Some lists say which rows they sent. Then the form that comes back must not
// show rows again that somebody has just removed.
func TestContentEntryRefusedFormLeavesRemovedRowsOut(t *testing.T) {
	forms := newJSONSchemaForms(t)
	forms.handler.updateIntent = ContentEntryUpdateIntentPolicy{Arrays: map[string]ContentEntryUpdateIntentArrayPolicy{
		"links": {Mode: "patch", Identity: []string{"label"}},
	}}
	links := []any{map[string]any{"label": "Home", "options": map[string]any{}}, map[string]any{"label": "Shop", "options": map[string]any{"new": true}}}
	if _, err := forms.repo.Create(context.Background(), map[string]any{"links": links}); err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	for name, test := range map[string]struct {
		values url.Values
		labels []string
	}{
		"first row removed": {
			url.Values{"links[0].label": {"Home"}, "links[0]._delete": {"true"}, "links[1].label": {"Shop"}, "links[1].options": {"{new"}},
			[]string{"Shop"},
		},
		"all rows removed": {url.Values{"links__clear": {"true"}, "settings": {"{new"}}, nil},
	} {
		test.values.Set("links__present", "true")
		test.values.Set("links__complete", "true")
		answer := forms.update(t, "1", test.values)
		if answer.saved || len(answer.problems(t)) != 1 {
			t.Fatalf("%s: expected one problem, got %q, saved %v and error %v", name, answer.problems(t), answer.saved, answer.err)
		}
		var labels []string
		sends := answer.sends(t)
		for i := range links {
			labels = append(labels, sends[fmt.Sprintf("links[%d].label", i)]...)
		}
		if !slices.Equal(labels, test.labels) {
			t.Errorf("%s: expected the rows %q, got %q", name, test.labels, labels)
		}
	}
	if got := forms.stored(t, "1")["links"]; !reflect.DeepEqual(got, links) {
		t.Errorf("expected nothing to be saved, got %v", got)
	}
}

// Other programs may send the entries of a list one by one.
func TestContentEntryTakesRepeatedValuesForAList(t *testing.T) {
	forms := newJSONSchemaForms(t)
	if answer := forms.create(t, url.Values{"tags": {"news", "sport"}}); !answer.saved {
		t.Fatalf("expected the list to be saved, got %q", answer.problems(t))
	}
	if got, want := forms.stored(t, "1")["tags"], []any{"news", "sport"}; !reflect.DeepEqual(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

// Programs send and get JSON. They keep the answers they know.
func TestContentEntryChecksOnlyForms(t *testing.T) {
	forms := newJSONSchemaForms(t)
	body := `{"settings": "{broken"}`
	if answer := forms.send(t, forms.handler.createForPanel, "", "application/json", body); !answer.saved {
		t.Errorf("expected a JSON request to be saved, got status %d", answer.status)
	}
	forms.handler.formRenderer = nil
	if answer := forms.create(t, url.Values{"settings": {"{broken"}}); !answer.saved {
		t.Errorf("expected a save without forms to pass, got status %d", answer.status)
	}
}

// websiteStub keeps one entry with a revision and notes what it is asked to write.
type websiteStub struct {
	entry    map[string]any
	readOnly bool
	writes   []string
}

func (w *websiteStub) AllowWrite(router.Context) bool { return !w.readOnly }

func (w *websiteStub) Read(admin.AdminContext, string) (map[string]any, error) {
	return deepCloneAnyMap(w.entry), nil
}

func (w *websiteStub) Write(_ admin.AdminContext, operation, _ string, _ map[string]any) (map[string]any, error) {
	w.writes = append(w.writes, operation)
	return map[string]any{"id": "1"}, nil
}

func TestWebsiteEditorRefusesBrokenJSON(t *testing.T) {
	forms := newJSONSchemaForms(t)
	panel, ok := forms.handler.admin.Registry().Panel("pages")
	if !ok {
		t.Fatal("expected the panel")
	}
	website := &websiteStub{entry: map[string]any{"id": "1", "revision": 3, "expected": "abc", "title": "Before", "settings": map[string]any{}}}
	if err := panel.BindEditorial(website); err != nil {
		t.Fatalf("bind website: %v", err)
	}
	values := func(more url.Values) url.Values {
		out := url.Values{"title": {"After"}, "settings": {brokenSettings}, "revision": {"3"}, "expected": {"abc"}}
		maps.Copy(out, more)
		return out
	}
	for name, answer := range map[string]jsonAnswer{"save": forms.update(t, "1", values(nil)), "new entry": forms.create(t, values(nil))} {
		if answer.saved || answer.status != http.StatusUnprocessableEntity || len(answer.problems(t)) != 1 {
			t.Errorf("%s: expected the form with one problem, got status %d and %q", name, answer.status, answer.problems(t))
		}
		if sends := answer.sends(t); sends.Get("title") != "After" || sends.Get("settings") != strings.Join(strings.Fields(brokenSettings), " ") {
			t.Errorf("%s: expected the form to keep what was typed, got %v", name, sends)
		}
	}
	// A form with the newest revision would hide that somebody else has saved.
	for name, newer := range map[string]url.Values{"revision": {"revision": {"2"}}, "expected": {"expected": {"old"}}} {
		if answer := forms.update(t, "1", values(newer)); answer.status != http.StatusConflict || !strings.Contains(answer.body, "This revision has changed") {
			t.Errorf("%s: expected the page for an outdated revision, got status %d and %q", name, answer.status, answer.body)
		}
	}
	if len(website.writes) > 0 {
		t.Errorf("expected nothing to be written, got %v", website.writes)
	}
	// Buttons such as Publish use the saved revision and do not store the form.
	if answer := forms.update(t, "1", values(url.Values{"website_action": {"publish"}})); !answer.saved || !reflect.DeepEqual(website.writes, []string{"publish"}) {
		t.Errorf("expected the entry to be published, got status %d and %v", answer.status, website.writes)
	}
	website.readOnly = true
	for name, answer := range map[string]jsonAnswer{"save": forms.update(t, "1", values(nil)), "new entry": forms.create(t, values(nil))} {
		if !errors.Is(answer.err, admin.ErrForbidden) {
			t.Errorf("%s: expected a person without permission to be stopped first, got %v and status %d", name, answer.err, answer.status)
		}
	}
}

// formOptionsRecorder draws nothing and remembers the options of a form.
type formOptionsRecorder struct{ options *formgenrender.RenderOptions }

func (r formOptionsRecorder) RenderForm(_ context.Context, _ map[string]any, _ admin.SchemaValidationOptions, options formgenrender.RenderOptions) (string, error) {
	*r.options = options
	return "<form></form>", nil
}

func TestContentEntryTranslatesJSONMessages(t *testing.T) {
	forms := newJSONForms(t, admin.Dependencies{Translator: templateTranslatorStub{values: map[string]string{
		"fr:fields.settings":                    "Réglages",
		"fr:formgen.jsonEditor.invalidNotSaved": "Non enregistré : JSON non valide.",
		"fr:formgen.jsonEditor.line":            "Voir la ligne {line}.",
	}}}, func(panel *admin.PanelBuilder) {
		panel.FormFields(admin.Field{Name: "settings", Label: "Settings", LabelKey: "fields.settings", Type: "json"})
	})
	for locale, want := range map[string][]string{
		"fr": {"Réglages – Non enregistré : JSON non valide. Voir la ligne 3.", "Réglages – Not saved: this needs an object in { } or a list in [ ]."},
		"en": {"Settings – Not saved: this isn't valid JSON. Look at line 3.", "Settings – Not saved: this needs an object in { } or a list in [ ]."},
	} {
		forms.query = map[string]string{"locale": locale}
		for i, typed := range []string{brokenSettings, "5"} {
			if got := forms.create(t, url.Values{"settings": {typed}}).problems(t); !reflect.DeepEqual(got, want[i:i+1]) {
				t.Errorf("%s: expected %q, got %q", locale, want[i:i+1], got)
			}
		}
	}

	// go-formgen hands the same messages to the browser when a form opens.
	if _, err := forms.repo.Create(context.Background(), map[string]any{}); err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	options := formgenrender.RenderOptions{}
	forms.handler.formRenderer = formOptionsRecorder{&options}
	forms.query = map[string]string{"locale": "fr"}
	for name, page := range map[string]func(router.Context, string) error{"new": forms.handler.newForPanel, "edit": forms.handler.editForPanel} {
		options = formgenrender.RenderOptions{}
		if answer := forms.send(t, page, "1", "", ""); answer.err != nil || options.Translator == nil {
			t.Fatalf("%s: expected a form with a translator, got error %v", name, answer.err)
		}
		if got, err := options.Translator.Translate(options.Locale, "formgen.jsonEditor.line"); err != nil || got != "Voir la ligne {line}." {
			t.Errorf("%s: unexpected message %q and error %v", name, got, err)
		}
		if got, err := options.Translator.Translate(options.Locale, "fields.settings"); err == nil {
			t.Errorf("%s: expected go-formgen to leave translated labels alone, got %q", name, got)
		}
	}
}

func TestContentEntryShowsThePageAgainOnRealRouters(t *testing.T) {
	forms := newJSONSchemaForms(t)
	if _, err := forms.repo.Create(context.Background(), map[string]any{"title": "Before"}); err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	forms.handler.templateExists = nil
	views, err := NewViewEngine(client.Templates(), WithViewAdmin(forms.handler.admin), WithViewBasePath("/admin"), WithViewReload(false))
	if err != nil {
		t.Fatalf("create views: %v", err)
	}
	request := func() *http.Request {
		body := url.Values{"title": {"After"}, "settings": {`{"html": "</textarea><script>alert(1)</script>"`}}.Encode()
		out := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/admin/content/pages/1", strings.NewReader(body))
		out.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return out
	}
	for name, serve := range map[string]func(*testing.T) *http.Response{
		"fiber": func(t *testing.T) *http.Response {
			t.Helper()
			server := router.NewFiberAdapter(func(*fiber.App) *fiber.App { return fiber.New(fiber.Config{Views: views}) })
			server.Router().Post("/admin/content/:name/:id", forms.handler.Update)
			response, serveErr := server.WrappedRouter().Test(request(), -1)
			if serveErr != nil {
				t.Fatalf("serve: %v", serveErr)
			}
			return response
		},
		"httprouter": func(t *testing.T) *http.Response {
			t.Helper()
			recorder := httptest.NewRecorder()
			params := httprouter.Params{{Key: "name", Value: "pages"}, {Key: "id", Value: "1"}}
			if serveErr := forms.handler.Update(router.NewHTTPRouterContext(recorder, request(), params, views)); serveErr != nil {
				t.Fatalf("serve: %v", serveErr)
			}
			return recorder.Result()
		},
	} {
		t.Run(name, func(t *testing.T) {
			response := serve(t)
			defer closeResponseBody(t, response)
			page, readErr := io.ReadAll(response.Body)
			if readErr != nil {
				t.Fatalf("read page: %v", readErr)
			}
			if response.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf("expected status 422, got %d: %s", response.StatusCode, page)
			}
			for header, want := range map[string]string{"Content-Type": "text/html; charset=utf-8", "Cache-Control": "private, no-store"} {
				if got := response.Header.Get(header); got != want {
					t.Errorf("expected %s %q, got %q", header, want, got)
				}
			}
			for part, want := range map[string]int{"</html>": 1, `value="After"`: 1, "Display settings – Not saved: this isn&#39;t valid JSON.": 1, "<script>alert(1)": 0} {
				if got := strings.Count(string(page), part); got != want {
					t.Errorf("expected %q %d times, got %d", part, want, got)
				}
			}
		})
	}
	if got := forms.stored(t, "1")["title"]; got != "Before" {
		t.Errorf("expected nothing to be saved, got title %v", got)
	}
}
