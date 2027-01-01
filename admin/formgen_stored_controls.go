package admin

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
)

// storedControlsMetadata is where each field of a form keeps what its controls
// have to know. go-formgen does not print it.
const storedControlsMetadata = "admin.stored-values"

// storedControlsContextKey hands this over to the fields of a form.
type storedControlsContextKey struct{}

// storedControls is what the controls of a form have to know about stored values.
type storedControls struct {
	fields   entryFields
	texts    storedValueTexts
	controls map[string]storedControl
}

// storedValueTexts is what people read where a stored value is not shown.
type storedValueTexts struct {
	Stored      string `json:"stored"`
	Locked      string `json:"locked"`
	Again       string `json:"again"`
	StoredAgain string `json:"stored_again"`
	Remove      string `json:"remove"`
	// Hidden takes the place of a value where people only read an entry.
	Hidden string `json:"-"`
}

// newStoredValueTexts returns the texts in the language of a page.
func newStoredValueTexts(translator Translator, locale string) storedValueTexts {
	text := func(key, fallback string) string {
		if translator == nil {
			return fallback
		}
		key = "formgen.storedValue." + key
		translated, err := translator.Translate(locale, key)
		if err != nil || translated == key || strings.TrimSpace(translated) == "" {
			return fallback
		}
		return translated
	}
	return storedValueTexts{
		Stored:      text("stored", "A value is stored but not shown. It stays unless you enter a new one."),
		Locked:      text("locked", "A value is stored but not shown."),
		Again:       text("again", "This value was not saved. Enter it again."),
		StoredAgain: text("storedAgain", "The new value was not saved. Enter it again, or leave this empty to keep the stored one."),
		Remove:      text("remove", "Remove the stored value"),
		Hidden:      text("hidden", "Stored, not shown"),
	}
}

// attach gives every field what its controls have to know.
func (s storedControls) attach(fields []formgenmodel.Field) {
	s.attachText(fields, s.text(s.controls))
}

func (s storedControls) attachText(fields []formgenmodel.Field, text string) {
	for i := range fields {
		field := &fields[i]
		setFieldMetadata(field, text)
		if field.Items != nil && listsBlocks(*field) {
			s.attachBlocks(field.Nested)
			s.attachBlocks(field.Items.Nested)
			s.attachBlocks(field.Items.OneOf)
			continue
		}
		s.attachText(field.Nested, text)
		if field.Items != nil {
			setFieldMetadata(field.Items, text)
			s.attachText(field.Items.Nested, text)
		}
	}
}

// attachBlocks prepares the secret fields of blocks that a form describes itself.
// The library can call more of them secret.
func (s storedControls) attachBlocks(blocks []formgenmodel.Field) {
	for i, block := range blocks {
		if s.fields.library != nil {
			if defined, known, _ := s.fields.library(blockTypeFromField(block)); known {
				addSecrets(&block, defined)
			}
		}
		if len(blocks[i].Nested) == 0 { // A block without fields is drawn like one.
			s.attachTemplate(blocks[i:i+1], []formgenmodel.Field{block})
			continue
		}
		s.attachTemplate(blocks[i].Nested, s.fields.nested(block))
	}
}

// attachTemplate prepares the secret fields of a block. They are drawn once for
// all blocks of their kind, whether those store a value or not. The known fields
// say which are secret. They begin with the drawn ones.
func (s storedControls) attachTemplate(fields, known []formgenmodel.Field) {
	s.fields.view = entryBlockEditor
	text := s.text(map[string]storedControl{"": {Template: true}})
	for i := range fields {
		field := &fields[i]
		field.Sensitive = known[i].Sensitive
		switch {
		case s.fields.hides(known[i]):
			setFieldMetadata(field, text)
		case s.fields.kind(known[i]) == entryObject:
			field.Nested = slices.Clone(field.Nested)
			s.attachTemplate(field.Nested, s.fields.nested(known[i]))
		case s.fields.kind(known[i]) == entryRows:
			entry := *field.Items
			entry.Nested = slices.Clone(entry.Nested)
			s.attachTemplate(entry.Nested, s.fields.nested(*known[i].Items))
			field.Items = &entry
		}
	}
}

func setFieldMetadata(field *formgenmodel.Field, text string) {
	if text == "" {
		return
	}
	metadata := map[string]string{}
	maps.Copy(metadata, field.Metadata)
	metadata[storedControlsMetadata] = text
	field.Metadata = metadata
}

// text has the texts in its first line, and then each control in one of its own.
func (s storedControls) text(controls map[string]storedControl) string {
	if len(controls) == 0 {
		return ""
	}
	lines := make([]string, 0, len(controls)+1)
	for path, control := range controls {
		lines = append(lines, strconv.Quote(path)+":"+jsonLine(control))
	}
	slices.Sort(lines)
	return strings.Join(append([]string{jsonLine(s.texts)}, lines...), "\n")
}

func jsonLine(value any) string {
	line, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(line)
}

// storedControlOf returns what the control of a field has to know, if anything.
func storedControlOf(field formgenmodel.Field) (storedControl, storedValueTexts, bool) {
	control, texts := storedControl{}, storedValueTexts{}
	first, lines, ok := strings.Cut(field.Metadata[storedControlsMetadata], "\n")
	if !ok {
		return control, texts, false
	}
	_, line, ok := strings.Cut("\n"+lines, "\n"+strconv.Quote(field.Metadata["control.path"])+":")
	if !ok {
		if line, ok = strings.CutPrefix(lines, `"":`); !ok {
			return control, texts, false
		}
	}
	line, _, _ = strings.Cut(line, "\n")
	if json.Unmarshal([]byte(line), &control) != nil || json.Unmarshal([]byte(first), &texts) != nil {
		return storedControl{}, texts, false
	}
	return control, texts, true
}
