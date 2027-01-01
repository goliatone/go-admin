package quickstart

import (
	"context"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin"
	fggate "github.com/goliatone/go-featuregate/gate"
	router "github.com/goliatone/go-router"
	"github.com/stretchr/testify/mock"
	"golang.org/x/net/html"
)

type contentEntryStaticFeatureGate map[string]bool

func (g contentEntryStaticFeatureGate) Enabled(_ context.Context, key string, _ ...fggate.ResolveOption) (bool, error) {
	return g[key], nil
}

func TestRenderFormEnrichesContentEntryMediaSchemaHints(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{
		FeatureGate: contentEntryStaticFeatureGate{string(admin.FeatureMedia): true},
	})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}

	ctx := router.NewMockContext()
	ctx.On("Context").Return(context.Background())
	ctx.On("Render", "resources/content/form", mock.MatchedBy(func(arg any) bool {
		viewCtx, ok := arg.(router.ViewContext)
		if !ok {
			return false
		}
		html := strings.TrimSpace(anyToString(viewCtx["form_html"]))
		return strings.Contains(html, `data-component="media_picker"`) &&
			strings.Contains(html, `/admin/api/media/assets`) &&
			strings.Contains(html, `capabilitiesEndpoint`) &&
			strings.Contains(html, `assetUrlTemplate`) &&
			strings.Contains(html, `multiple`)
	})).Return(nil).Once()

	handler := &contentEntryHandlers{
		admin:        adm,
		cfg:          cfg,
		formTemplate: "resources/content/form",
		formRenderer: validator,
		templateExists: func(name string) bool {
			return name == "resources/content/form"
		},
	}

	err = handler.renderForm(
		ctx,
		"pages",
		nil,
		&admin.CMSContentType{
			Name: "Page",
			Slug: "page",
			Schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"gallery": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "string",
						},
						"x-formgen": map[string]any{
							"widget": "media-picker",
							"componentOptions": map[string]any{
								"multiple": true,
							},
						},
					},
				},
			},
		},
		admin.AdminContext{Context: context.Background()},
		map[string]any{},
		nil,
		false,
		"",
	)
	if err != nil {
		t.Fatalf("render form: %v", err)
	}
	ctx.AssertExpectations(t)
}

func TestRenderFormPassesResolvedSemanticThemeToFormgen(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		Theme:         "niceguys",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	adm.WithThemeProvider(func(_ context.Context, selector admin.ThemeSelector) (*admin.ThemeSelection, error) {
		background := "#f8fafc"
		if selector.Name == "preview-theme" {
			background = "#ffffff"
		}
		return &admin.ThemeSelection{
			Name: selector.Name,
			Tokens: map[string]string{
				"form.control.background": background,
				"form.control.text":       "#0a0a0a",
				"color.action.primary":    "#171717",
			},
		}, nil
	})
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}

	ctx := router.NewMockContext()
	ctx.QueriesM["theme"] = "preview-theme"
	ctx.On("Context").Return(context.Background())
	ctx.On("Render", "resources/content/form", mock.MatchedBy(func(arg any) bool {
		viewCtx, ok := arg.(router.ViewContext)
		if !ok {
			return false
		}
		html := anyToString(viewCtx["form_html"])
		return strings.Contains(html, `data-formgen-theme="preview-theme"`) &&
			strings.Contains(html, `data-formgen-semantic="true"`) &&
			strings.Contains(html, `data-formgen-semantic-style`) &&
			strings.Contains(html, `--form-control-background:#ffffff;`)
	})).Return(nil).Once()

	handler := &contentEntryHandlers{
		admin:        adm,
		cfg:          cfg,
		formTemplate: "resources/content/form",
		formRenderer: validator,
		templateExists: func(name string) bool {
			return name == "resources/content/form"
		},
	}
	contentType := &admin.CMSContentType{
		Name: "Page",
		Slug: "page",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"title": map[string]any{"type": "string"},
			},
		},
	}

	if err := handler.renderForm(
		ctx,
		"pages",
		nil,
		contentType,
		admin.AdminContext{Context: context.Background()},
		map[string]any{},
		nil,
		false,
		"",
	); err != nil {
		t.Fatalf("render form: %v", err)
	}
	ctx.AssertExpectations(t)
}

