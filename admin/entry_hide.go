package admin

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
)

// entryHider leaves out the stored secrets of an entry.
type entryHider struct {
	entryFields
	// controls collects what the controls of a form have to know, by their paths.
	// JSON has notes on that in its objects.
	controls map[string]storedControl
	// text takes the place of hidden values, and of the notes, where people only
	// read the entry.
	text string
	// silent leaves out the notes, because nobody sends the entry back.
	silent bool
	// isNew is set for an entry or a row that is not stored yet.
	isNew bool
}

// storedControl says what a control of a form does not show.
type storedControl struct {
	// Stored is set if there is a stored value.
	Stored bool `json:"stored,omitempty"`
	// Again is set if a new value got lost because the form was not saved.
	Again bool `json:"again,omitempty"`
	// Removed is set if somebody asked to remove the stored value.
	Removed bool `json:"removed,omitempty"`
	// Choice is set for a menu that does not offer the stored choice any more, or
	// where nobody has chosen anything.
	Choice bool `json:"choice,omitempty"`
	// Rows is set for a list that shows stored rows.
	Rows bool `json:"rows,omitempty"`
	// Mark is the mark of the stored row that a row shows.
	Mark string `json:"mark,omitempty"`
	// Template is set for the fields of a block. Its editor knows the rest.
	Template bool `json:"template,omitempty"`
}

// entryNote is what an object in JSON says about its hidden values.
type entryNote struct {
	Fields  []string `json:"fields,omitempty"`
	Again   []string `json:"again,omitempty"`
	Removed []string `json:"removed,omitempty"`
	Row     string   `json:"row,omitempty"`
}

// entry returns a copy of a stored entry without its secrets, wherever its record
// holds them.
func (h entryHider) entry(stored map[string]any) map[string]any {
	shown := h.object(h.root, stored, stored, true, "")
	for _, container := range entryContainers {
		if values, ok := stored[container].(map[string]any); ok && isContainer(h.root, container) {
			shown[container] = h.object(h.root, values, values, true, "")
		}
	}
	if snapshot, ok := stored[entrySnapshot]; ok && isContainer(h.root, entrySnapshot) {
		shown[entrySnapshot] = changeSnapshot(snapshot, func(_ string, values map[string]any) map[string]any {
			return h.object(h.root, values, values, true, "")
		})
	}
	return shown
}

// object returns a copy of an object without its secrets. The values are either
// the stored ones, or those of a form that could not be saved.
func (h entryHider) object(object formgenmodel.Field, values, stored map[string]any, same bool, path string) map[string]any {
	shown, note := h.visibleKeys(object, values), entryNote{}
	for _, field := range h.nested(object) {
		value, ok := values[field.Name]
		old, had := stored[field.Name]
		unsent := !ok && path == "" && had
		if unsent {
			value, ok = old, true
		}
		fieldPath := formgenFieldPath(path, field.Name)
		if h.hidesValue(field, old) || h.hidesValue(field, value) {
			delete(shown, field.Name)
			h.hide(field, value, old, same || unsent, fieldPath, shown, &note)
		} else if part := h.value(field, value, old, same || unsent, fieldPath); ok || part != nil {
			shown[field.Name] = part
		}
	}
	if values := note.values(); len(values) > 0 && h.writesNotes() {
		shown[entryHiddenKey] = values
	}
	return shown
}

// visibleKeys returns a copy of an object, which a secret one leaves empty.
func (h entryHider) visibleKeys(object formgenmodel.Field, values map[string]any) map[string]any {
	shown := maps.Clone(values)
	if shown == nil || object.Sensitive && !h.show {
		shown = map[string]any{}
		for _, key := range []string{"_type", "_schema"} { // The editor of blocks needs them.
			if kind, ok := values[key]; ok {
				shown[key] = kind
			}
		}
	}
	delete(shown, entryHiddenKey)
	return shown
}

func (h entryHider) writesNotes() bool {
	return h.view != entryForm && h.text == "" && !h.silent
}

func (h entryHider) hide(field formgenmodel.Field, value, old any, same bool, path string, shown map[string]any, note *entryNote) {
	state := storedControl{Stored: !isEmptyValue(old)}
	if !same {
		state.Removed = state.Stored && isEmptyValue(value)
		state.Again = !isEmptyValue(value) && !reflect.DeepEqual(value, old)
	}
	if h.view == entryForm {
		state.Choice = !state.Stored && !state.Again && h.opensWithoutChoice(field, value)
		if state != (storedControl{}) {
			h.controls[path] = state
		}
	}
	if h.text != "" && state.Stored {
		shown[field.Name] = h.text
	}
	if state.Stored {
		note.Fields = append(note.Fields, field.Name)
	}
	if state.Again {
		note.Again = append(note.Again, field.Name)
	}
	if state.Removed {
		note.Removed = append(note.Removed, field.Name)
	}
}

