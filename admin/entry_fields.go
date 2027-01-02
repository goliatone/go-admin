package admin

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/goliatone/go-admin/internal/primitives"
	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
)

// entryHiddenKey is a reserved key in the JSON of entries. It says what an object
// stores without showing it, and which stored row a row is.
const entryHiddenKey = "_hidden"

// entryBlocksHint marks the field with the blocks of an entry if it does not say
// itself that it lists blocks.
const entryBlocksHint = "entryBlocks"

// entryFields knows what the fields of an entry say about its values: which are
// secret, which keys belong to no field, and which stored row a row is.
type entryFields struct {
	// root is an object with the fields of the entry.
	root formgenmodel.Field
	// library returns what the CMS knows about a block. For one that it does not know,
	// it says whether any other has secrets.
	library func(kind string) (block formgenmodel.Field, known, hasSecrets bool)
	// hasSecrets is set for the API if any value may be a secret. It does not have to
	// look at the values of an entry otherwise.
	hasSecrets bool
	// show is set if stored secrets may leave the server.
	show bool
	view entryView
}

// entryView says where the values of an entry are shown.
type entryView int

const (
	entryForm entryView = iota
	// The editor of blocks gets them all as JSON, and sends them back like that.
	entryBlockEditor
	// The JSON of the API does not depend on controls, so it has every part of an
	// object whose fields are known.
	entryAPI
)

type entryValueKind int

const (
	entrySingleValue entryValueKind = iota
	entryObject
	entryRows
	entryBlocks
)

// kind says whether a field has a single value or more fields inside.
func (e entryFields) kind(field formgenmodel.Field) entryValueKind {
	control := formgenControl(field)
	switch {
	case field.Items != nil && (listsBlocks(field) || e.view == entryAPI && field.Metadata[entryBlocksHint] != ""):
		return entryBlocks
	case len(field.Nested) > 0 && (e.view == entryAPI || control == components.NameObject):
		return entryObject
	case field.Items != nil && (control == components.NameArray || e.view == entryAPI && len(field.Items.Nested) > 0):
		return entryRows
	default:
		return entrySingleValue
	}
}

// hides reports whether nothing of what a field stores leaves the server. Inside
// objects, rows and blocks, each field decides for itself.
func (e entryFields) hides(field formgenmodel.Field) bool {
	switch e.kind(field) {
	case entryObject:
		return false
	case entryBlocks:
		return field.Sensitive && !e.show
	case entryRows:
		entry := *field.Items
		single := e.kind(entry) != entryObject
		secret := field.Sensitive || entry.Sensitive || single && formgenSensitive(entry)
		return secret && !e.shows(single && entry.Type == formgenmodel.FieldTypeObject)
	default:
		return formgenSensitive(field) && !e.shows(field.Type == formgenmodel.FieldTypeObject && formgenSendsJSON(field, formgenControl(field)))
	}
}

// shows reports whether a secret may leave the server. The controls of a form have
// never shown secret objects, whatever the setting.
func (e entryFields) shows(isObject bool) bool {
	return e.show && (e.view != entryForm || !isObject)
}

// hidesValue also hides a value as a whole that is not what its field describes:
// a list of secrets that is stored as text, where nobody can tell them from the
// rest, or a text that the input of a form cannot show.
func (e entryFields) hidesValue(field formgenmodel.Field, value any) bool {
	if e.hides(field) {
		return true
	}
	kind := e.kind(field)
	if e.view == entryForm && field.Metadata[entryBlocksHint] != "" && e.hasSecretBlock(value) {
		return true // This form does not know that they are blocks.
	}
	if kind == entrySingleValue && e.view == entryForm {
		_, shows := inputValue(field, value)
		return !shows
	}
	if e.show || isEmptyValue(value) || !formgenSensitive(field) && (kind != entryBlocks || !e.libraryHasSecrets()) {
		return false
	}
	return e.isMisshapen(field, value)
}

// isMisshapen reports whether a value is not the object or the list of rows that its
// field describes. In a secret list, every row has to be an object.
func (e entryFields) isMisshapen(field formgenmodel.Field, value any) bool {
	isNoObject := func(value any) bool {
		_, ok := formgenObject(value)
		return value != nil && !ok
	}
	switch e.kind(field) {
	case entryObject:
		return isNoObject(value)
	case entryRows, entryBlocks:
		rows := formgenRows(value)
		return rows == nil || formgenSensitive(field) && slices.ContainsFunc(rows, isNoObject)
	default:
		return false
	}
}

// libraryHasSecrets reports whether any block of the library has secrets.
func (e entryFields) libraryHasSecrets() bool {
	if e.library == nil {
		return false
	}
	_, _, hasSecrets := e.library("")
	return hasSecrets
}