func TestRenderFormWithoutThemePreservesCompatibilityMarkup(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}

	ctx := router.NewMockContext()
	ctx.On("Context").Return(context.Background())
	ctx.On("Render", "resources/content/form", mock.MatchedBy(func(arg any) bool {
		viewCtx, ok := arg.(router.ViewContext)
		if !ok {
			return false
		}
		html := anyToString(viewCtx["form_html"])
		return !strings.Contains(html, `data-formgen-semantic="true"`) &&
			!strings.Contains(html, `data-formgen-semantic-style`)
	})).Return(nil).Once()

	handler := &contentEntryHandlers{
		admin:        adm,
		cfg:          cfg,
		formTemplate: "resources/content/form",
		formRenderer: validator,
		templateExists: func(name string) bool {
			return name == "resources/content/form"
		},
	}
	contentType := &admin.CMSContentType{
		Name: "Page",
		Slug: "page",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"title": map[string]any{"type": "string"},
			},
		},
	}

	if err := handler.renderForm(
		ctx,
		"pages",
		nil,
		contentType,
		admin.AdminContext{Context: context.Background()},
		map[string]any{},
		nil,
		false,
		"",
	); err != nil {
		t.Fatalf("render form: %v", err)
	}
	ctx.AssertExpectations(t)
}

func TestRenderFormMediaHintsDoNotMutateStoredContentTypeSchema(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{
		FeatureGate: contentEntryStaticFeatureGate{string(admin.FeatureMedia): true},
	})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	contentType := &admin.CMSContentType{
		Name: "Page",
		Slug: "page",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"gallery": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "string",
					},
					"x-formgen": map[string]any{
						"component.config": map[string]any{
							"variant":   "media-picker",
							"multiple":  true,
							"valueMode": "url",
						},
					},
				},
			},
		},
	}
	ctx := router.NewMockContext()
	ctx.On("Context").Return(context.Background())
	ctx.On("Render", "resources/content/form", mock.Anything).Return(nil).Once()

	handler := &contentEntryHandlers{
		admin:        adm,
		cfg:          cfg,
		formTemplate: "resources/content/form",
		formRenderer: validator,
		templateExists: func(name string) bool {
			return name == "resources/content/form"
		},
	}

	if err := handler.renderForm(ctx, "pages", nil, contentType, admin.AdminContext{Context: context.Background()}, map[string]any{}, nil, false, ""); err != nil {
		t.Fatalf("render form: %v", err)
	}
	properties := requireTestValue[map[string]any](t, contentType.Schema["properties"], "content type properties")
	prop := requireTestValue[map[string]any](t, properties["gallery"], "gallery property")
	if _, ok := prop["x-admin"]; ok {
		t.Fatalf("did not expect render-time media hints to mutate stored schema: %+v", prop)
	}
	formgen := requireTestValue[map[string]any](t, prop["x-formgen"], "gallery x-formgen")
	config := requireTestValue[map[string]any](t, formgen["component.config"], "gallery component config")
	if _, ok := config["libraryPath"]; ok {
		t.Fatalf("did not expect endpoint hints in stored component.config: %+v", config)
	}
	ctx.AssertExpectations(t)
}

func TestContentEntryRoutesPersistAndReopenMediaPickerValues(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	repo := admin.NewMemoryRepository()
	if _, err = adm.RegisterPanel("pages", (&admin.PanelBuilder{}).
		WithRepository(repo).
		FormSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"hero": map[string]any{
					"type": "string",
					"x-formgen": map[string]any{
						"widget": "media-picker",
					},
				},
				"gallery": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "string",
					},
					"x-formgen": map[string]any{
						"widget": "media-picker",
						"componentOptions": map[string]any{
							"multiple": true,
						},
					},
				},
			},
		})); err != nil {
		t.Fatalf("register panel: %v", err)
	}

	h := &contentEntryHandlers{admin: adm, cfg: cfg}
	createCtx := router.NewMockContext()
	createCtx.ParamsM["name"] = "pages"
	createCtx.HeadersM["Content-Type"] = "application/x-www-form-urlencoded"
	createCtx.On("Context").Return(context.Background())
	createCtx.On("Body").Return([]byte(url.Values{
		"hero":      []string{"/admin/api/media/delivery/media-hero/asset"},
		"gallery[]": []string{"/admin/api/media/delivery/media-1/asset", "/admin/api/media/delivery/media-2/asset"},
	}.Encode()))
	createCtx.On("Redirect", mock.Anything).Return(nil).Once()
	if err = h.createForPanel(createCtx, ""); err != nil {
		t.Fatalf("create content: %v", err)
	}

	created, err := repo.Get(context.Background(), "1")
	if err != nil {
		t.Fatalf("get created record: %v", err)
	}
	if got := created["hero"]; got != "/admin/api/media/delivery/media-hero/asset" {
		t.Fatalf("expected hero media value, got %#v", got)
	}
	gallery, ok := created["gallery"].([]any)
	if !ok || len(gallery) != 2 || gallery[0] != "/admin/api/media/delivery/media-1/asset" || gallery[1] != "/admin/api/media/delivery/media-2/asset" {
		t.Fatalf("expected ordered gallery array, got %#v", created["gallery"])
	}

	updateCtx := router.NewMockContext()
	updateCtx.ParamsM["name"] = "pages"
	updateCtx.ParamsM["id"] = "1"
	updateCtx.HeadersM["Content-Type"] = "application/x-www-form-urlencoded"
	updateCtx.On("Context").Return(context.Background())
	updateCtx.On("Body").Return([]byte(url.Values{
		"hero":      []string{"media-id-1"},
		"gallery[]": []string{"media-id-2"},
	}.Encode()))
	updateCtx.On("Redirect", mock.Anything).Return(nil).Once()
	if err = h.updateForPanel(updateCtx, ""); err != nil {
		t.Fatalf("update content: %v", err)
	}

	updated, err := repo.Get(context.Background(), "1")
	if err != nil {
		t.Fatalf("get updated record: %v", err)
	}
	if got := updated["hero"]; got != "media-id-1" {
		t.Fatalf("expected updated hero media value, got %#v", got)
	}
	updatedGallery, ok := updated["gallery"].([]any)
	if !ok || len(updatedGallery) != 1 || updatedGallery[0] != "media-id-2" {
		t.Fatalf("expected updated one-item gallery array, got %#v", updated["gallery"])
	}
	reopened := contentEntryValues(updated)
	if reopenedGallery, ok := reopened["gallery"].([]any); !ok || len(reopenedGallery) != 1 || reopenedGallery[0] != "media-id-2" {
		t.Fatalf("expected reopened gallery values to hydrate as array, got %#v", reopened["gallery"])
	}
}

