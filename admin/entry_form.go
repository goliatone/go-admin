package admin

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/goliatone/go-admin/internal/primitives"
	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
)

// Quickstart looks for the exported methods of this file by name and signature,
// because it also builds against releases without them. The schema of an entry is
// what its form is drawn from. Its content type and its panel can call more fields
// secret than that.

// PrepareEntryForm returns the values that the form of an entry shows, and a
// context that RenderForm needs to draw it. Sensitive values stay out unless
// Config.ShowSensitiveValues is set. Their fields say that a value is stored.
//
// Without submitted values, the form shows what is stored. After a save that was
// refused, they are what CompleteEntryForm returned, and the form also says which
// new secrets have to be entered again.
func (a *Admin) PrepareEntryForm(ctx context.Context, panel *Panel, schema, uiSchema, stored, submitted map[string]any, locale string) (context.Context, map[string]any, error) {
	fields, err := a.entryFields(ctx, panel, entryDefinition{schema, uiSchema}, stored, entryForm)
	if err != nil {
		return ctx, nil, err
	}
	hider := entryHider{entryFields: fields, controls: map[string]storedControl{}, isNew: len(stored) == 0}
	values, same := stored, submitted == nil
	if !same {
		values = submitted
	}
	shown := hider.object(fields.root, values, stored, same, "")
	controls := storedControls{fields: fields, texts: newStoredValueTexts(a.Translator(), locale), controls: hider.controls}
	return context.WithValue(ctx, storedControlsContextKey{}, controls), shown, nil
}

// CompleteEntryForm puts back what the form of an entry did not show: sensitive
// values, and the keys of objects and rows that the schema does not describe. Text
// that nobody has changed stays as it is stored. For a new entry, stored is nil.
//
// Call changed is for every row that needs what is stored of it, but somebody else
// has changed or removed it since the form was opened. Do not store the record in
// that case, because the rest of the row would be lost.
//
// Use finish right before the record is stored. It takes out what is only of use
// to show the form again.
func (a *Admin) CompleteEntryForm(ctx context.Context, panel *Panel, schema, uiSchema, stored, submitted map[string]any, changed func(label string)) (record map[string]any, finish func(map[string]any) map[string]any, err error) {
	fields, err := a.entryFields(ctx, panel, entryDefinition{schema, uiSchema}, stored, entryForm)
	if err != nil {
		return nil, nil, err
	}
	completer := entryCompleter{entryFields: fields, isNew: len(stored) == 0, changed: func(place formgenPlace) {
		changed(strings.Join(place.labels, " › "))
	}}
	return completer.object(fields.root, submitted, stored, formgenPlace{}), func(record map[string]any) map[string]any {
		return completer.finish(fields.root, record)
	}, nil
}

// CompleteEntryJSON puts back the sensitive values that the JSON of an entry did
// not show. A missing key keeps what is stored, and null or an empty text removes
// it. For a new entry, stored is nil.
func (a *Admin) CompleteEntryJSON(ctx context.Context, panel *Panel, schema, uiSchema, stored, submitted map[string]any) (map[string]any, error) {
	entry := stored
	if len(entry) == 0 {
		entry = submitted
	}
	fields, err := a.entryFields(ctx, panel, entryDefinition{schema, uiSchema}, entry, entryAPI)
	if err != nil || !fields.hasSecrets {
		return submitted, err
	}
	return completeEntryJSON(fields, stored, submitted)
}

// HideEntryValues returns a copy of an entry without its sensitive values, for an
// answer that a client may change and send back. The "_hidden" key of each object
// says which fields have a stored value. CompleteEntryJSON puts the values back.
func (a *Admin) HideEntryValues(ctx context.Context, panel *Panel, schema, uiSchema, record map[string]any) (map[string]any, error) {
	return a.withoutSecrets(ctx, panel, entryDefinition{schema, uiSchema}, record, "")
}

// RedactEntryValues returns a copy of an entry for a page that only shows it. A
// text that says so takes the place of each sensitive value.
func (a *Admin) RedactEntryValues(ctx context.Context, panel *Panel, schema, uiSchema, record map[string]any, locale string) (map[string]any, error) {
	return a.withoutSecrets(ctx, panel, entryDefinition{schema, uiSchema}, record, newStoredValueTexts(a.Translator(), locale).Hidden)
}

