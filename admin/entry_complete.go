package admin

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/goliatone/go-admin/internal/primitives"
	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// What a form adds to the name of a field to say more about it.
const (
	// The form showed the stored rows of a list, so without any it is empty now.
	entryRowsShown = "__shown"
	// The form did not show a stored value, so an empty control keeps it.
	entryValueHidden = "__hidden"
	// Somebody asked to remove the stored value of a field that does not show it.
	entryValueRemoved = "__clear"
)

// entryCompleter puts back what a page did not show of an entry, so that saving
// it changes only what somebody has changed.
type entryCompleter struct {
	entryFields
	// changed is called for a row that needs its stored one, which somebody else
	// has changed or removed in the meantime.
	changed func(place formgenPlace)
	// isNew is set for an entry or a row that is not stored yet.
	isNew bool
}

// object completes an object. The entry itself is one with an empty place. Keys of
// the entry that were not sent stay out, because saving an entry keeps them.
func (c entryCompleter) object(object formgenmodel.Field, sent, stored map[string]any, place formgenPlace) map[string]any {
	if c.view != entryForm {
		return c.jsonObject(object, sent, stored, place)
	}
	out := maps.Clone(sent)
	if out == nil {
		out = map[string]any{}
	}
	for _, field := range c.nested(object) {
		c.field(out, field, stored, place)
	}
	if len(place.path) > 0 && !forbidsOtherKeys(object) {
		for _, key := range otherKeys(object, stored) {
			if _, ok := out[key]; !ok {
				out[key] = stored[key]
			}
		}
	}
	return out
}

// field completes one field of an object that a form has sent.
func (c entryCompleter) field(out map[string]any, field formgenmodel.Field, stored map[string]any, place formgenPlace) {
	old, had := stored[field.Name]
	drawn, hidden := takeFormFlag(out, field.Name+entryRowsShown), takeFormFlag(out, field.Name+entryValueHidden)
	inside := len(place.path) > 0
	if hidden || c.hidesValue(field, old) { // It may have been secret only when the form was opened.
		remove := takeFormFlag(out, field.Name+entryValueRemoved)
		if !isEmptyValue(old) {
			c.hidden(out, field, old, inside || hidden, remove)
			if inside && out[field.Name] == nil {
				delete(out, field.Name) // See removeValue.
			}
			return
		}
	}
	if field.Type == formgenmodel.FieldTypeBoolean && lockedField(field) {
		delete(out, field.Name) // The browser never sends a locked box.
	}
	switch value, sent := out[field.Name]; {
	case sent:
		value = c.value(field, value, old, place.at(field.Name, primitives.FirstNonEmptyRaw(field.Label, field.Name)))
		c.shown(out, field, value, old, had)
	case drawn && c.canLoseRows(field):
		out[field.Name] = []any{}
	case inside && had:
		c.unsent(out, field, old)
	}
}

// canLoseRows reports whether a form lets people remove every row of a field.
func (c entryCompleter) canLoseRows(field formgenmodel.Field) bool {
	return c.kind(field) == entryRows && !lockedField(field) && !lockedField(*field.Items)
}

// shown stores what a form has sent for a field whose value it has shown. A field
// without a value stays without one if nobody has filled it in.
func (c entryCompleter) shown(out map[string]any, field formgenmodel.Field, value, old any, had bool) {
	switch {
	case old != nil || c.isNew || field.Required || !c.isUntouched(field, value):
		out[field.Name] = value
	case had:
		out[field.Name] = nil
	default:
		delete(out, field.Name)
	}
}

// unsent completes an object that lacks a stored field. The browser sends nothing
// for a box without a tick, for a list without a choice, and for a locked control.
func (c entryCompleter) unsent(out map[string]any, field formgenmodel.Field, old any) {
	switch {
	case c.isDeselected(field, old):
	case field.Type == formgenmodel.FieldTypeBoolean && !lockedField(field) && isTicked(old):
		out[field.Name] = false
	default:
		out[field.Name] = old
	}
}

