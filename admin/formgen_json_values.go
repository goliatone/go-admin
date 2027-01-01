package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/goliatone/go-admin/internal/primitives"
	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	formgenorchestrator "github.com/goliatone/go-formgen/pkg/orchestrator"
	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
	"github.com/goliatone/go-formgen/pkg/widgets"
)

// WithFormgenJSONValues shows stored objects and lists as JSON in the fields
// that edit them as a whole. go-formgen hands every object on to the fields for
// its properties. A field without such fields would open empty, and saving the
// form would empty what is stored.
func WithFormgenJSONValues() formgenorchestrator.Option {
	return formgenorchestrator.WithRenderOptionsResolver(func(
		_ context.Context,
		_ formgenorchestrator.Request,
		form formgenmodel.FormModel,
		options formgenrender.RenderOptions,
	) (formgenrender.RenderOptions, error) {
		if len(options.Values) > 0 {
			options.Values = newFormgenFields(form.Fields).values("", options.Values)
		}
		return options, nil
	})
}

// formgenFields holds the fields of a form by their path.
type formgenFields map[string]formgenmodel.Field

func newFormgenFields(fields []formgenmodel.Field) formgenFields {
	byPath := formgenFields{}
	byPath.add("", fields)
	return byPath
}

func (f formgenFields) add(parent string, fields []formgenmodel.Field) {
	for _, field := range fields {
		path := formgenFieldPath(parent, field.Name)
		f[path] = field
		f.add(path, field.Nested)
	}
}

func formgenFieldPath(parent, name string) string {
	if name = strings.TrimSpace(name); parent == "" {
		return name
	}
	return parent + "." + name
}

// values returns a copy, because the stored record must stay as it is.
func (f formgenFields) values(path string, stored map[string]any) map[string]any {
	out := make(map[string]any, len(stored))
	for name, value := range stored {
		out[name] = f.value(formgenFieldPath(path, name), value)
	}
	return out
}

func (f formgenFields) value(path string, stored any) any {
	switch typed := stored.(type) {
	case formgenrender.ValueWithProvenance:
		typed.Value = f.value(path, typed.Value)
		return typed
	case *formgenrender.ValueWithProvenance:
		if typed == nil {
			return stored
		}
		return f.value(path, *typed)
	}
	field, known := f[path]
	if !known {
		if object, ok := stored.(map[string]any); ok {
			return f.values(path, object)
		}
		return stored
	}
	if !formgenEditsWhole(field) {
		if object, ok := formgenObject(stored); ok {
			return f.values(path, object)
		}
	}
	return formgenWholeValue(field, stored)
}

// formgenEditsWhole reports whether one control shows all that a field stores.
func formgenEditsWhole(field formgenmodel.Field) bool {
	if len(field.Nested) == 0 {
		return true
	}
	switch primitives.FirstNonEmptyRaw(formgenOwnComponent(field), formgenWidget(field)) {
	case components.NameJSONEditor, widgets.WidgetJSONEditor, components.NameTextarea, "schema-editor":
		return true
	default:
		return false
	}
}

func formgenOwnComponent(field formgenmodel.Field) string {
	return primitives.FirstNonEmptyRaw(field.UIHints["component"], field.Metadata["component.name"])
}

func formgenWidget(field formgenmodel.Field) string {
	return primitives.FirstNonEmptyRaw(field.Metadata["admin.widget"], field.Metadata["widget"], field.UIHints["widget"])
}

func formgenWholeValue(field formgenmodel.Field, stored any) any {
	if field.Sensitive || field.Relationship != nil || slices.ContainsFunc(field.Nested, formgenSensitive) {
		return stored
	}
	if field.Type == formgenmodel.FieldTypeArray {
		return formgenListValue(field, stored)
	}
	return formgenJSONValue(stored)
}

// formgenSensitive reports whether a field or anything inside it is a secret.
func formgenSensitive(field formgenmodel.Field) bool {
	return field.Sensitive || slices.ContainsFunc(field.Nested, formgenSensitive) ||
		slices.ContainsFunc(field.OneOf, formgenSensitive) || field.Items != nil && formgenSensitive(*field.Items)
}

// formgenListValue prepares each entry of a list for the fields of an entry. A
// list with a component of its own gets its objects as they are.
func formgenListValue(field formgenmodel.Field, stored any) any {
	list := reflect.Indirect(reflect.ValueOf(stored))
	if list.Kind() == reflect.Map && list.Len() > 0 {
		list = reflect.ValueOf([]any{stored})
	}
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return stored
	}
	entry := formgenmodel.Field{}
	if field.Items != nil {
		entry = *field.Items
	}
	hasObjects := entry.Type == formgenmodel.FieldTypeObject || entry.Type == formgenmodel.FieldTypeArray || len(entry.Nested) > 0
	if component := formgenOwnComponent(field); hasObjects && component != "" && component != components.NameArray {
		return list.Interface()
	}
	fields := newFormgenFields(entry.Nested)
	fields[""] = entry
	out := make([]any, list.Len())
	for i := range out {
		out[i] = fields.value("", list.Index(i).Interface())
	}
	return out
}

// formgenJSON is JSON text that go-formgen prints as it is, also in a list.
type formgenJSON string

func (text formgenJSON) String() string { return string(text) }

func (text formgenJSON) MarshalJSON() ([]byte, error) { return []byte(text), nil }

// formgenJSONValue returns the JSON text of objects and lists. Other values,
// also those that have a text of their own, such as times, stay as they are.
func formgenJSONValue(stored any) any {
	switch typed := stored.(type) {
	case nil, string, fmt.Stringer:
		return stored
	case []byte:
		return string(typed)
	}
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(stored); err != nil || !strings.ContainsRune("{[", rune(text.Bytes()[0])) {
		return stored
	}
	return formgenJSON(bytes.TrimSpace(text.Bytes()))
}

// formgenObject returns a struct or any map as the plain object that go-formgen
// hands on to the fields for its properties.
func formgenObject(stored any) (map[string]any, bool) {
	if object, ok := stored.(map[string]any); ok {
		return object, true
	}
	text, ok := formgenJSONValue(stored).(formgenJSON)
	if !ok {
		return nil, false
	}
	var object map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(text)))
	decoder.UseNumber()
	return object, decoder.Decode(&object) == nil
}