// Opening an entry and saving it untouched leaves its lists and objects as they are.
func TestContentEntryFormsKeepListsAndObjectsOfPanelFields(t *testing.T) {
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{
		FeatureGate: contentEntryStaticFeatureGate{string(admin.FeatureMedia): true},
	})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	if _, ok := any(adm).(localizedPanelSchemas); !ok {
		t.Skip("root module predates lists in the forms of panel fields")
	}
	repo := admin.NewMemoryRepository()
	if _, err = adm.RegisterPanel("albums", (&admin.PanelBuilder{}).WithRepository(repo).FormFields(
		admin.Field{Name: "title", Label: "Title", Type: "text"},
		admin.Field{Name: "pictures", Label: "Pictures", Type: "media-gallery"},
		admin.Field{Name: "sections", Label: "Sections", Type: "block-library-picker"},
		admin.Field{Name: "tags", Label: "Tags", Type: "array"},
		admin.Field{Name: "settings", Label: "Settings", Type: "json"},
		admin.Field{Name: "origin", Label: "Origin", Type: "object"},
		admin.Field{Name: "contract", Label: "Contract", Type: "jsonschema"},
		admin.Field{Name: "example", Label: "Example", Type: "jsonschema"},
	)); err != nil {
		t.Fatalf("register panel: %v", err)
	}
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	handler := &contentEntryHandlers{
		admin:          adm,
		cfg:            cfg,
		formTemplate:   "resources/content/form",
		formRenderer:   validator,
		templateExists: func(string) bool { return true },
	}
	open := func(page func(router.Context, string) error, id string) url.Values {
		t.Helper()
		values := url.Values{}
		ctx := router.NewMockContext()
		ctx.ParamsM["id"] = id
		ctx.On("Context").Return(context.Background())
		ctx.On("Render", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			view := requireTestValue[router.ViewContext](t, args.Get(1), "form view")
			values = submittedByForm(t, requireTestValue[string](t, view["form_html"], "form html"))
		}).Return(nil).Once()
		if pageErr := page(ctx, "albums"); pageErr != nil {
			t.Fatalf("open form: %v", pageErr)
		}
		return values
	}
	save := func(action func(router.Context, string) error, id string, values url.Values) {
		t.Helper()
		ctx := router.NewMockContext()
		ctx.ParamsM["id"] = id
		ctx.HeadersM["Content-Type"] = "application/x-www-form-urlencoded"
		ctx.On("Context").Return(context.Background())
		ctx.On("Body").Return([]byte(values.Encode()))
		ctx.On("Redirect", mock.Anything).Return(nil).Once()
		if saveErr := action(ctx, "albums"); saveErr != nil {
			t.Fatalf("save form: %v", saveErr)
		}
	}

	save(handler.createForPanel, "", open(handler.newForPanel, ""))
	entry := func() map[string]any {
		return map[string]any{
			"title":    "Summer",
			"pictures": []any{"/media/b.jpg", "/media/a.jpg"},
			"sections": []any{map[string]any{"_type": "hero", "title": "Q & A"}},
			"tags":     []any{"news", map[string]any{"name": "sport"}},
			"settings": map[string]any{"wide": true, "sizes": []any{1.5, "XL"}, "a.b": map[string]any{"html": "<b>"}},
			"origin":   map[string]any{"source": "import"},
			"contract": map[string]any{"type": "object", "required": []any{"title"}},
			"example":  `{"type": "object"}`,
		}
	}
	if _, err = repo.Create(context.Background(), entry()); err != nil {
		t.Fatalf("seed album: %v", err)
	}
	save(handler.updateForPanel, "2", open(handler.editForPanel, "2"))

	object, list := map[string]any{}, []any{}
	empty := map[string]any{"title": "", "pictures": list, "sections": list, "tags": list, "settings": object, "origin": object, "contract": "", "example": ""}
	for id, want := range map[string]map[string]any{"1": empty, "2": entry()} {
		saved, getErr := repo.Get(context.Background(), id)
		if getErr != nil {
			t.Fatalf("get album %s: %v", id, getErr)
		}
		for name, value := range want {
			if !reflect.DeepEqual(saved[name], value) {
				t.Errorf("album %s: expected %s %#v, got %#v", id, name, value, saved[name])
			}
		}
	}
}