func (a *Admin) withoutSecrets(ctx context.Context, panel *Panel, definition entryDefinition, record map[string]any, text string) (map[string]any, error) {
	fields, err := a.entryFields(ctx, panel, definition, record, entryAPI)
	if err != nil || !fields.hasSecrets {
		return record, err
	}
	return entryHider{entryFields: fields, text: text}.entry(record), nil
}

// entryFields returns what is known about the values of an entry.
func (a *Admin) entryFields(ctx context.Context, panel *Panel, definition entryDefinition, entry map[string]any, view entryView) (entryFields, error) {
	fields, _, err := a.entryDefinitions(ctx, panel).fields(definition, entry, view)
	return fields, err
}

func completeEntryJSON(fields entryFields, stored, submitted map[string]any) (map[string]any, error) {
	var changed []string
	completer := entryCompleter{entryFields: fields, changed: func(place formgenPlace) {
		changed = append(changed, strings.Join(place.labels, " › "))
	}}
	record := completer.entry(submitted, stored)
	if len(changed) > 0 && len(stored) > 0 {
		return nil, conflictDomainError("rows with hidden values do not match the stored ones: load the entry again and send back the "+entryHiddenKey+
			" key of each row, or send a value or null for each hidden field", map[string]any{"rows": changed})
	}
	return record, nil
}

// entry completes the JSON of an entry.
func (c entryCompleter) entry(sent, stored map[string]any) map[string]any {
	known := maps.Clone(stored)
	if known == nil {
		known = map[string]any{}
	}
	for key, value := range primitives.MapFromAnyEmpty(stored["data"]) {
		if _, ok := known[key]; !ok {
			known[key] = value
		}
	}
	out := c.finish(c.root, c.object(c.root, sent, known, formgenPlace{}))
	for _, container := range entryContainers {
		values, ok := sent[container].(map[string]any)
		if !ok || !isContainer(c.root, container) {
			continue
		}
		out[container] = c.finish(c.root, c.object(c.root, values, known, formgenPlace{}))
		for key := range values {
			if _, ok := sent[key]; !ok {
				delete(out, key) // The stored value would win over the new one.
			}
		}
	}
	if snapshot, ok := sent[entrySnapshot]; ok && isContainer(c.root, entrySnapshot) {
		stored := map[string]map[string]any{}
		changeSnapshot(known[entrySnapshot], func(locale string, values map[string]any) map[string]any {
			stored[locale] = values
			return values
		})
		out[entrySnapshot] = changeSnapshot(snapshot, func(locale string, values map[string]any) map[string]any {
			// Saving a snapshot replaces all of it, so every secret has to be there.
			place := formgenPlace{}.at(entrySnapshot, entrySnapshot).at(locale, locale)
			return c.finish(c.root, c.object(c.root, values, stored[locale], place))
		})
	}
	return out
}

// entryContainers are the keys of a record that hold the values of its entry once
// more: "data" in records of the CMS, and also "content" in those of the website.
// Forms of the website send them as "editor_fields".
var entryContainers = []string{"data", "content", "editor_fields"}

// entrySnapshot is the key of a website record with the values of all languages.
const entrySnapshot = "snapshot"

// isContainer reports whether a key of a record is no field of its entry.
func isContainer(root formgenmodel.Field, name string) bool {
	return !slices.ContainsFunc(root.Nested, func(field formgenmodel.Field) bool { return field.Name == name })
}

// changeSnapshot returns a snapshot as plain JSON, with the values that change
// returns for each language. Values without a language have an empty one.
func changeSnapshot(value any, change func(locale string, values map[string]any) map[string]any) any {
	text, ok := value.(string)
	if !ok {
		encoded, err := json.Marshal(value)
		if err != nil {
			return value
		}
		text = string(encoded)
	}
	snapshot, decoder := map[string]any{}, json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if decoder.Decode(&snapshot) != nil {
		return value
	}
	if shared, ok := snapshot["fields"].(map[string]any); ok {
		snapshot["fields"] = change("", shared)
	}
	for _, entry := range formgenRows(snapshot["translations"]) {
		translation := primitives.MapFromAnyEmpty(entry)
		if values, ok := translation["content"].(map[string]any); ok {
			translation["content"] = change(toString(translation["locale"]), values)
		}
	}
	return snapshot
}