// isUntouched reports whether nobody has filled in the control of a field that has
// no value. Saving it would only add empty texts and objects to the entry.
func (c entryCompleter) isUntouched(field formgenmodel.Field, value any) bool {
	switch {
	case field.Default != nil:
		return false // The form has shown this, so an empty control is a change.
	case c.kind(field) == entryRows, c.kind(field) == entryBlocks:
		return len(formgenRows(value)) == 0
	case c.kind(field) == entrySingleValue:
		return value == false || isBlankValue(value)
	}
	object, _ := formgenObject(value)
	return len(otherKeys(field, object)) == 0 && !slices.ContainsFunc(field.Nested, func(nested formgenmodel.Field) bool {
		part, ok := object[nested.Name]
		return ok && !c.isUntouched(nested, part)
	})
}

// isDeselected reports whether somebody has removed every choice of a list. The
// browser then sends nothing at all.
func (c entryCompleter) isDeselected(field formgenmodel.Field, old any) bool {
	return field.Type == formgenmodel.FieldTypeArray && c.kind(field) == entrySingleValue &&
		!formgenSendsJSON(field, formgenControl(field)) && !lockedField(field) && !isEmptyValue(old)
}

// hidden completes a field whose stored value the form did not show. A new value
// wins, then the wish to remove the stored one. Everything else keeps it.
func (c entryCompleter) hidden(out map[string]any, field formgenmodel.Field, old any, drawn, remove bool) {
	value, sent := out[field.Name]
	locked := lockedField(field)
	switch {
	case sent && !locked && isNewValue(field, value):
		if text, ok := value.(string); ok {
			out[field.Name] = storedText(field, text, old)
		}
	case remove && !locked && !field.Required:
		out[field.Name] = removedValue(field)
		if field.Type == formgenmodel.FieldTypeArray {
			out[field.Name+entryValueRemoved] = true // An update policy wants to know this. See finish.
		}
	case sent || drawn:
		out[field.Name] = old
		for _, marker := range []string{"__present", "__rendered", "__complete"} {
			delete(out, field.Name+marker)
		}
	}
}

// isNewValue reports whether somebody has filled in a field that opened empty.
func isNewValue(field formgenmodel.Field, value any) bool {
	switch {
	case field.Type == formgenmodel.FieldTypeBoolean:
		return isTicked(value)
	case field.Type == formgenmodel.FieldTypeObject && formgenSendsJSON(field, formgenControl(field)):
		return value != nil && value != "" // {} is typed on purpose.
	case field.Items != nil && field.Items.Type == formgenmodel.FieldTypeObject && formgenRows(value) != nil:
		return slices.ContainsFunc(formgenRows(value), func(entry any) bool {
			return !isBlankValue(entry) && entry != "{}" // An empty list opens with {} in its first row.
		})
	default:
		return !isBlankValue(value)
	}
}

// removeValue takes the value of a field away. A stored entry keeps what was not
// sent, so there null has to remove it. Objects and rows take the place of the
// stored ones, and null would not follow their schema.
func removeValue(out map[string]any, field formgenmodel.Field, replaces bool) {
	if out[field.Name] = removedValue(field); out[field.Name] == nil && replaces {
		delete(out, field.Name)
	}
}

// removedValue returns what an emptied field stores. Only a text can be empty and
// still follow the schema. A number, a date or a menu has no value then.
func removedValue(field formgenmodel.Field) any {
	switch {
	case field.Type == formgenmodel.FieldTypeObject:
		return map[string]any{}
	case field.Type == formgenmodel.FieldTypeArray:
		return []any{}
	case field.Type == formgenmodel.FieldTypeBoolean:
		return false
	case field.Type == formgenmodel.FieldTypeString && allowsEmptyText(field):
		return ""
	default:
		return nil
	}
}

