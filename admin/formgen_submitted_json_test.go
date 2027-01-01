package admin

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"testing"

	formgenrender "github.com/goliatone/go-formgen/pkg/render"
)

func TestVisitJSONFieldsFindsWhatAFormSendsAsJSON(t *testing.T) {
	text := map[string]any{"type": "string"}
	free := map[string]any{"type": "object"}
	titled := func(title string, schema map[string]any) map[string]any {
		out := map[string]any{"title": title}
		for key, value := range schema {
			out[key] = value
		}
		return out
	}
	fields := func(properties map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": properties}
	}
	block := func(kind, title string, properties map[string]any) map[string]any {
		properties["_type"] = map[string]any{"const": kind, "default": kind}
		return titled(title, fields(properties))
	}
	schema := map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": map[string]any{
		"title":    text,
		"example":  map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "json-editor"}},
		"settings": titled("Display settings", free),
		"missing":  free,
		"tags":     titled("Tags", map[string]any{"type": "array"}),
		"words":    map[string]any{"type": "array", "items": text},
		"seo":      titled("Search", fields(map[string]any{"data": titled("Data", free), "note": text})),
		"links":    titled("Links", map[string]any{"type": "array", "items": fields(map[string]any{"label": text, "options": titled("Options", free)})}),
		"notes":    titled("Notes", map[string]any{"type": "array", "items": free}),
		"sections": titled("Sections", map[string]any{
			"type": "array", "x-formgen": map[string]any{"widget": "block"}, "items": map[string]any{"oneOf": []any{
				block("hero", "Hero banner", map[string]any{"title": text, "layout": titled("Layout", free)}),
				block("text", "Text", map[string]any{"body": text}),
			}},
		}),
		"library": map[string]any{"type": "array", "x-formgen": map[string]any{"widget": "block-library-picker"}},
	}}
	record := map[string]any{
		"title":    "{broken",
		"example":  "{broken",
		"settings": "{broken",
		"tags":     []any{"one"},
		"words":    []any{"{broken"},
		"seo":      map[string]any{"data": "{broken", "note": "{broken"},
		"links":    []any{map[string]any{"label": "{broken"}, map[string]any{"options": map[string]any{"a": 1}}},
		// Stored records can have lists and objects of any type.
		"notes": []map[string]string{{"a": "b"}},
		"sections": []any{
			map[string]any{"_type": "text", "body": "{broken"},
			map[string]any{"_type": "hero", "title": "{broken", "layout": 5},
			map[string]any{"_type": "unknown", "layout": "{broken"},
			"{broken",
		},
		"library": []any{map[string]any{"_type": "hero", "layout": "{broken"}},
		"other":   "{broken",
	}
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	found := map[string]string{}
	err = validator.VisitJSONFields(t.Context(), schema, SchemaValidationOptions{Slug: "pages"}, record, func(path []any, label string, value any) {
		encoded, encodeErr := json.Marshal(value)
		if encodeErr != nil {
			t.Fatalf("encode %v: %v", path, encodeErr)
		}
		found[fmt.Sprint(path...)] = label + " = " + string(encoded)
	})
	if err != nil {
		t.Fatalf("visit: %v", err)
	}
	want := map[string]string{
		"settings":        `Display settings = "{broken"`,
		"tags":            `Tags = ["one"]`,
		"seodata":         `Search › Data = "{broken"`,
		"links1options":   `Links › 2 › Options = {"a":1}`,
		"notes0":          `Notes › 1 = {"a":"b"}`,
		"sections1layout": `Sections › 2. Hero banner › Layout = 5`,
	}
	if !reflect.DeepEqual(found, want) {
		t.Errorf("expected %v, got %v", want, found)
	}

	if err = validator.VisitJSONFields(t.Context(), nil, SchemaValidationOptions{}, record, nil); err == nil {
		t.Error("expected an error without a schema")
	}
}

// The visitor has to agree with go-formgen about the control of a field. A field
// that it takes for JSON by mistake would refuse plain text, and one that it
// misses would store broken JSON.
func TestVisitJSONFieldsAgreesWithTheDrawnForm(t *testing.T) {
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("new validator: %v", err)
	}
	object, text := map[string]any{"type": "object"}, map[string]any{"type": "string"}
	rows := map[string]any{"type": "object", "properties": map[string]any{"inner": text}}
	relation := map[string]any{"type": "hasMany", "target": "authors"}
	shapes := map[string]map[string]any{
		"text":                   text,
		"object":                 object,
		"object with fields":     rows,
		"related object":         {"type": "object", "x-relationships": map[string]any{"type": "belongsTo", "target": "authors"}},
		"list":                   {"type": "array"},
		"list of texts":          {"type": "array", "items": text},
		"list of choices":        {"type": "array", "items": map[string]any{"type": "string", "enum": []any{"a", "b"}}},
		"list of objects":        {"type": "array", "items": object},
		"list of rows":           {"type": "array", "items": rows},
		"list of related things": {"type": "array", "items": object, "x-relationships": relation},
		"list of linked things":  {"type": "array", "items": object, "x-relationships": relation, "x-endpoint": map[string]any{"url": "/admin/api/authors"}},
	}
	hints := []map[string]any{{}}
	for _, widget := range []string{
		"json-editor", "JSON-Editor", "textarea", "code-editor", "key-value", "something else",
		"select", "chips", "toggle", "wysiwyg", "rich-text", "rich_text",
		"media-picker", "media_picker", "file_uploader", "datetime-range", "datetime_range",
	} {
		hints = append(hints, map[string]any{"widget": widget})
	}
	for _, component := range []string{"json_editor", "textarea", "array", "object", "input", "select", "wysiwyg"} {
		hints = append(hints, map[string]any{"component.name": component})
	}
	record := map[string]any{"field": []any{map[string]any{"inner": "text"}}}
	opts := SchemaValidationOptions{Slug: "pages"}
	drawn, asJSON := 0, 0
	for name, shape := range shapes {
		for _, hint := range hints {
			field := deepCloneAnyMap(shape)
			maps.Copy(ensureExtensionObject(field, "x-formgen"), hint)
			schema := map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "properties": map[string]any{"field": field}}
			form, renderErr := validator.RenderForm(t.Context(), schema, opts, formgenrender.RenderOptions{Values: record})
			if renderErr != nil {
				continue // go-formgen cannot draw a list that does not say what it contains.
			}
			drawn++
			want := name != "text" && strings.Contains(form, `data-component="json_editor"`) ||
				field["type"] == "object" && strings.Contains(form, `data-component="textarea"`)
			if want {
				asJSON++
			}
			visited := false
			if err = validator.VisitJSONFields(t.Context(), schema, opts, record, func([]any, string, any) { visited = true }); err != nil {
				t.Errorf("%s with %v: %v", name, hint, err)
			}
			if visited != want {
				t.Errorf("%s with %v: drawn as JSON %v, visited %v", name, hint, want, visited)
			}
		}
	}
	if drawn < 200 || asJSON < 40 {
		t.Errorf("expected many forms and JSON fields to compare, got %d and %d", drawn, asJSON)
	}
}