// hasSecretBlock reports whether a list has a block that the library calls secret,
// or one that it does not know while others have secrets.
func (e entryFields) hasSecretBlock(list any) bool {
	if e.show || !e.libraryHasSecrets() {
		return false
	}
	blocks, _ := extractEmbeddedBlocks(list)
	return slices.ContainsFunc(blocks, func(values map[string]any) bool {
		block, known, _ := e.library(blockKind(values))
		return !known || formgenSensitive(block)
	})
}

// blockKind returns the name that a block gives for its type.
func blockKind(values map[string]any) string {
	return primitives.FirstNonEmptyRaw(toString(values["_type"]), toString(values["type"]), toString(values["blockType"]), toString(values["block_type"]))
}

// isSecret reports whether a field is secret as a whole, with its own fields.
func (e entryFields) isSecret(field formgenmodel.Field) bool {
	return e.hides(field) || field.Sensitive && !e.show
}

// nested returns the fields of an object. Whatever a secret object contains is
// secret too.
func (e entryFields) nested(object formgenmodel.Field) []formgenmodel.Field {
	if !object.Sensitive || e.show {
		return object.Nested
	}
	nested := slices.Clone(object.Nested)
	for i := range nested {
		nested[i].Sensitive = true
	}
	return nested
}

// item returns the field that describes one entry of a list, if it is an object
// with fields of its own.
func (e entryFields) item(list formgenmodel.Field, entry any) (formgenmodel.Field, bool) {
	if e.kind(list) != entryBlocks {
		return *list.Items, e.kind(*list.Items) == entryObject
	}
	block, described := formgenBlock(list, entry)
	values, isBlock := formgenObject(entry)
	kind, known := blockKind(values), described
	if !described && list.Metadata[entryBlocksHint] != "" && len(list.Items.Nested) > 0 {
		// All rows look the same to this list, so it does not know what is special in a block.
		block, described, known = *list.Items, true, kind == "" || !e.libraryHasSecrets()
	}
	if isBlock && e.library != nil {
		if defined, ok, _ := e.library(kind); ok && described {
			addSecrets(&block, defined)
			known = true
		} else if ok {
			block, known = defined, true
		}
	}
	if known {
		return block, true
	}
	// Nobody knows this block. Where others have secrets, all of it may be one.
	return formgenmodel.Field{Label: kind, Type: formgenmodel.FieldTypeObject, Sensitive: true},
		isBlock && (formgenSensitive(list) || e.libraryHasSecrets())
}

// forbidsOtherKeys reports whether an object may have no other keys than its
// fields. An entry with another key could not be saved any more.
func forbidsOtherKeys(object formgenmodel.Field) bool {
	return object.Metadata[closedObjectHint] == "true"
}

// otherKeys returns the keys of an object that none of its fields describes.
func otherKeys(object formgenmodel.Field, value map[string]any) []string {
	keys := []string{}
	for key := range value {
		if !slices.ContainsFunc(object.Nested, func(field formgenmodel.Field) bool { return field.Name == key }) {
			keys = append(keys, key)
		}
	}
	return keys
}

// entryLack says what a page does not show of a value: secrets, and anything that
// a form cannot send back.
type entryLack struct{ secret, other bool }

func (l entryLack) and(more entryLack) entryLack {
	return entryLack{secret: l.secret || more.secret, other: l.other || more.other}
}

// visible returns what a page shows of a value, and what it lacks.
func (e entryFields) visible(field formgenmodel.Field, value any) (any, entryLack) {
	if e.hidesValue(field, value) {
		return nil, entryLack{secret: !isEmptyValue(value)}
	}
	switch e.kind(field) {
	case entryObject:
		if object, ok := formgenObject(value); ok {
			return e.visibleObject(field, object)
		}
	case entryRows, entryBlocks:
		lack, rows := entryLack{}, slices.Clone(formgenRows(value))
		for i := range rows {
			shown, more := e.visibleRow(field, rows[i])
			rows[i], lack = shown, lack.and(more)
		}
		return rows, lack
	}
	return value, entryLack{other: lockedField(field) && !isEmptyValue(value)}
}

func (e entryFields) visibleObject(object formgenmodel.Field, value map[string]any) (any, entryLack) {
	shown, lack := map[string]any{"_type": value["_type"]}, entryLack{}
	for _, field := range e.nested(object) {
		if stored, ok := value[field.Name]; ok {
			part, more := e.visible(field, stored)
			if lack = lack.and(more); part != nil {
				shown[field.Name] = part
			}
		}
	}
	if !forbidsOtherKeys(object) && slices.ContainsFunc(otherKeys(object, value), func(key string) bool { return key != "_type" && key != entryHiddenKey }) {
		lack.other, lack.secret = true, lack.secret || object.Sensitive && !e.show
	}
	return shown, lack
}

