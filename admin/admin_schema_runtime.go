package admin

import (
	"context"

	"github.com/goliatone/go-admin/internal/primitives"
	urlkit "github.com/goliatone/go-urlkit"
)

func (a *Admin) decorateSchema(schema *Schema, panelName string) {
	a.decorateSchemaWithContext(context.Background(), schema, panelName, "")
}

func (a *Admin) decorateSchemaWithContext(ctx context.Context, schema *Schema, panelName, variant string) {
	if schema == nil {
		return
	}
	schema.Export = a.ResolvePanelExportConfig(ctx, panelName, variant)
	if featureEnabled(a.featureGate, FeatureBulk) && a.bulkSvc != nil {
		bulkURL := resolveURLWith(a.urlManager, adminAPIGroupName(a.config), "bulk", nil, nil)
		schema.Bulk = &BulkConfig{
			Endpoint:         bulkURL,
			SupportsRollback: supportsBulkRollback(a.bulkSvc),
		}
	}
	if featureEnabled(a.featureGate, FeatureMedia) && a.mediaLibrary != nil {
		schema.Media = a.resolveMediaSchemaConfig()
		applyMediaHints(schema, schema.Media)
	}
}

func (a *Admin) resolveMediaSchemaConfig() *MediaConfig {
	if a == nil {
		return nil
	}
	apiGroup := adminAPIGroupName(a.config)
	return &MediaConfig{
		LibraryPath:         resolveURLWith(a.urlManager, apiGroup, mediaAssetsListRouteKey, nil, nil),
		ItemPath:            mediaItemSchemaPath(a.urlManager, apiGroup),
		ResolvePath:         resolveURLWith(a.urlManager, apiGroup, "media.resolve", nil, nil),
		UploadPath:          resolveURLWith(a.urlManager, apiGroup, "media.upload", nil, nil),
		PresignPath:         resolveURLWith(a.urlManager, apiGroup, "media.presign", nil, nil),
		ConfirmPath:         resolveURLWith(a.urlManager, apiGroup, "media.confirm", nil, nil),
		CapabilitiesPath:    resolveURLWith(a.urlManager, apiGroup, "media.capabilities", nil, nil),
		AssetURLTemplate:    mediaDeliverySchemaPath(a.urlManager, apiGroup, mediaDeliveryAssetRouteKey),
		StreamURLTemplate:   mediaDeliverySchemaPath(a.urlManager, apiGroup, mediaDeliveryStreamRouteKey),
		PosterURLTemplate:   mediaDeliverySchemaPath(a.urlManager, apiGroup, mediaDeliveryPosterRouteKey),
		DownloadURLTemplate: mediaDeliverySchemaPath(a.urlManager, apiGroup, mediaDeliveryDownloadRouteKey),
		DefaultValueMode:    MediaValueModeURL,
	}
}

func mediaItemSchemaPath(urls urlkit.Resolver, apiGroup string) string {
	if path := routePathRaw(urls, apiGroup, mediaAssetsItemRouteKey); path != "" {
		return path
	}
	return resolveURLWith(urls, apiGroup, mediaAssetsItemRouteKey, map[string]any{"id": ":id"}, nil)
}

func mediaDeliverySchemaPath(urls urlkit.Resolver, apiGroup, routeKey string) string {
	if path := routePathRaw(urls, apiGroup, routeKey); path != "" {
		return path
	}
	return resolveURLWith(urls, apiGroup, routeKey, map[string]any{"id": ":id"}, nil)
}

func (a *Admin) decorateSchemaFor(ctx AdminContext, schema *Schema, panelName string) error {
	if schema == nil {
		return nil
	}
	a.decorateSchemaWithContext(ctx.Context, schema, panelName, ctx.Channel)
	tabs, err := a.resolvePanelTabs(ctx, panelName)
	if err != nil {
		return err
	}
	if len(tabs) > 0 {
		schema.Tabs = tabs
	} else {
		schema.Tabs = nil
	}

	a.translateSchema(ctx, schema)

	return nil
}

// LocalizedPanelSchema describes a panel with its labels in the language of the
// request. Pages rendered on the server get the same labels from it as clients
// of the data API. Quickstart looks for it by name and signature, because it also
// builds against releases without it.
func (a *Admin) LocalizedPanelSchema(ctx AdminContext, panel *Panel) Schema {
	if panel == nil {
		return Schema{}
	}
	if ctx.Translator == nil {
		ctx.Translator = a.Translator()
	}
	schema := panel.Schema()
	a.translateSchema(ctx, &schema)
	return schema
}

func (a *Admin) translateSchema(ctx AdminContext, schema *Schema) {
	t := ctx.Translator
	locale := ctx.Locale
	if t == nil || locale == "" {
		return
	}

	translate := func(label, key string) string {
		if key == "" {
			return label
		}
		res, err := t.Translate(locale, key)
		if err != nil || res == "" || res == key {
			return label
		}
		return res
	}

	translateOptions := func(options []Option) {
		for i := range options {
			options[i].Label = translate(options[i].Label, options[i].LabelKey)
		}
	}
	translateField := func(f *Field) {
		f.Label = translate(f.Label, f.LabelKey)
		translateOptions(f.Options)
	}

	for i := range schema.ListFields {
		translateField(&schema.ListFields[i])
	}
	for i := range schema.FormFields {
		field := &schema.FormFields[i]
		label := field.Label
		translateField(field)
		replaceFormSchemaTitle(schema.FormSchema, field.Name, label, field.Label)
	}
	for i := range schema.DetailFields {
		translateField(&schema.DetailFields[i])
	}
	for i := range schema.Filters {
		schema.Filters[i].Label = translate(schema.Filters[i].Label, schema.Filters[i].LabelKey)
		translateOptions(schema.Filters[i].Options)
	}
	for i := range schema.Actions {
		schema.Actions[i].Label = translate(schema.Actions[i].Label, schema.Actions[i].LabelKey)
	}
	for i := range schema.BulkActions {
		schema.BulkActions[i].Label = translate(schema.BulkActions[i].Label, schema.BulkActions[i].LabelKey)
	}
	for i := range schema.Tabs {
		schema.Tabs[i].Label = translate(schema.Tabs[i].Label, schema.Tabs[i].LabelKey)
	}
}

// replaceFormSchemaTitle keeps a title in step with the label it was taken from.
// Titles that a form schema brings along stay as they are.
func replaceFormSchemaTitle(formSchema map[string]any, name, label, translated string) {
	properties := primitives.MapFromAnyEmpty(formSchema["properties"])
	property := primitives.MapFromAnyEmpty(properties[name])
	if title, ok := property["title"].(string); ok && title == label {
		property["title"] = translated
	}
}
