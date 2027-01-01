package admin

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	nethtml "golang.org/x/net/html"
)

func TestResolveBlockString_IgnoresBooleanLikeValues(t *testing.T) {
	t.Run("config boolean-like string falls back", func(t *testing.T) {
		got := resolveBlockString(map[string]any{"addLabel": "True"}, nil, "addLabel", "Add block")
		if got != "Add block" {
			t.Fatalf("expected fallback label, got %q", got)
		}
	})

	t.Run("ui hint boolean-like string falls back", func(t *testing.T) {
		got := resolveBlockString(nil, map[string]string{"emptyLabel": "true"}, "emptyLabel", "No blocks added yet.")
		if got != "No blocks added yet." {
			t.Fatalf("expected fallback label, got %q", got)
		}
	})
}

func TestResolveBlockString_UsesTrimmedStringValues(t *testing.T) {
	if got := resolveBlockString(map[string]any{"addLabel": "  Add section  "}, nil, "addLabel", "fallback"); got != "Add section" {
		t.Fatalf("expected trimmed config label, got %q", got)
	}
	if got := resolveBlockString(nil, map[string]string{"emptyLabel": "  Nothing yet  "}, "emptyLabel", "fallback"); got != "Nothing yet" {
		t.Fatalf("expected trimmed hint label, got %q", got)
	}
}

// blockListForTest returns a form with a list of blocks and one stored block.
func blockListForTest(items, hints map[string]any) (schema, values map[string]any) {
	schema = map[string]any{"type": "object", "properties": map[string]any{
		"headline": map[string]any{"type": "string"},
		"blocks":   map[string]any{"type": "array", "maxItems": 3, "items": items, "x-formgen": hints},
	}}
	return schema, map[string]any{"blocks": []any{
		map[string]any{"_type": "card", "title": "Q & A", "settings": map[string]any{"wide": true}, "points": []any{"a"}},
	}}
}