func (e entryFields) visibleRow(list formgenmodel.Field, row any) (any, entryLack) {
	item, known := e.item(list, row)
	if object, ok := formgenObject(row); ok && known {
		return e.visibleObject(item, object)
	}
	return row, entryLack{}
}

// storedRows finds the stored row that a page has shown.
type storedRows struct {
	rows  []any
	marks []string
	lacks []entryLack
	byID  map[string]int
}

// storedRows marks the rows of a stored list. A mark says what a page shows of a
// row, so it stays the same wherever the row is by then, and a row that somebody
// has changed gets another. Rows that look the same are counted.
func (e entryFields) storedRows(list formgenmodel.Field, value any) storedRows {
	rows := formgenRows(value)
	stored := storedRows{rows: rows, marks: make([]string, len(rows)), lacks: make([]entryLack, len(rows)), byID: map[string]int{}}
	count, seen := map[string]int{}, map[string]int{}
	for i, row := range rows {
		var shown any
		shown, stored.lacks[i] = e.visibleRow(list, row)
		text, err := json.Marshal(shown)
		if err != nil {
			text = []byte(err.Error())
		}
		digest := sha256.Sum256(text)
		stored.marks[i] = base64.RawURLEncoding.EncodeToString(digest[:16])
		count[stored.marks[i]]++
		if id := rowID(row); id != "" {
			if _, twice := stored.byID[id]; twice {
				stored.byID[id] = -1
			} else {
				stored.byID[id] = i
			}
		}
	}
	for i, mark := range stored.marks {
		seen[mark]++
		stored.marks[i] = fmt.Sprintf("%s-%d-%d", mark, seen[mark], count[mark])
	}
	return stored
}

// find returns the position of the stored row that has a mark, or else the ID of
// a submitted row. Without one it returns -1.
func (s storedRows) find(mark string, row map[string]any) int {
	i := slices.Index(s.marks, mark)
	if id := rowID(row); i < 0 && id != "" {
		if known, ok := s.byID[id]; ok {
			i = known
		}
	}
	if i < 0 || toString(s.object(i)["_type"]) != toString(row["_type"]) {
		return -1
	}
	return i
}

// findAlike also finds the stored row of a row without a mark if both look the
// same.
func (s storedRows) findAlike(alike storedRows) []int {
	found := make([]int, len(alike.rows))
	for i := range alike.rows {
		row := alike.object(i)
		mark, _ := rowMark(row)
		if mark == "" {
			mark = alike.marks[i]
		}
		found[i] = s.find(mark, row)
	}
	return found
}

// object returns a row, or nil for the position -1.
func (s storedRows) object(i int) map[string]any {
	if i < 0 {
		return nil
	}
	object, _ := formgenObject(s.rows[i])
	return object
}

// secretRows returns the positions of the rows with secrets that a page hides.
func (s storedRows) secretRows() []int {
	var rows []int
	for i := range s.rows {
		if s.lacks[i].secret {
			rows = append(rows, i)
		}
	}
	return rows
}

func rowID(row any) string {
	object, _ := formgenObject(row)
	return strings.TrimSpace(toString(object["id"]))
}

// The end of a mark says that the page does not show all of its row.
const incompleteRow = "!"

// rowMark returns the mark that a submitted row has, and whether the row is
// incomplete without the stored one.
func rowMark(row map[string]any) (string, bool) {
	mark, ok := row[entryHiddenKey].(string)
	if !ok {
		mark = toString(primitives.MapFromAnyEmpty(row[entryHiddenKey])["row"])
	}
	return strings.CutSuffix(strings.TrimSpace(mark), incompleteRow)
}

// isEmptyValue reports whether there is nothing to hide or to keep.
func isEmptyValue(value any) bool {
	stored := reflect.Indirect(reflect.ValueOf(value))
	switch stored.Kind() {
	case reflect.Invalid:
		return true
	case reflect.String, reflect.Map, reflect.Slice, reflect.Array:
		return stored.Len() == 0
	default:
		return false
	}
}

// isBlankValue reports whether nobody has filled in any part of a control.
func isBlankValue(value any) bool {
	sent := reflect.Indirect(reflect.ValueOf(value))
	switch sent.Kind() {
	case reflect.Map:
		for _, key := range sent.MapKeys() {
			if !isBlankValue(sent.MapIndex(key).Interface()) {
				return false
			}
		}
		return true
	case reflect.Slice, reflect.Array:
		for i := range sent.Len() {
			if !isBlankValue(sent.Index(i).Interface()) {
				return false
			}
		}
		return true
	default:
		return isEmptyValue(value)
	}
}
