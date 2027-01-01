package admin

import (
	"context"
	"fmt"
	"maps"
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

// VisitJSONFields calls visit for every value of a record that the form of a
// schema edits as JSON text: whole objects, and lists in the JSON editor. It also
// looks into objects, rows and blocks. Fields for text stay out, because they
// accept any text, and so do blocks from the library, which a schema does not
// describe.
//
// The path consists of field names and row positions. The label names the field
// as the form does, such as "Links › 2 › Settings".
//
// Quickstart looks for this method by name and signature, because it also builds
// against releases without it.
func (v *FormgenSchemaValidator) VisitJSONFields(
	ctx context.Context,
	schema map[string]any,
	opts SchemaValidationOptions,
	record map[string]any,
	visit func(path []any, label string, value any),
) error {
	form, err := formgenEntry(ctx, schema, opts)
	if err != nil {
		return err
	}
	formgenJSONVisitor(visit).fields(form.Nested, record, formgenPlace{})
	return nil
}

// formgenEntry returns an object with the fields of the form that a schema
// describes. Like the forms themselves, it adds the version of JSON Schema that
// go-formgen wants to know.
func formgenEntry(ctx context.Context, schema map[string]any, opts SchemaValidationOptions) (formgenmodel.Field, error) {
	if strings.TrimSpace(toString(schema["$schema"])) == "" {
		document := map[string]any{}
		maps.Copy(document, schema)
		document["$schema"] = "https://json-schema.org/draft/2020-12/schema"
		schema = document
	}
	form := &formgenFormReader{}
	reader := &FormgenSchemaValidator{renderer: form.Name(), orchestrator: formgenorchestrator.New(
		formgenorchestrator.WithRenderer(form),
		formgenorchestrator.WithSchemaTransformer(formgenFieldTransformer()),
	)}
	_, err := reader.RenderForm(ctx, schema, opts, formgenrender.RenderOptions{})
	return formgenmodel.Field{Type: formgenmodel.FieldTypeObject, Nested: form.Fields}, err
}

// formgenFormReader is a renderer that keeps the form instead of drawing it.
type formgenFormReader struct{ formgenmodel.FormModel }

func (*formgenFormReader) Name() string { return "reader" }

func (*formgenFormReader) ContentType() string { return "" }

func (r *formgenFormReader) Render(_ context.Context, form formgenmodel.FormModel, _ formgenrender.RenderOptions) ([]byte, error) {
	r.FormModel = form
	return nil, nil
}

// formgenPlace says where a value is, for the program and for people.
type formgenPlace struct {
	path   []any
	labels []string
}

func (p formgenPlace) at(step any, label string) formgenPlace {
	return formgenPlace{path: append(slices.Clone(p.path), step), labels: append(slices.Clone(p.labels), label)}
}

type formgenJSONVisitor func(path []any, label string, value any)

func (visit formgenJSONVisitor) fields(fields []formgenmodel.Field, record any, place formgenPlace) {
	object, ok := formgenObject(record)
	if !ok {
		return
	}
	for _, field := range fields {
		if value, ok := object[field.Name]; ok {
			visit.value(field, value, place.at(field.Name, primitives.FirstNonEmptyRaw(field.Label, field.Name)))
		}
	}
}

func (visit formgenJSONVisitor) value(field formgenmodel.Field, value any, place formgenPlace) {
	control := formgenControl(field)
	switch {
	case formgenSendsJSON(field, control):
		visit(place.path, strings.Join(place.labels, " › "), value)
	case control == components.NameObject:
		visit.fields(field.Nested, value, place)
	case control == components.NameArray && field.Items != nil:
		for i, row := range formgenRows(value) {
			visit.value(*field.Items, row, place.at(i, fmt.Sprint(i+1)))
		}
	case control == "block":
		for i, row := range formgenRows(value) {
			if block, ok := formgenBlock(field, row); ok {
				visit.fields(block.Nested, row, place.at(i, fmt.Sprintf("%d. %s", i+1, block.Label)))
			}
		}
	}
}

// formgenBlock returns the description of a block in a list.
func formgenBlock(list formgenmodel.Field, entry any) (formgenmodel.Field, bool) {
	block, ok := formgenObject(entry)
	if !ok {
		return formgenmodel.Field{}, false
	}
	for _, candidate := range blockDefinitionCandidates(list) {
		if kind := blockTypeFromField(candidate); kind != "" && kind == block["_type"] {
			candidate.Label = primitives.FirstNonEmptyRaw(candidate.Label, kind)
			return candidate, true
		}
	}
	return formgenmodel.Field{}, false
}

// formgenRows returns the entries of any list.
func formgenRows(value any) []any {
	if rows, ok := value.([]any); ok {
		return rows
	}
	list := reflect.Indirect(reflect.ValueOf(value))
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return nil
	}
	rows := make([]any, list.Len())
	for i := range rows {
		rows[i] = list.Index(i).Interface()
	}
	return rows
}

// formgenSendsJSON reports whether a control submits an object or a list as JSON.
// In other controls for lists a single word is a list with one entry.
func formgenSendsJSON(field formgenmodel.Field, control string) bool {
	switch field.Type {
	case formgenmodel.FieldTypeObject:
		return control == components.NameJSONEditor || control == components.NameTextarea || control == "schema-editor"
	case formgenmodel.FieldTypeArray:
		return control == components.NameJSONEditor
	default:
		return false
	}
}

// formgenControl returns the component that go-formgen picks for an object or a
// list: the one that the field names, else the one of its widget, else the one of
// its type. Only widgets that go-formgen knows count.
func formgenControl(field formgenmodel.Field) string {
	if component := formgenOwnComponent(field); component != "" {
		return component
	}
	switch widget := strings.ToLower(formgenWidget(field)); widget {
	case widgets.WidgetJSONEditor:
		return components.NameJSONEditor
	case components.NameTextarea, widgets.WidgetCodeEditor:
		return components.NameTextarea
	case widgets.WidgetToggle, widgets.WidgetSelect, widgets.WidgetChips,
		components.NameWysiwyg, "rich-text", "rich_text",
		components.NameMediaPicker, "media-picker", components.NameFileUploader,
		components.NameDatetimeRange, "datetime_range":
		return widget
	}
	switch {
	case field.Type == formgenmodel.FieldTypeObject && field.Relationship == nil && len(field.Nested) == 0:
		return components.NameJSONEditor
	case field.Type == formgenmodel.FieldTypeObject:
		return components.NameObject
	case field.Type == formgenmodel.FieldTypeArray && !slices.Contains([]string{components.NameSelect, widgets.WidgetChips}, strings.TrimSpace(field.UIHints["collectionRenderer"])):
		return components.NameArray
	default:
		return ""
	}
}