func allowsEmptyText(field formgenmodel.Field) bool {
	if len(field.Enum) > 0 || len(field.Options) > 0 {
		return slices.Contains(field.Enum, any("")) ||
			slices.ContainsFunc(field.Options, func(option formgenmodel.Option) bool { return option.Value == "" })
	}
	if fits, known := jsonschema.Formats[field.Format]; known && !fits("") || field.Relationship != nil {
		return false
	}
	return !slices.ContainsFunc(field.Validations, func(rule formgenmodel.ValidationRule) bool {
		switch rule.Kind {
		case formgenmodel.ValidationRuleMinLength:
			return rule.Params["value"] != "0"
		case formgenmodel.ValidationRulePattern:
			fits, err := regexp.MatchString(rule.Params["pattern"], "")
			return err != nil || !fits
		default:
			return false
		}
	})
}

// isEmptied reports whether a page has sent the empty text of a control.
func (c entryCompleter) isEmptied(field formgenmodel.Field, value any) bool {
	text, ok := value.(string)
	if field.Type != formgenmodel.FieldTypeString {
		text = strings.TrimSpace(text)
	}
	return ok && text == "" && c.view != entryAPI
}

// value completes a value that a page has sent.
func (c entryCompleter) value(field formgenmodel.Field, value, old any, place formgenPlace) any {
	switch c.kind(field) {
	case entryObject:
		if object, ok := value.(map[string]any); ok {
			stored, _ := formgenObject(old)
			return c.object(field, object, stored, place)
		}
	case entryRows:
		if rows, ok := value.([]any); ok && c.kind(*field.Items) != entryObject {
			return c.texts(*field.Items, rows, formgenRows(old))
		}
		return c.rows(field, value, old, place)
	case entryBlocks:
		if c.view == entryForm {
			c.view = entryBlockEditor
		}
		return c.rows(field, value, old, place)
	default:
		if c.view != entryForm {
			return value
		}
		if text, ok := value.(string); ok {
			return storedText(field, text, old)
		}
		if chosen, ok := value.([]any); ok && drawsMenu(field) {
			return storedOrder(chosen, formgenRows(old))
		}
		return withExactNumbers(value, old)
	}
	return value
}

func (c entryCompleter) rows(list formgenmodel.Field, value, old any, place formgenPlace) any {
	rows, ok := value.([]any)
	if !ok {
		return value
	}
	stored, out := c.storedRows(list, old), slices.Clone(rows)
	counterparts := c.counterparts(list, rows, stored)
	lost := slices.ContainsFunc(stored.secretRows(), func(i int) bool { return !slices.Contains(counterparts, i) })
	for i := range rows {
		row, ok := rows[i].(map[string]any)
		item, known := c.item(list, rows[i])
		if !ok || !known {
			continue
		}
		label := fmt.Sprint(i + 1)
		if c.kind(list) == entryBlocks {
			label += ". " + item.Label
		}
		at, rowPlace := counterparts[i], place.at(i, label)
		_, incomplete := rowMark(row)
		if at < 0 && (incomplete || lost && (c.view == entryAPI && c.leavesOutSecret(item, row) || c.view == entryBlockEditor && c.emptiesSecret(item, row))) {
			c.changed(rowPlace)
		}
		c.isNew = at < 0
		completed := c.object(item, row, stored.object(at), rowPlace)
		if at < 0 {
			delete(completed, entryHiddenKey)
		}
		out[i] = completed
	}
	if c.view == entryBlockEditor {
		renumberBlocks(out, stored.rows)
	}
	return out
}

// counterparts returns which stored row each row is, or -1. Forms mark the rows
// that they show, so a row without a mark is a new one. The clients of the API may
// drop marks, so there a row that looks the same is the same.
func (c entryCompleter) counterparts(list formgenmodel.Field, rows []any, stored storedRows) []int {
	if c.view == entryAPI {
		return stored.findAlike(c.storedRows(list, rows))
	}
	found := make([]int, len(rows))
	for i := range rows {
		row, _ := formgenObject(rows[i])
		mark, _ := rowMark(row)
		found[i] = stored.find(mark, row)
	}
	return found
}

// leavesOutSecret reports whether a request says nothing about a secret of an
// object, neither a value nor that there is none.
func (c entryCompleter) leavesOutSecret(object formgenmodel.Field, sent map[string]any) bool {
	return slices.ContainsFunc(c.nested(object), func(field formgenmodel.Field) bool {
		value, ok := sent[field.Name]
		if !ok {
			return formgenSensitive(field)
		}
		nested, isObject := formgenObject(value)
		return isObject && c.kind(field) == entryObject && c.leavesOutSecret(field, nested)
	})
}

