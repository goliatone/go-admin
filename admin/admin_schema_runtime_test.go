package admin

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/goliatone/go-admin/admin/internal/boot"
)

func TestAdminDecorateSchemaAppliesFeatureMetadataAndMediaHints(t *testing.T) {
	cfg := Config{BasePath: "/admin", DefaultLocale: "en"}
	adm := mustNewAdmin(t, cfg, Dependencies{
		FeatureGate: featureGateFromKeys(FeatureExport, FeatureBulk, FeatureMedia, FeatureCMS, FeatureCommands, FeatureJobs),
	})

	schema := &Schema{
		FormFields: []Field{
			{Name: "asset", Label: "Asset", Type: "media-picker"},
			{Name: "gallery", Label: "Gallery", Type: "media-gallery"},
		},
		FormSchema: map[string]any{
			"properties": map[string]any{
				"asset": map[string]any{
					"type": "string",
				},
				"gallery": map[string]any{
					"type": "array",
				},
			},
		},
	}

	adm.decorateSchema(schema, "items")

	if schema.Export != nil {
		t.Fatalf("expected export metadata to fail closed without registered routes, got %+v", schema.Export)
	}
	if schema.Bulk == nil || schema.Bulk.Endpoint == "" {
		t.Fatalf("expected bulk metadata, got %+v", schema.Bulk)
	}
	if schema.Media == nil || schema.Media.LibraryPath == "" {
		t.Fatalf("expected media metadata, got %+v", schema.Media)
	}
	if schema.Media.ItemPath == "" || schema.Media.ResolvePath == "" || schema.Media.UploadPath == "" || schema.Media.PresignPath == "" || schema.Media.ConfirmPath == "" || schema.Media.CapabilitiesPath == "" {
		t.Fatalf("expected expanded media endpoints, got %+v", schema.Media)
	}
	if schema.Media.DefaultValueMode != MediaValueModeURL {
		t.Fatalf("expected default media value mode %q, got %q", MediaValueModeURL, schema.Media.DefaultValueMode)
	}

	props := mustAs[map[string]any](schema.FormSchema["properties"])
	asset := mustAs[map[string]any](props["asset"])
	adminMeta := mustAs[map[string]any](asset["x-admin"])
	if got := adminMeta["media_library_path"]; got != schema.Media.LibraryPath {
		t.Fatalf("expected media hint path %q, got %v", schema.Media.LibraryPath, got)
	}
	if got := asset["x-formgen:widget"]; got != "media-picker" {
		t.Fatalf("expected media picker widget hint, got %v", got)
	}
	formgenMeta := mustAs[map[string]any](asset["x-formgen"])
	componentOptions := mustAs[map[string]any](formgenMeta["componentOptions"])
	if got := componentOptions["valueMode"]; got != string(MediaValueModeURL) {
		t.Fatalf("expected default media picker valueMode=url, got %v", got)
	}
	if got := componentOptions["itemEndpoint"]; got != schema.Media.ItemPath {
		t.Fatalf("expected media item endpoint %q, got %v", schema.Media.ItemPath, got)
	}
	adminMedia := mustAs[map[string]any](adminMeta["media"])
	if got := adminMedia["capabilitiesPath"]; got != schema.Media.CapabilitiesPath {
		t.Fatalf("expected nested media capabilities path %q, got %v", schema.Media.CapabilitiesPath, got)
	}

	gallery := mustAs[map[string]any](props["gallery"])
	if got := gallery["x-formgen:widget"]; got != "media-picker" {
		t.Fatalf("expected gallery media widget hint, got %v", got)
	}
	galleryFormgen := mustAs[map[string]any](gallery["x-formgen"])
	galleryComponentOptions := mustAs[map[string]any](galleryFormgen["componentOptions"])
	if got := galleryComponentOptions["multiple"]; got != true {
		t.Fatalf("expected gallery multiple=true, got %v", got)
	}
}