func (h entryHider) value(field formgenmodel.Field, value, old any, same bool, path string) any {
	switch h.kind(field) {
	case entryObject:
		stored, _ := formgenObject(old)
		if object, ok := formgenObject(value); ok {
			return h.object(field, object, stored, same, path)
		}
		if value == nil && h.view == entryForm {
			h.object(field, nil, stored, same, path) // Its menus have to know that nothing is chosen.
		}
		return value
	case entryRows:
		return h.rows(field, value, old, same, path)
	case entryBlocks:
		if h.view == entryForm {
			h.view = entryBlockEditor
		}
		return h.rows(field, value, old, same, path)
	default:
		return h.single(field, value, path)
	}
}

// single returns what a control with one value shows.
func (h entryHider) single(field formgenmodel.Field, value any, path string) any {
	if h.view != entryForm {
		return value
	}
	options := menuOptions(field)
	if len(options) == 0 {
		shown, _ := inputValue(field, value)
		return shown
	}
	chosen := formgenRows(value)
	if field.Type != formgenmodel.FieldTypeArray && !isEmptyValue(value) {
		chosen = []any{value}
	}
	isOld := slices.ContainsFunc(chosen, func(choice any) bool {
		_, offered := offeredChoice(options, choice)
		return !offered
	})
	if !h.isNew && isOld || h.opensWithoutChoice(field, value) {
		h.controls[path] = storedControl{Choice: true}
	}
	return value
}

// opensWithoutChoice reports whether a menu shows that nothing is chosen. It would
// show its first option, and saving the form would store that.
func (h entryHider) opensWithoutChoice(field formgenmodel.Field, value any) bool {
	return !h.isNew && isEmptyValue(value) && field.Default == nil && !field.Required &&
		field.Type != formgenmodel.FieldTypeArray && len(menuOptions(field)) > 0
}

func (h entryHider) rows(list formgenmodel.Field, value, old any, same bool, path string) any {
	rows := formgenRows(value)
	if rows == nil {
		return value
	}
	stored, shown := h.storedRows(list, old), make([]any, 0, len(rows))
	counterparts := stored.findAlike(h.storedRows(list, rows))
	for i, entry := range rows {
		if entry == nil && (!same || h.view == entryForm) {
			continue // Removed rows used to leave such gaps.
		}
		rowPath := fmt.Sprintf("%s[%d]", path, len(shown))
		row, isObject := formgenObject(entry)
		item, known := h.item(list, entry)
		if !isObject || !known {
			shown = append(shown, h.single(item, entry, rowPath))
			continue
		}
		at := counterparts[i]
		if same {
			at = i
		}
		h.isNew = at < 0
		visible := h.object(item, row, stored.object(at), same, rowPath)
		if at >= 0 {
			h.mark(visible, stored.marks[at], stored.lacks[at], rowPath)
		}
		shown = append(shown, visible)
	}
	if h.view == entryForm && len(shown) > 0 {
		h.controls[path] = storedControl{Rows: true}
	}
	return shown
}

// mark connects a shown row with its stored one. JSON shows all of a row but its
// secrets.
func (h entryHider) mark(row map[string]any, mark string, lack entryLack, path string) {
	if h.view == entryForm {
		if lack.secret || lack.other {
			mark += incompleteRow
		}
		h.controls[path] = storedControl{Mark: mark}
	}
	if lack.secret && h.writesNotes() {
		note, ok := row[entryHiddenKey].(map[string]any)
		if !ok {
			note = map[string]any{}
		}
		note["row"] = mark + incompleteRow
		row[entryHiddenKey] = note
	}
}

// values returns the note as plain JSON values, like the rest of an entry.
func (n entryNote) values() map[string]any {
	values := map[string]any{}
	for key, names := range map[string][]string{"fields": n.Fields, "again": n.Again, "removed": n.Removed} {
		if len(names) > 0 {
			list := make([]any, len(names))
			for i := range names {
				list[i] = names[i]
			}
			values[key] = list
		}
	}
	return values
}
