package quickstart

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin"
	router "github.com/goliatone/go-router"
	"github.com/stretchr/testify/mock"
)

// editorialBindingStub makes a panel editorial. The form for a new entry reads
// nothing from it.
type editorialBindingStub struct{ admin.EditorialBinding }

// Pages and data API share the panels. Every page shows its labels in the
// language of its own request, whatever language was asked for before.
func TestContentEntryPagesShowLabelsInTheRequestedLanguage(t *testing.T) {
	resetCommandRegistryForTest(t)
	t.Cleanup(func() { resetCommandRegistryForTest(t) })
	french := map[string]string{"Title": "Titre", "Stage": "Étape", "Draft": "Brouillon", "Delete": "Supprimer", "Summary": "Résumé"}
	cfg := admin.Config{
		BasePath:      "/admin",
		DefaultLocale: "en",
		AuthConfig:    &admin.AuthConfig{AllowUnauthenticatedRoutes: true},
	}
	adm, err := admin.New(cfg, admin.Dependencies{
		Authorizer: allowAllQuickstartAuthorizer{},
		Translator: templateTranslatorStub{values: map[string]string{
			"fr:fields.title":   french["Title"],
			"fr:fields.status":  french["Stage"],
			"fr:status.draft":   french["Draft"],
			"fr:actions.delete": french["Delete"],
			"fr:fields.summary": french["Summary"],
		}},
	})
	if err != nil {
		t.Fatalf("new admin: %v", err)
	}
	if _, ok := any(adm).(localizedPanelSchemas); !ok {
		t.Skip("root module predates localized panel schemas")
	}
	repo := admin.NewMemoryRepository()
	record, err := repo.Create(context.Background(), map[string]any{"title": "About", "status": "draft"})
	if err != nil {
		t.Fatalf("seed page: %v", err)
	}
	title := admin.Field{Name: "title", Label: "Title", LabelKey: "fields.title", Type: "text"}
	status := admin.Field{Name: "status", Label: "Stage", LabelKey: "fields.status", Type: "select", Options: []admin.Option{
		{Value: "draft", Label: "Draft", LabelKey: "status.draft"},
	}}
	if _, err = adm.RegisterPanel("pages", (&admin.PanelBuilder{}).
		WithRepository(repo).
		ListFields(title, status).
		FormFields(status).
		DetailFields(title, status).
		Filters(admin.Filter{Name: "status", Label: "Stage", LabelKey: "fields.status", Type: "select"}).
		BulkActions(admin.Action{Name: "delete", Label: "Delete", LabelKey: "actions.delete"})); err != nil {
		t.Fatalf("register panel: %v", err)
	}
	notes := mustRegisterInMemoryPanel(t, adm, "notes", func(builder *admin.PanelBuilder) {
		builder.FormFields(admin.Field{Name: "summary", Label: "Summary", LabelKey: "fields.summary", Type: "textarea"})
	})
	if err = notes.BindEditorial(editorialBindingStub{}); err != nil {
		t.Fatalf("bind editorial panel: %v", err)
	}
	server := router.NewFiberAdapter()
	if err = adm.Initialize(server.Router()); err != nil {
		t.Fatalf("initialize admin: %v", err)
	}
	validator, err := admin.NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	handler := &contentEntryHandlers{
		admin:          adm,
		cfg:            cfg,
		listTemplate:   "resources/content/list",
		detailTemplate: "resources/content/detail",
		formTemplate:   "resources/content/form",
		formRenderer:   validator,
		templateExists: func(string) bool { return false },
	}
	pages := []struct {
		name   string
		show   func(router.Context, string) error
		panel  string
		parts  []string
		labels []string
	}{
		{"list", handler.listForPanel, "pages", []string{"columns", "filters", "bulk_actions_primary"}, []string{"Title", "Stage", "Draft", "Delete"}},
		{"detail", handler.detailForPanel, "pages", []string{"fields"}, []string{"Title", "Stage"}},
		{"form", handler.newForPanel, "pages", []string{"form_html"}, []string{"Stage"}},
		{"editorial form", handler.newForPanel, "notes", []string{"editor_textareas"}, []string{"Summary"}},
	}

	for _, locale := range []string{"fr", "en", "fr"} {
		for _, page := range pages {
			var text strings.Builder
			ctx := router.NewMockContext()
			ctx.ParamsM["id"] = anyToString(record["id"])
			ctx.QueriesM["locale"] = locale
			ctx.On("Context").Return(context.Background())
			ctx.On("Render", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				view, ok := args.Get(1).(router.ViewContext)
				if !ok {
					t.Fatalf("%s: expected a view context, got %T", page.name, args.Get(1))
				}
				for _, part := range page.parts {
					encoded, encodeErr := json.Marshal(view[part])
					if encodeErr != nil {
						t.Fatalf("%s: encode %s: %v", page.name, part, encodeErr)
					}
					text.Write(encoded)
				}
			}).Return(nil)
			if err = page.show(ctx, page.panel); err != nil {
				t.Fatalf("%s page in %s: %v", page.name, locale, err)
			}
			for _, label := range page.labels {
				want, unwanted := label, french[label]
				if locale == "fr" {
					want, unwanted = unwanted, want
				}
				if !strings.Contains(text.String(), want) || strings.Contains(text.String(), unwanted) {
					t.Errorf("%s page in %s: expected %q and never %q, got %s", page.name, locale, want, unwanted, text.String())
				}
			}
		}

		// The next pages are in another language than this answer.
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/api/panels/pages?locale="+locale, nil)
		response, requestErr := server.WrappedRouter().Test(request)
		if requestErr != nil {
			t.Fatalf("panel data in %s: %v", locale, requestErr)
		}
		closeResponseBody(t, response)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("panel data in %s: expected status 200, got %d", locale, response.StatusCode)
		}
	}
}