func TestAdminDecorateSchemaHonorsExplicitMediaValueModeWhenSupported(t *testing.T) {
	cfg := Config{BasePath: "/admin", DefaultLocale: "en"}
	adm := mustNewAdmin(t, cfg, Dependencies{
		FeatureGate: featureGateFromKeys(FeatureMedia),
	})

	schema := &Schema{
		FormFields: []Field{{Name: "asset", Label: "Asset", Type: "media"}},
		FormSchema: map[string]any{
			"properties": map[string]any{
				"asset": map[string]any{
					"type": "string",
					"x-formgen": map[string]any{
						"componentOptions": map[string]any{
							"valueMode": "id",
						},
					},
				},
			},
		},
	}

	adm.decorateSchema(schema, "items")

	props := mustAs[map[string]any](schema.FormSchema["properties"])
	asset := mustAs[map[string]any](props["asset"])
	formgenMeta := mustAs[map[string]any](asset["x-formgen"])
	componentOptions := mustAs[map[string]any](formgenMeta["componentOptions"])
	if got := componentOptions["valueMode"]; got != string(MediaValueModeID) {
		t.Fatalf("expected explicit media picker valueMode=id, got %v", got)
	}
}

func TestAdminDecorateSchemaForInjectsTabsAndTranslatesLabels(t *testing.T) {
	cfg := Config{BasePath: "/admin", DefaultLocale: "en"}
	adm := mustNewAdmin(t, cfg, Dependencies{})
	adm.WithAuthorizer(allowAll{})
	if err := adm.RegisterPanelTab("items", PanelTab{
		ID:       "activity",
		Label:    "Activity",
		LabelKey: "tabs.activity",
		Target:   PanelTabTarget{Type: "panel", Panel: "activity"},
	}); err != nil {
		t.Fatalf("register panel tab: %v", err)
	}

	schema := &Schema{
		ListFields: []Field{{
			Name:     "title",
			Label:    "Title",
			LabelKey: "fields.title",
			Options: []Option{{
				Value:    "draft",
				Label:    "Draft",
				LabelKey: "options.draft",
			}},
		}},
		Actions: []Action{{
			Name:     "edit",
			Label:    "Edit",
			LabelKey: "actions.edit",
		}},
	}

	err := adm.decorateSchemaFor(AdminContext{
		Context:    context.Background(),
		Locale:     "fr",
		Translator: captureTranslator{},
	}, schema, "items")
	if err != nil {
		t.Fatalf("decorate schema: %v", err)
	}

	if len(schema.Tabs) != 1 {
		t.Fatalf("expected one resolved tab, got %+v", schema.Tabs)
	}
	if got := schema.Tabs[0].Label; got != "tabs.activity:fr" {
		t.Fatalf("expected translated tab label, got %q", got)
	}
	if got := schema.ListFields[0].Label; got != "fields.title:fr" {
		t.Fatalf("expected translated field label, got %q", got)
	}
	if got := schema.ListFields[0].Options[0].Label; got != "options.draft:fr" {
		t.Fatalf("expected translated option label, got %q", got)
	}
	if got := schema.Actions[0].Label; got != "actions.edit:fr" {
		t.Fatalf("expected translated action label, got %q", got)
	}
}

