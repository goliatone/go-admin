package quickstart

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/goliatone/go-admin/admin"
	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	router "github.com/goliatone/go-router"
)

// contentEntryFormRenderer draws the form of an entry.
type contentEntryFormRenderer interface {
	RenderForm(ctx context.Context, schema map[string]any, opts admin.SchemaValidationOptions, renderOpts formgenrender.RenderOptions) (string, error)
}

// jsonFieldVisitor finds the values that a form edits as JSON text. Root module
// releases up to v0.150.0 cannot do that, so their forms save any text.
type jsonFieldVisitor interface {
	VisitJSONFields(
		ctx context.Context,
		schema map[string]any,
		opts admin.SchemaValidationOptions,
		record map[string]any,
		visit func(path []any, label string, value any),
	) error
}

// contentEntrySave is a submitted form that is about to be stored.
type contentEntrySave struct {
	panel       *admin.Panel
	panelName   string
	contentType *admin.CMSContentType
	adminCtx    admin.AdminContext
	schema      map[string]any
	record      map[string]any
	// Only an entry that exists has an ID and a stored record.
	id     string
	stored map[string]any
	// finish takes out what only the form needs, right before the record is stored.
	finish func(record map[string]any) map[string]any
}

// jsonFieldText is a JSON field with text that is neither an object nor a list.
type jsonFieldText struct {
	path  []any
	label string
	value any
	text  string
}

// refuseSave answers with the same form when a save would lose something: a JSON
// field holds text that cannot be stored as an object or a list, or a row needs
// what the form does not show, but somebody else has changed it. Nothing is saved
// then. The form keeps what was typed and says what is wrong.
//
// Browsers check JSON before they send a form, but only with scripts.
//
// Any other save goes on with its record, which now has all that the form does not
// show.
func (h *contentEntryHandlers) refuseSave(c router.Context, save *contentEntrySave) (bool, error) {
	broken, err := h.checkJSONFields(c, *save)
	if err != nil {
		return true, err
	}
	changed, err := h.completeSave(c, save)
	if err != nil || len(broken)+len(changed) == 0 {
		return err != nil, err
	}
	editorial, values, previewURL := save.panel.HasEditorialBinding(), map[string]any{"status": "draft"}, ""
	if save.stored != nil {
		if editorial && save.isOutdated() {
			routes := newContentEntryRoutes(h.cfg.BasePath, contentTypeSlug(save.contentType, save.panelName), save.adminCtx.Channel)
			return true, editorialFormError(c, appendQueryParam(routes.edit(save.id), "locale", save.adminCtx.Locale), admin.ErrEditorialConflict)
		}
		if save.record, err = h.applyFormUpdateIntent(c, save.contentType, save.schema, save.stored, save.record); err != nil {
			return true, err
		}
		values = contentEntryValues(save.stored)
		if !editorial {
			previewURL = h.previewActionURLForRecord(c, save.panelName, save.id, save.stored, save.contentType)
		}
	}
	maps.Copy(values, save.record)
	messages := jsonMessages{h.admin.Translator(), save.adminCtx.Locale}
	errorsByField, summary := describeBrokenJSON(messages, broken)
	for _, row := range changed {
		summary = append(summary, row+" – "+messages.changedRow())
	}
	form := h.withJSONMessages(save.adminCtx.Locale).withFormOptions(func(schema map[string]any, options *formgenrender.RenderOptions) {
		for _, field := range broken {
			field.openAsText(schema)
		}
		options.Errors, options.FormErrors = errorsByField, summary
	})
	setRefusedFormStatus(c)
	return true, form.renderForm(c, save.panelName, save.panel, save.contentType, save.adminCtx, values, save.stored, save.stored != nil, previewURL)
}

// isOutdated reports whether somebody else has saved the entry in the meantime. A
// new form would carry their revision, and the next save would undo their work.
func (s contentEntrySave) isOutdated() bool {
	return anyToString(s.record["revision"]) != anyToString(s.stored["revision"]) ||
		anyToString(s.record["expected"]) != anyToString(s.stored["expected"])
}

// checkJSONFields returns the JSON fields that this save would break. The record
// gets their text as it was typed.
//
// Text that is stored and was broken before goes back into the record as it is.
// Otherwise nobody could change another field of that entry.
func (h *contentEntryHandlers) checkJSONFields(c router.Context, save contentEntrySave) ([]jsonFieldText, error) {
	visitor, ok := h.formRenderer.(jsonFieldVisitor)
	if !ok || isJSONRequest(c) {
		return nil, nil
	}
	submitted, err := submittedTexts(c)
	if err != nil {
		return nil, err
	}
	schema := h.entrySchema(save.adminCtx, save.panel, save.contentType)
	opts := admin.SchemaValidationOptions{Slug: save.panelName, UISchema: contentTypeUISchema(save.contentType)}
	find := func(record map[string]any) []jsonFieldText {
		var found []jsonFieldText
		if visitor.VisitJSONFields(c.Context(), schema, opts, record, func(path []any, label string, value any) {
			if text, ok := textInJSONField(value); ok {
				found = append(found, jsonFieldText{path, label, value, text})
			}
		}) != nil {
			return nil // This form cannot be drawn, so nobody typed anything in it.
		}
		return found
	}
	typed := find(submitted)
	if len(typed) == 0 {
		return nil, nil
	}
	stored := find(contentEntryValues(save.stored))
	return slices.DeleteFunc(typed, func(field jsonFieldText) bool {
		old := slices.IndexFunc(stored, field.isSame)
		switch {
		case old >= 0:
			field.put(save.record, stored[old].value)
		case field.text == "null":
			field.put(save.record, nil) // A list would get the word as its entry.
		default:
			field.put(save.record, field.text)
			return false
		}
		return true
	}), nil
}