func TestKeepStoredJSONFollowsTheSchema(t *testing.T) {
	text := map[string]any{"type": "string"}
	schema := map[string]any{"properties": map[string]any{
		"seo":  map[string]any{"type": "object", "properties": map[string]any{"data": text, "note": text}},
		"list": text,
		"free": map[string]any{"type": "object"},
	}}
	stored := map[string]any{
		"seo":  map[string]any{"data": map[string]any{"a": 1}, "note": "text"},
		"list": []string{"a"},
		"free": map[string]any{"example": map[string]any{"a": 1}},
	}
	record := map[string]any{
		"seo":  map[string]any{"data": `{"a": 2}`, "note": `{"a": 2}`},
		"list": "no JSON",
		"free": map[string]any{"example": `{"a": 2}`},
	}
	want := map[string]any{
		"seo":  map[string]any{"data": map[string]any{"a": float64(2)}, "note": `{"a": 2}`},
		"list": "no JSON",
		"free": map[string]any{"example": `{"a": 2}`},
	}
	if keepStoredJSON(record, stored, schema); !reflect.DeepEqual(record, want) {
		t.Errorf("expected record %#v, got %#v", want, record)
	}
}

// submittedByForm returns what a browser sends when nobody touches the form.
func submittedByForm(t *testing.T, form string) url.Values {
	t.Helper()
	root, err := html.Parse(strings.NewReader(form))
	if err != nil {
		t.Fatalf("parse form: %v", err)
	}
	values := url.Values{}
	for node := range root.Descendants() {
		attributes := attributesOf(node)
		name := attributes["name"]
		if _, disabled := attributes["disabled"]; disabled || name == "" || insideTemplate(node) {
			continue
		}
		switch node.Data {
		case "input":
			_, checked := attributes["checked"]
			switch value, hasValue := attributes["value"]; attributes["type"] {
			case "checkbox", "radio":
				if checked && !hasValue {
					value = "on"
				}
				if checked {
					values.Add(name, value)
				}
			case "hidden":
				values.Add(name, value)
			default:
				values.Add(name, strings.NewReplacer("\r", "", "\n", "").Replace(value))
			}
		case "textarea":
			text := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(textOf(node))
			values.Add(name, strings.ReplaceAll(text, "\n", "\r\n"))
		case "select":
			for _, choice := range chosenOptions(node) {
				values.Add(name, choice)
			}
		}
	}
	return values
}

// insideTemplate reports whether a control is only there for scripts to copy.
func insideTemplate(node *html.Node) bool {
	for ancestor := range node.Ancestors() {
		if ancestor.Data == "template" {
			return true
		}
	}
	return false
}

// chosenOptions returns what a browser sends for a menu. Without a choice, a menu
// for a single one shows its first option.
func chosenOptions(menu *html.Node) []string {
	var options, chosen []string
	for option := range menu.Descendants() {
		if option.Data == "option" {
			attributes := attributesOf(option)
			options = append(options, attributes["value"])
			if _, selected := attributes["selected"]; selected {
				chosen = append(chosen, attributes["value"])
			}
		}
	}
	if _, multiple := attributesOf(menu)["multiple"]; chosen == nil && !multiple && len(options) > 0 {
		return options[:1]
	}
	return chosen
}

func attributesOf(node *html.Node) map[string]string {
	attributes := map[string]string{}
	for _, attribute := range node.Attr {
		attributes[attribute.Key] = attribute.Val
	}
	return attributes
}

func textOf(node *html.Node) string {
	var text strings.Builder
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			text.WriteString(child.Data)
		}
	}
	return text.String()
}