// Requests share the panel. Labels that one of them translates must not turn up
// in the answer to another one.
func TestPanelBindingTranslatesLabelsForEachRequestAlone(t *testing.T) {
	french := map[string]string{"Title": "Titre", "Status": "Statut", "Draft": "Brouillon"}
	adm := mustNewAdmin(t, Config{BasePath: "/admin", DefaultLocale: "en"}, Dependencies{
		Translator: menuLocalizationTranslatorStub{values: map[string]string{
			"fr:fields.title":  french["Title"],
			"fr:fields.status": french["Status"],
			"fr:status.draft":  french["Draft"],
		}},
	})
	repo := NewMemoryRepository()
	record, err := repo.Create(context.Background(), map[string]any{"title": "About"})
	if err != nil {
		t.Fatalf("seed record: %v", err)
	}
	title := Field{Name: "title", Label: "Title", LabelKey: "fields.title"}
	status := Field{Name: "status", Label: "Status", LabelKey: "fields.status", Options: []Option{
		{Value: "draft", Label: "Draft", LabelKey: "status.draft"},
	}}
	panel, err := (&PanelBuilder{}).WithRepository(repo).
		ListFields(title, status).
		FormFields(title, status).
		DetailFields(title, status).
		Filters(Filter{Name: "status", Label: "Status", LabelKey: "fields.status", Options: status.Options}).
		Build()
	if err != nil {
		t.Fatalf("build panel: %v", err)
	}
	binding := &panelBinding{admin: adm, name: "items", panel: panel}

	assertLabels := func(locale string) {
		t.Helper()
		_, _, listSchema, listForm, _, listErr := binding.List(newPanelBindingMockContext(), locale, boot.ListOptions{Page: 1, PerPage: 10})
		detail, detailErr := binding.Detail(newPanelBindingMockContext(), locale, toString(record["id"]))
		if listErr != nil || detailErr != nil {
			t.Errorf("%s: list: %v, detail: %v", locale, listErr, detailErr)
			return
		}
		for name, answer := range map[string]any{
			"list schema":   listSchema,
			"list form":     listForm,
			"detail schema": detail["schema"],
			"detail form":   detail["form"],
		} {
			encoded, encodeErr := json.Marshal(answer)
			if encodeErr != nil {
				t.Errorf("%s: encode %s: %v", locale, name, encodeErr)
				continue
			}
			for want, unwanted := range french {
				if locale == "fr" {
					want, unwanted = unwanted, want
				}
				if !strings.Contains(string(encoded), `"`+want+`"`) || strings.Contains(string(encoded), `"`+unwanted+`"`) {
					t.Errorf("%s: expected %q and never %q in the %s, got %s", locale, want, unwanted, name, encoded)
				}
			}
		}
	}

	for _, locale := range []string{"en", "fr", "en"} {
		assertLabels(locale)
	}
	var requests sync.WaitGroup
	for _, locale := range []string{"en", "fr", "en", "fr"} {
		requests.Go(func() {
			for range 25 {
				assertLabels(locale)
			}
		})
	}
	requests.Wait()
}

func TestLocalizedPanelSchemaKeepsTitlesOfTheFormSchema(t *testing.T) {
	adm := mustNewAdmin(t, Config{BasePath: "/admin", DefaultLocale: "en"}, Dependencies{Translator: captureTranslator{}})
	panel, err := (&PanelBuilder{}).WithRepository(NewMemoryRepository()).
		FormSchema(map[string]any{"properties": map[string]any{
			"title":  map[string]any{"type": "string"},
			"status": map[string]any{"type": "string", "title": "Publication state"},
		}}).
		FormFields(
			Field{Name: "title", Label: "Title", LabelKey: "fields.title"},
			Field{Name: "status", Label: "Status", LabelKey: "fields.status"},
		).
		Build()
	if err != nil {
		t.Fatalf("build panel: %v", err)
	}

	titles := func(schema Schema) string {
		properties := mustAs[map[string]any](schema.FormSchema["properties"])
		return toString(mustAs[map[string]any](properties["title"])["title"]) + ", " +
			toString(mustAs[map[string]any](properties["status"])["title"])
	}
	ctx := AdminContext{Locale: "fr"}
	if got, want := titles(adm.LocalizedPanelSchema(ctx, panel)), "fields.title:fr, Publication state"; got != want {
		t.Errorf("expected titles %q, got %q", want, got)
	}
	if got, want := titles((*Admin)(nil).LocalizedPanelSchema(ctx, panel)), "Title, Publication state"; got != want {
		t.Errorf("expected titles %q without an admin, got %q", want, got)
	}
}