// emptiesSecret reports whether the editor of blocks has sent an empty secret. Its
// script leaves them out, but an older copy of it in a cache does not. It also
// drops the mark of the block, and would remove the stored secrets like that.
func (c entryCompleter) emptiesSecret(object formgenmodel.Field, sent map[string]any) bool {
	return slices.ContainsFunc(c.nested(object), func(field formgenmodel.Field) bool {
		value, ok := sent[field.Name]
		nested, isObject := formgenObject(value)
		if isObject && c.kind(field) == entryObject {
			return c.emptiesSecret(field, nested)
		}
		return ok && value != false && c.hides(field) && isBlankValue(value)
	})
}

// renumberBlocks gives blocks the positions that they have now. go-cms keeps the
// position of a block in its "_cms" data and sorts by it, so the stored positions
// would undo any move.
func renumberBlocks(blocks, stored []any) {
	positions := func(blocks []any) []string {
		out := make([]string, len(blocks))
		for i, block := range blocks {
			out[i] = toString(primitives.MapFromAnyEmpty(primitives.MapFromAnyEmpty(block)["_cms"])["position"])
		}
		return out
	}
	now := positions(blocks)
	if slices.Equal(now, positions(stored)) {
		return
	}
	for i, position := range now {
		if position != "" {
			block := maps.Clone(primitives.MapFromAnyEmpty(blocks[i]))
			meta := maps.Clone(primitives.MapFromAnyEmpty(block["_cms"]))
			meta["position"] = i
			block["_cms"], blocks[i] = meta, block
		}
	}
}

// jsonObject completes an object of an API request or of a block. Unlike a form,
// JSON says what is missing on purpose, so only secrets are put back. The entry
// itself may lack any key, unless it says that it was read without some.
func (c entryCompleter) jsonObject(object formgenmodel.Field, sent, stored map[string]any, place formgenPlace) map[string]any {
	out := maps.Clone(sent)
	note, noted := sent[entryHiddenKey]
	left := formgenRows(primitives.MapFromAnyEmpty(note)["fields"])
	removed := formgenRows(primitives.MapFromAnyEmpty(note)["removed"])
	for _, field := range c.nested(object) {
		old, had := stored[field.Name]
		if c.view == entryBlockEditor {
			readNumbers(out, field)
			if c.hiddenInBlock(out, field, old, had, slices.Contains(removed, any(field.Name))) {
				continue
			}
		} else {
			c.takeFormFlags(out, field, old, len(place.path) > 0)
		}
		value, ok := out[field.Name]
		switch {
		case ok && !c.hides(field):
			out[field.Name] = c.value(field, value, old, place.at(field.Name, primitives.FirstNonEmptyRaw(field.Label, field.Name)))
		case ok || !had:
		case slices.Contains(left, any(field.Name)), c.isSecret(field) && (noted || len(place.path) > 0):
			out[field.Name] = old
		}
	}
	c.otherJSONKeys(out, object, stored)
	return out
}

// hiddenInBlock completes a field that the editor of blocks left out, because
// nobody has filled it in, and reports whether its stored value was hidden.
func (c entryCompleter) hiddenInBlock(out map[string]any, field formgenmodel.Field, old any, had, remove bool) bool {
	value, ok := out[field.Name]
	if field.Required && !ok && !had {
		if value = removedValue(field); value != nil {
			out[field.Name] = value // The block could not be saved without it.
		}
	}
	if !had || !c.hidesValue(field, old) || ok && isNewValue(field, value) {
		return false
	}
	out[field.Name] = old
	if remove && !lockedField(field) && !field.Required {
		removeValue(out, field, true)
	}
	return true
}

// readNumbers turns what somebody has typed into the number fields of a block into
// numbers. The editor of blocks sends it as text. An emptied field has no number.
func readNumbers(block map[string]any, field formgenmodel.Field) {
	sent, ok := block[field.Name]
	if !ok || sent == nil {
		return
	}
	if block[field.Name] = withNumbers(field, sent); block[field.Name] == nil {
		delete(block, field.Name)
	}
}

