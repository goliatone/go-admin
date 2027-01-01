package quickstart

import (
	"context"
	"maps"
	"slices"

	"github.com/goliatone/go-admin/admin"
	router "github.com/goliatone/go-router"
)

// storedEntryValues keeps what a page does not show of an entry: sensitive values,
// and whatever its form has no field for. Root module releases up to v0.150.0
// cannot do that, so their forms show the first and lose the second.
type storedEntryValues interface {
	PrepareEntryForm(ctx context.Context, panel *admin.Panel, schema, uiSchema, stored, submitted map[string]any, locale string) (context.Context, map[string]any, error)
	CompleteEntryForm(ctx context.Context, panel *admin.Panel, schema, uiSchema, stored, submitted map[string]any, changed func(label string)) (map[string]any, func(map[string]any) map[string]any, error)
	CompleteEntryJSON(ctx context.Context, panel *admin.Panel, schema, uiSchema, stored, submitted map[string]any) (map[string]any, error)
	HideEntryValues(ctx context.Context, panel *admin.Panel, schema, uiSchema, record map[string]any) (map[string]any, error)
	RedactEntryValues(ctx context.Context, panel *admin.Panel, schema, uiSchema, record map[string]any, locale string) (map[string]any, error)
}

func (h *contentEntryHandlers) storedValues() (storedEntryValues, bool) {
	if h == nil || h.admin == nil {
		return nil, false
	}
	stored, ok := any(h.admin).(storedEntryValues)
	return stored, ok
}

// completeSave puts back what the form of an entry does not show. It returns the
// labels of the rows that it cannot complete, because somebody else has changed or
// removed them since the form was opened.
func (h *contentEntryHandlers) completeSave(c router.Context, save *contentEntrySave) ([]string, error) {
	save.finish = func(record map[string]any) map[string]any { return record }
	stored, ok := h.storedValues()
	if !ok {
		return nil, nil
	}
	var changed []string
	var err error
	schema, uiSchema := h.entrySchema(save.adminCtx, save.panel, save.contentType), contentTypeUISchema(save.contentType)
	if isJSONRequest(c) {
		save.record, err = stored.CompleteEntryJSON(save.adminCtx.Context, save.panel, schema, uiSchema, contentEntryValues(save.stored), save.record)
		return nil, err
	}
	save.record, save.finish, err = stored.CompleteEntryForm(save.adminCtx.Context, save.panel, schema, uiSchema, contentEntryValues(save.stored), save.record, func(label string) {
		changed = append(changed, label)
	})
	return changed, err
}

// entrySchema returns the schema that the form of an entry is drawn from.
func (h *contentEntryHandlers) entrySchema(adminCtx admin.AdminContext, panel *admin.Panel, contentType *admin.CMSContentType) map[string]any {
	schema := contentTypeSchema(contentType, h.panelSchema(adminCtx, panel))
	if h.admin != nil && schema != nil {
		schema = deepCloneAnyMap(schema)
		h.admin.ApplyMediaSchemaHints(schema)
	}
	return schema
}

// entryFormValues returns what the form of an entry shows, without the sensitive
// values. The form needs the returned context, because it says which of them are
// stored. Without submitted values, it shows the stored ones.
func (h *contentEntryHandlers) entryFormValues(ctx context.Context, panel *admin.Panel, schema, uiSchema, stored, submitted map[string]any, locale string) (context.Context, map[string]any, error) {
	if values, ok := h.storedValues(); ok {
		return values.PrepareEntryForm(ctx, panel, schema, uiSchema, stored, submitted, locale)
	}
	if submitted == nil {
		submitted = stored
	}
	return ctx, submitted, nil
}

// withoutSensitiveValues returns the record for the templates of a form.
func (h *contentEntryHandlers) withoutSensitiveValues(ctx context.Context, panel *admin.Panel, schema, uiSchema, record map[string]any) (map[string]any, error) {
	values, ok := h.storedValues()
	if !ok || len(record) == 0 {
		return record, nil
	}
	return values.HideEntryValues(ctx, panel, schema, uiSchema, record)
}

// sensitiveFields returns the fields of an entry that would hide any text.
func (h *contentEntryHandlers) sensitiveFields(ctx context.Context, panel *admin.Panel, schema, uiSchema map[string]any) ([]string, error) {
	texts := map[string]any{}
	for name := range editorialProperties(schema) {
		texts[name] = name
	}
	shown, err := h.withoutSensitiveValues(ctx, panel, schema, uiSchema, texts)
	maps.DeleteFunc(texts, func(name string, _ any) bool { _, ok := shown[name]; return ok })
	return slices.Collect(maps.Keys(texts)), err
}

// redactedRecord returns the record for a page that only shows it.
func (h *contentEntryHandlers) redactedRecord(adminCtx admin.AdminContext, panel *admin.Panel, contentType *admin.CMSContentType, record map[string]any) (map[string]any, error) {
	values, ok := h.storedValues()
	if !ok || len(record) == 0 {
		return record, nil
	}
	return values.RedactEntryValues(adminCtx.Context, panel, h.entrySchema(adminCtx, panel, contentType), contentTypeUISchema(contentType), record, adminCtx.Locale)
}