// submittedTexts returns the text of each field. The record does not have it any
// more: there, broken JSON for a list looks like a list with one entry.
func submittedTexts(c router.Context) (map[string]any, error) {
	values, err := parseFormRequestValues(c)
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(values, func(_ string, texts []string) bool {
		return len(slices.Compact(slices.Clone(texts))) > 1 // The entries of a list.
	})
	submitted := map[string]any{}
	return submitted, applyFormValues(submitted, values, nil)
}

// textInJSONField returns the text of a JSON field unless it is an object or a
// list. An emptied field has none. A number is a text here, although it is valid
// JSON, because a JSON field is for an object or a list.
func textInJSONField(value any) (string, bool) {
	text, ok := value.(string)
	if !ok {
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", false
		}
		text = string(encoded)
	}
	text = strings.TrimSpace(text)
	parsed, valid := parseJSONValue(text)
	return text, text != "" && (!valid || !isJSONObjectOrList(parsed))
}

// isSame reports whether both are the same text of the same field. Its row may
// have moved, and drawing the text may have changed its indentation.
func (f jsonFieldText) isSame(other jsonFieldText) bool {
	return slices.Equal(f.names(), other.names()) && slices.Equal(filledLines(f.text), filledLines(other.text))
}

// names returns the path without the positions of rows.
func (f jsonFieldText) names() []string {
	names := make([]string, 0, len(f.path))
	for _, step := range f.path {
		if name, ok := step.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

// openAsText makes a form show the text of the field. go-formgen v0.35.1 would
// open empty rows, and take the text of a list for its only entry. Later versions
// do not need this.
func (f jsonFieldText) openAsText(schema map[string]any) {
	for _, step := range f.path {
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			return
		}
		name, ok := step.(string)
		if !ok {
			return
		}
		if schema, ok = properties[name].(map[string]any); !ok {
			return
		}
	}
	extension, ok := schema["x-formgen"].(map[string]any)
	if !ok {
		extension = map[string]any{}
		schema["x-formgen"] = extension
	}
	extension["editor.activeView"] = "raw"
	schema["type"] = "object"
	delete(schema, "items")
}

func filledLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return slices.DeleteFunc(lines, func(line string) bool { return line == "" })
}

// put changes the value of the field in a record.
func (f jsonFieldText) put(record map[string]any, value any) {
	last := len(f.path) - 1
	var container any = record
	for i, step := range f.path {
		switch typed := container.(type) {
		case map[string]any:
			name := anyToString(step)
			if i == last {
				typed[name] = value
			}
			container = typed[name]
		case []any:
			row, ok := step.(int)
			if !ok || row >= len(typed) {
				return
			}
			if i == last {
				typed[row] = value
			}
			container = typed[row]
		}
	}
}

// describeBrokenJSON returns the messages at the fields and a summary. Only the
// summary can name fields in rows and blocks.
func describeBrokenJSON(messages jsonMessages, broken []jsonFieldText) (map[string][]string, []string) {
	byField, summary := map[string][]string{}, make([]string, 0, len(broken))
	wrongKind := messages.text("structureNotSaved", "Not saved: this needs an object in { } or a list in [ ].")
	for _, field := range broken {
		message := messages.refusal(field.text, wrongKind)
		summary = append(summary, field.label+" – "+message)
		if names := field.names(); len(names) == len(field.path) {
			byField[strings.Join(names, ".")] = []string{message}
		}
	}
	return byField, summary
}

// withJSONMessages returns handlers that draw forms with the translations of the
// JSON editor's messages.
func (h *contentEntryHandlers) withJSONMessages(locale string) *contentEntryHandlers {
	translator := h.admin.Translator()
	if translator == nil {
		return h
	}
	return h.withFormOptions(func(_ map[string]any, options *formgenrender.RenderOptions) {
		options.Locale, options.Translator = locale, jsonMessageTranslator{translator}
	})
}

// withFormOptions returns handlers that draw forms with a changed schema and other
// options. The schema is a copy that belongs to the form.
func (h *contentEntryHandlers) withFormOptions(change func(map[string]any, *formgenrender.RenderOptions)) *contentEntryHandlers {
	changed := *h
	if h.formRenderer != nil {
		changed.formRenderer = changedFormRenderer{h.formRenderer, change}
	}
	return &changed
}

type changedFormRenderer struct {
	contentEntryFormRenderer
	change func(map[string]any, *formgenrender.RenderOptions)
}

func (r changedFormRenderer) RenderForm(ctx context.Context, schema map[string]any, opts admin.SchemaValidationOptions, renderOpts formgenrender.RenderOptions) (string, error) {
	r.change(schema, &renderOpts)
	return r.contentEntryFormRenderer.RenderForm(ctx, schema, opts, renderOpts)
}