func withNumbers(field formgenmodel.Field, sent any) any {
	if entries, ok := sent.([]any); ok && field.Items != nil {
		out := make([]any, 0, len(entries))
		for _, entry := range entries {
			if number := withNumbers(*field.Items, entry); number != nil || entry == nil {
				out = append(out, number)
			}
		}
		return out
	}
	text, ok := sent.(string)
	isWhole := field.Type == formgenmodel.FieldTypeInteger
	if !ok || !isWhole && field.Type != formgenmodel.FieldTypeNumber {
		return sent
	}
	if text = strings.TrimSpace(text); text == "" {
		return nil
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil || !inputNumber.MatchString(text) || isWhole && math.Abs(number) >= 1<<53 {
		return sent // As a number, it would not be what somebody has typed.
	}
	return number
}

// otherJSONKeys puts back the keys that no field describes if they are secret, and
// drops them from a block whose definition forbids them.
func (c entryCompleter) otherJSONKeys(out map[string]any, object formgenmodel.Field, stored map[string]any) {
	switch {
	case object.Sensitive && !c.show:
		for _, key := range otherKeys(object, stored) {
			if _, ok := out[key]; !ok {
				out[key] = stored[key]
			}
		}
	case c.view == entryBlockEditor && forbidsOtherKeys(object):
		for _, key := range otherKeys(object, out) {
			if !slices.Contains([]string{"_type", "_schema", "_cms", entryHiddenKey}, key) {
				delete(out, key)
			}
		}
	}
}

// takeFormFlags reads what a form adds to a field whose stored value it did not
// show. Scripts may send a form as JSON, for example to save it now and then. Its
// empty control must not remove the value either.
func (c entryCompleter) takeFormFlags(out map[string]any, field formgenmodel.Field, old any, inside bool) {
	if !takeFormFlag(out, field.Name+entryValueHidden) {
		return
	}
	remove := takeFormFlag(out, field.Name+entryValueRemoved)
	value, sent := out[field.Name]
	switch {
	case sent && isNewValue(field, value):
	case remove && !field.Required && !lockedField(field):
		removeValue(out, field, inside)
	case old != nil:
		out[field.Name] = old
	default:
		delete(out, field.Name)
	}
}

// finish takes out what only a page needs: marks, notes on hidden values, the gaps
// that removed rows leave in a form, and the empty texts of emptied controls.
func (c entryCompleter) finish(object formgenmodel.Field, record map[string]any) map[string]any {
	out, replaces := maps.Clone(record), c.isNew
	c.isNew = true // Objects and rows always replace the stored ones.
	delete(out, entryHiddenKey)
	for _, field := range c.nested(object) {
		if out[field.Name+entryValueRemoved] == true { // Whatever a form sends is a text.
			delete(out, field.Name+entryValueRemoved)
		}
		if c.isEmptied(field, out[field.Name]) {
			removeValue(out, field, replaces)
		}
		switch c.kind(field) {
		case entryObject:
			if nested, ok := out[field.Name].(map[string]any); ok {
				out[field.Name] = c.finish(field, nested)
			}
		case entryRows, entryBlocks:
			if rows, ok := out[field.Name].([]any); ok {
				out[field.Name] = c.finishRows(field, rows)
			}
		}
	}
	return out
}

func (c entryCompleter) finishRows(list formgenmodel.Field, rows []any) []any {
	if c.view == entryForm && c.kind(list) == entryBlocks {
		c.view = entryBlockEditor
	}
	out := make([]any, 0, len(rows))
	for _, entry := range rows {
		if entry == nil && c.view == entryForm {
			continue
		}
		if list.Items != nil && c.isEmptied(*list.Items, entry) {
			if entry = removedValue(*list.Items); entry == nil {
				continue
			}
		}
		row, ok := entry.(map[string]any)
		if item, known := c.item(list, entry); ok && known {
			entry = c.finish(item, row)
		}
		out = append(out, entry)
	}
	return out
}

// texts completes the texts of a list. An entry can have moved, but each stored one
// counts only once.
func (c entryCompleter) texts(field formgenmodel.Field, rows, stored []any) []any {
	if c.view != entryForm {
		return rows
	}
	out, used := rowsWithExactNumbers(rows, stored), make([]bool, len(stored))
	keeps := func(i, at int) bool {
		text, ok := rows[i].(string)
		if !ok || at >= len(stored) || used[at] || !reflect.DeepEqual(storedText(field, text, stored[at]), stored[at]) {
			return false
		}
		out[i], used[at] = stored[at], true
		return true
	}
	var others []int
	for i := range rows {
		if !keeps(i, i) {
			others = append(others, i)
		}
	}
	for _, i := range others {
		at := 0
		for at < len(stored) && !keeps(i, at) {
			at++
		}
		if text, ok := rows[i].(string); ok && at == len(stored) && i < at && !used[i] {
			out[i] = storedText(field, text, stored[i])
		}
	}
	return out
}

// withExactNumbers puts back large whole numbers in an object or a list that was
// edited as JSON. Decoded JSON can hold them only up to 2^53, so the last digits of
// a longer one, such as the ID of a post, would change.
func withExactNumbers(sent, stored any) any {
	switch typed := sent.(type) {
	case map[string]any:
		out := maps.Clone(typed)
		object, _ := formgenObject(stored)
		for key, value := range typed {
			out[key] = withExactNumbers(value, object[key])
		}
		return out
	case []any:
		return rowsWithExactNumbers(typed, formgenRows(stored))
	case float64:
		if _, isText := stored.(string); !isText && math.Abs(typed) >= 1<<53 && sameChoice(typed, stored) {
			return stored
		}
	}
	return sent
}

func rowsWithExactNumbers(sent, stored []any) []any {
	out := slices.Clone(sent)
	for i := range min(len(sent), len(stored)) {
		out[i] = withExactNumbers(sent[i], stored[i])
	}
	return out
}

// storedText returns the stored text if the sent one only looks different because
// of its way through the browser. Forms send all line breaks as CRLF, and controls
// with one line have none. Otherwise a new text keeps the kind of line breaks.
func storedText(field formgenmodel.Field, sent string, old any) any {
	kind := inputKind(field)
	if _, ok := inputValue(field, old); !ok && sent == "" {
		return old
	}
	if inputTimeLayouts[kind] != "" {
		return storedInputTime(kind, sent, old)
	}
	if shown, ok := formgenJSONValue(old).(formgenJSON); ok {
		return storedJSON(sent, string(shown), old)
	}
	stored, ok := old.(string)
	if !ok || sent == stored {
		return sent
	}
	shown := plainLineBreaks(stored)
	if plainLineBreaks(sent) == shown {
		return stored
	}
	switch formgenControl(field) {
	case components.NameTextarea, components.NameWysiwyg, components.NameJSONEditor:
	default:
		shown = strings.ReplaceAll(shown, "\n", "")
		if kind == "email" || kind == "url" {
			shown = strings.TrimSpace(shown)
		}
		if sent == shown {
			return stored
		}
	}
	if strings.Contains(stored, "\n") && !strings.Contains(stored, "\r\n") {
		return strings.ReplaceAll(sent, "\r\n", "\n")
	}
	return sent
}

// storedJSON returns an object or a list again where a control for text has shown
// one.
func storedJSON(sent, shown string, old any) any {
	if sent == shown {
		return old
	}
	var changed any
	if json.Unmarshal([]byte(sent), &changed) != nil {
		return sent
	}
	switch changed.(type) {
	case map[string]any, []any:
		return changed
	default:
		return sent
	}
}

// takeFormFlag removes a flag from what a form has sent. Two controls may have
// the same name, and then one of them is enough.
func takeFormFlag(out map[string]any, name string) bool {
	value := out[name]
	delete(out, name)
	return isTicked(value) || slices.ContainsFunc(formgenRows(value), isTicked)
}

func isTicked(value any) bool {
	return parseHintBool(toString(value)) || value == "on"
}