func cardSchemaForTest() map[string]any {
	return map[string]any{
		"type":      "object",
		"title":     "Feature card",
		"x-formgen": map[string]any{"icon": "C", "collapsed": true},
		"properties": map[string]any{
			"_type":    map[string]any{"type": "string", "const": "card"},
			"title":    map[string]any{"type": "string", "title": "Card title"},
			"settings": map[string]any{"type": "object"},
			"layout":   map[string]any{"type": "object", "properties": map[string]any{"align": map[string]any{"type": "string"}}},
			"points":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
	}
}

// attributesForTest returns the attributes of every element that has the given one.
func attributesForTest(t *testing.T, form, name string) []map[string]string {
	t.Helper()
	root, err := nethtml.Parse(strings.NewReader(form))
	if err != nil {
		t.Fatalf("parse form: %v", err)
	}
	found := []map[string]string{}
	for node := range root.Descendants() {
		attributes := map[string]string{}
		for _, attribute := range node.Attr {
			attributes[attribute.Key] = attribute.Val
		}
		if _, ok := attributes[name]; ok {
			found = append(found, attributes)
		}
	}
	return found
}

func attributeValuesForTest(t *testing.T, form, name string) []string {
	t.Helper()
	values := []string{}
	for _, attributes := range attributesForTest(t, form, name) {
		values = append(values, attributes[name])
	}
	return values
}

// The blocks of a list are saved only where an editor knows their fields.
func TestFormsEditTheBlocksThatTheirSchemaDescribes(t *testing.T) {
	variants := map[string]any{"oneOf": []any{cardSchemaForTest()}}
	sortable := map[string]any{"widget": "block", "sortable": true}
	for name, field := range map[string][2]map[string]any{
		"widget":             {variants, sortable},
		"component":          {variants, {"widget": "block", "component.name": "block", "component.config": map[string]any{"sortable": true}}},
		"reference":          {{"oneOf": []any{map[string]any{"$ref": "#/$defs/card"}}}, sortable},
		"items with a type":  {{"type": "object", "properties": map[string]any{"card": withTypeForTest("enum", []any{"card"})}}, {"component.name": "block", "component.config": map[string]any{"sortable": true}}},
		"items with a value": {{"type": "object", "properties": map[string]any{"any": withTypeForTest("default", "card")}}, {"component.name": "block", "component.config": map[string]any{"sortable": true}}},
	} {
		t.Run(name, func(t *testing.T) {
			schema, values := blockListForTest(field[0], field[1])
			schema["$defs"] = map[string]any{"card": cardSchemaForTest()}
			html := renderFormForTest(t, schema, values)

			editors := attributesForTest(t, html, "data-block-editor")
			if len(editors) != 1 || editors[0]["data-block-sortable"] != "true" || editors[0]["data-block-library-picker"] != "" {
				t.Fatalf("expected one sortable block editor, got %v in html: %s", editors, html)
			}
			templates := attributesForTest(t, html, "data-block-template")
			if len(templates) != 1 {
				t.Fatalf("expected one template, got %v", templates)
			}
			if templates[0]["data-block-type"] != "card" || templates[0]["data-block-icon"] != "C" || templates[0]["data-block-collapsed"] != "true" {
				t.Errorf("expected the template of the card, got %v", templates)
			}
			if label := templates[0]["data-block-label"]; label != "Feature card" && name != "reference" {
				t.Errorf("expected the title as label, got %q", label)
			}
			if !slices.Contains(attributeValuesForTest(t, html, "data-json-editor-mode"), "hybrid") {
				t.Errorf("expected the editor with rows for settings in html: %s", html)
			}
			// The template names its controls like the block editor does.
			for _, control := range []string{"headline", "blocks", "_type", "title", "settings", "layout.align", "points[0]"} {
				if !slices.Contains(attributeValuesForTest(t, html, "name"), control) {
					t.Errorf("expected a control named %s, got %v", control, attributeValuesForTest(t, html, "name"))
				}
			}
			stored := []any{}
			if err := json.Unmarshal([]byte(submittedByForm(t, html).Get("blocks")), &stored); err != nil || !reflect.DeepEqual(stored, values["blocks"]) {
				t.Errorf("expected the stored blocks %v, got %v (%v)", values["blocks"], stored, err)
			}
		})
	}
}

func withTypeForTest(keyword string, value any) map[string]any {
	card := cardSchemaForTest()
	card["properties"].(map[string]any)["_type"] = map[string]any{"type": "string", keyword: value} //nolint:errcheck // The schema is built above.
	return card
}

// The content type builder names at most the types. The library has their fields.
func TestFormsEditTheBlocksOfTheContentTypeBuilder(t *testing.T) {
	anyBlock := map[string]any{"type": "object", "required": []any{"_type"}, "properties": map[string]any{
		"_type": map[string]any{"type": "string"}, "_schema": map[string]any{"type": "string"},
	}}
	oneType := func(name string) map[string]any {
		return map[string]any{"type": "object", "required": []any{"_type"}, "properties": map[string]any{"_type": map[string]any{"const": name}}}
	}
	for name, test := range map[string]struct {
		items, hints map[string]any
		want         map[string]any
	}{
		"any type":    {anyBlock, map[string]any{"widget": "block", "sortable": true}, map[string]any{}},
		"from hints":  {anyBlock, map[string]any{"widget": "block", "sortable": true, "allowedBlocks": []any{"card", "hero"}, "deniedBlocks": []any{"old"}}, map[string]any{"allowedBlocks": []any{"card", "hero"}, "deniedBlocks": []any{"old"}}},
		"from oneOf":  {map[string]any{"oneOf": []any{oneType("card"), oneType("hero")}}, map[string]any{"widget": "block", "sortable": true}, map[string]any{"allowedBlocks": []any{"card", "hero"}}},
		"own options": {anyBlock, map[string]any{"widget": "block", "component.config": map[string]any{"sortable": true, "maxBlocks": 3, "includeInactive": true, "addLabel": "Add section"}}, map[string]any{"addLabel": "Add section"}},
	} {
		t.Run(name, func(t *testing.T) {
			schema, values := blockListForTest(test.items, test.hints)
			html := renderFormForTest(t, schema, values)
			pickers := attributesForTest(t, html, "data-block-library-picker")
			if len(pickers) != 1 || pickers[0]["data-block-sortable"] != "true" || pickers[0]["data-block-field"] != "blocks" {
				t.Fatalf("expected one sortable block picker, got %v in html: %s", pickers, html)
			}
			test.want["sortable"], test.want["maxBlocks"], test.want["includeInactive"], test.want["apiBase"] = true, 3.0, true, "/admin/api"
			config := map[string]any{}
			if err := json.Unmarshal([]byte(pickers[0]["data-component-config"]), &config); err != nil || !reflect.DeepEqual(config, test.want) {
				t.Errorf("expected config %v, got %v (%v)", test.want, config, err)
			}
			if scripts := attributeValuesForTest(t, html, "src"); !slices.Contains(scripts, "/admin/assets/dist/formgen/block_library_picker.js") {
				t.Errorf("expected the script of the picker, got %v", scripts)
			}
			stored := []any{}
			if err := json.Unmarshal([]byte(submittedByForm(t, html).Get("blocks")), &stored); err != nil || !reflect.DeepEqual(stored, values["blocks"]) {
				t.Errorf("expected the stored blocks %v, got %v (%v)", values["blocks"], stored, err)
			}
		})
	}
}

// A list inside an object submits its blocks under the path of the list.
func TestBlockEditorsNameTheirListByItsPath(t *testing.T) {
	list, _ := blockListForTest(map[string]any{"oneOf": []any{cardSchemaForTest()}}, map[string]any{"widget": "block"})
	picker, _ := blockListForTest(map[string]any{"oneOf": []any{map[string]any{"properties": map[string]any{"_type": map[string]any{"const": "card"}}}}}, map[string]any{"widget": "block"})
	stored := []any{map[string]any{"_type": "card"}}
	html := renderFormForTest(t, map[string]any{"type": "object", "properties": map[string]any{"body": list, "aside": picker}}, map[string]any{
		"body": map[string]any{"blocks": stored}, "aside": map[string]any{"blocks": stored},
	})
	submitted := submittedByForm(t, html)
	for _, path := range []string{"body.blocks", "aside.blocks"} {
		if submitted.Get(path) != `[{"_type":"card"}]` {
			t.Errorf("expected the blocks under %s, got %v", path, submitted)
		}
		if fields := attributeValuesForTest(t, html, "data-block-field"); !slices.Contains(fields, path) {
			t.Errorf("expected an editor for %s, got %v", path, fields)
		}
	}
}

func TestBlocksShowOneRowPerEntryOfAList(t *testing.T) {
	text := map[string]any{"type": "string"}
	block := map[string]any{"type": "object", "$schema": "https://json-schema.org/draft/2020-12/schema", "properties": map[string]any{
		"_type":  map[string]any{"type": "string", "const": "card"},
		"points": map[string]any{"type": "array", "items": text},
		"links": map[string]any{"type": "array", "x-formgen": map[string]any{"repeaterLabel": "link", "updateIntent": true}, "items": map[string]any{
			"type": "object", "properties": map[string]any{"label": text, "tones": map[string]any{"type": "array", "items": text}},
		}},
		"extras": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
		"blocks": map[string]any{"type": "array", "x-formgen": map[string]any{"widget": "block"}, "items": map[string]any{
			"type": "object", "properties": map[string]any{"_type": text, "_schema": text},
		}},
		"inner": map[string]any{"type": "array", "x-formgen": map[string]any{"component.name": "block"}, "items": map[string]any{
			"type": "object", "properties": map[string]any{"quote": map[string]any{"type": "object", "properties": map[string]any{"text": text}}},
		}},
		"picker": map[string]any{"type": "array", "x-formgen": map[string]any{"widget": "block-library-picker"}},
		"locked": map[string]any{"type": "array", "readOnly": true, "items": text},
		"photos": map[string]any{"type": "array", "readOnly": true, "items": text, "x-formgen": map[string]any{"widget": "media-picker"}},
	}}
	given := deepCloneAnyMap(block)
	validator, err := NewFormgenSchemaValidator("/admin")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	library, err := validator.renderBlockTemplate(context.Background(), block, nil, "card")
	if err != nil {
		t.Fatalf("render block: %v", err)
	}
	schema, values := blockListForTest(map[string]any{"oneOf": []any{block}}, map[string]any{"widget": "block"})
	typed := deepCloneAnyMap(block)
	typed["properties"].(map[string]any)["_type"] = map[string]any{"type": "string", "enum": []any{"card"}} //nolint:errcheck // The schema is built above.
	items, _ := blockListForTest(map[string]any{"type": "object", "properties": map[string]any{"card": typed}}, map[string]any{"component.name": "block"})
	for name, html := range map[string]string{"library": library, "schema": renderFormForTest(t, schema, values), "items": renderFormForTest(t, items, values)} {
		lists := attributeValuesForTest(t, html, "data-formgen-array-name")
		slices.Sort(lists)
		if want := []string{"blocks", "extras", "inner", "links", "links[0].tones", "picker", "points"}; !slices.Equal(lists, want) {
			t.Errorf("%s: expected rows for %v, got %v", name, want, lists)
		}
		for text, count := range map[string]int{">Add entry</button>": 6, ">Remove entry</button>": 6, ">Add link</button>": 1, ">Remove link</button>": 1} {
			if got := strings.Count(html, text); got != count {
				t.Errorf("%s: expected %d of %s, got %d", name, count, text, got)
			}
		}
		controls := []string{}
		for _, attributes := range attributesForTest(t, html, "data-formgen-prototype-disabled") {
			controls = append(controls, attributes["name"])
		}
		slices.Sort(controls)
		if want := []string{"blocks[0]", "extras[0]", "inner[0]", "links[0].label", "links[0].tones[0]", "picker[0]", "points[0]"}; !slices.Equal(controls, want) {
			t.Errorf("%s: expected controls %v in new rows, got %v", name, want, controls)
		}
		if modes := attributeValuesForTest(t, html, "data-json-editor-mode"); !slices.Equal(modes, []string{"hybrid", "hybrid", "hybrid", "raw", "hybrid"}) {
			t.Errorf("%s: expected the editor with rows for every object in a list, got %v", name, modes)
		}
		locked := attributesForTest(t, html, "data-json-editor-readonly")
		if len(locked) != 1 || !slices.Contains(attributeValuesForTest(t, html, "data-component"), "media_picker") {
			t.Errorf("%s: expected one list as JSON that nobody can change, and the photos in their picker, got %v in html: %s", name, locked, html)
		}
		if strings.Contains(html, "__present") || strings.Contains(html, "_row_state") {
			t.Errorf("%s: expected no markers for partial updates in html: %s", name, html)
		}
	}
	if !reflect.DeepEqual(block, given) {
		t.Errorf("expected the given schema to stay as it is, got %v", block)
	}

	delete(block["properties"].(map[string]any), "blocks") //nolint:errcheck // The schema is built above.
	if html := renderFormForTest(t, block, nil); strings.Contains(html, "data-formgen-array-items") {
		t.Errorf("expected only blocks to get rows from the block editor, got html: %s", html)
	}
}

// A generator may render the same fields again.
func TestBlockTemplatesLeaveTheirFieldsAsTheyAre(t *testing.T) {
	field := func() formgenmodel.Field {
		return formgenmodel.Field{Name: "blocks", Nested: []formgenmodel.Field{{
			Name: "card", Type: formgenmodel.FieldTypeObject, Nested: []formgenmodel.Field{
				{Name: "points", Type: formgenmodel.FieldTypeArray, UIHints: map[string]string{"updateIntent": "true"}, Metadata: map[string]string{"a": "b"}, Items: &formgenmodel.Field{Type: formgenmodel.FieldTypeString}},
			},
		}}}
	}
	given := field()
	rendered := []formgenmodel.Field{}
	if _, err := blockDefinitionsFromField(given, func(value any) (string, error) {
		rendered = append(rendered, value.(formgenmodel.Field)) //nolint:errcheck // The renderer hands over fields.
		return "", nil
	}); err != nil {
		t.Fatalf("definitions: %v", err)
	}
	if len(rendered) != 1 || rendered[0].Metadata["control.name"] != "points" || rendered[0].UIHints["cardinality"] != "many" {
		t.Errorf("expected the prepared list, got %+v", rendered)
	}
	if !reflect.DeepEqual(given, field()) {
		t.Errorf("expected the given field to stay as it is, got %+v", given)
	}
}
