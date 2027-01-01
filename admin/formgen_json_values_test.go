package admin

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	formgenrender "github.com/goliatone/go-formgen/pkg/render"
)

// Opening a form and saving it untouched sends back the objects it was given.
func TestFormsShowStoredObjectsAsJSON(t *testing.T) {
	type place struct {
		City string         `json:"city"`
		More map[string]any `json:"more"`
	}
	object := map[string]any{"count": 1, "deep": map[string]any{"list": []any{1.5, "x", nil, true}}, "a.b": "<b> & \"two\"\n  lines"}
	free := map[string]any{"type": "object"}
	text := map[string]any{"type": "string"}
	withProperties := map[string]any{"type": "object", "properties": map[string]any{"city": text, "more": free}}
	with := func(schema map[string]any, key string, value any) map[string]any {
		out := deepCloneAnyMap(schema)
		out[key] = value
		return out
	}
	list := func(items any) map[string]any { return map[string]any{"type": "array", "items": items} }

	for name, test := range map[string]struct {
		field  map[string]any
		stored any
		// What the browser sends, by the name of the control.
		want map[string]any
	}{
		"object":                 {free, object, map[string]any{"f": object}},
		"list in an object":      {free, []any{object, 2}, map[string]any{"f": []any{object, 2}}},
		"empty over a default":   {with(free, "default", object), map[string]any{}, map[string]any{"f": map[string]any{}}},
		"any type":               {map[string]any{"title": "F"}, object, map[string]any{"f": object}},
		"object or null":         {map[string]any{"type": []any{"object", "null"}}, object, map[string]any{"f": object}},
		"definition":             {map[string]any{"$ref": "#/$defs/free"}, object, map[string]any{"f": object}},
		"read only":              {with(free, "readOnly", true), object, map[string]any{"f": object}},
		"text field":             {text, object, map[string]any{"f": object}},
		"list in a text field":   {text, []any{"a", 1}, map[string]any{"f": []any{"a", 1}}},
		"inside an object":       {withProperties, map[string]any{"city": "Bern", "more": object}, map[string]any{"f.city": "Bern", "f.more": object}},
		"whole with properties":  {with(withProperties, "x-formgen", map[string]any{"widget": "json-editor"}), object, map[string]any{"f": object}},
		"list of objects":        {list(free), []any{object, map[string]any{"z": 1}}, map[string]any{"f[0]": object, "f[1]": map[string]any{"z": 1}}},
		"objects in text list":   {list(text), []any{"a", object}, map[string]any{"f[0]": "a", "f[1]": object}},
		"rows":                   {list(withProperties), []any{map[string]any{"city": "Bern", "more": object}}, map[string]any{"f[0].city": "Bern", "f[0].more": object}},
		"object in a list field": {list(free), object, map[string]any{"f[0]": object}},
		"list editor":            {with(list(free), "x-formgen", map[string]any{"widget": "json-editor"}), []any{object}, map[string]any{"f": []any{object}}},
		"blocks":                 {map[string]any{"type": "array", "x-formgen": map[string]any{"widget": "block-library-picker"}}, []any{object}, map[string]any{"f": []any{object}}},

		"Go map":            {free, map[string]int{"a": 1}, map[string]any{"f": map[string]any{"a": 1}}},
		"Go maps in a list": {list(free), []map[string]any{object}, map[string]any{"f[0]": object}},
		"Go struct":         {withProperties, place{"Bern", object}, map[string]any{"f.city": "Bern", "f.more": object}},
		"Go structs":        {list(withProperties), []place{{"Bern", object}}, map[string]any{"f[0].city": "Bern", "f[0].more": object}},
		"raw JSON":          {free, json.RawMessage(`{"a":1}`), map[string]any{"f": map[string]any{"a": 1}}},
		"JSON column":       {free, []byte(`{"a":1}`), map[string]any{"f": map[string]any{"a": 1}}},
		"provenance":        {free, formgenrender.ValueWithProvenance{Value: object, Provenance: "import"}, map[string]any{"f": object}},
		"provenance below":  {withProperties, &formgenrender.ValueWithProvenance{Value: map[string]any{"more": object}, Readonly: true}, map[string]any{"f.city": "", "f.more": object}},
	} {
		t.Run(name, func(t *testing.T) {
			before := jsonTextForTest(t, test.stored)
			html := renderFormForTest(t, map[string]any{
				"type":       "object",
				"properties": map[string]any{"f": test.field},
				"$defs":      map[string]any{"free": free},
			}, map[string]any{"f": test.stored})

			got := submittedByForm(t, html)
			if len(got) != len(test.want) {
				t.Errorf("expected controls %v, got %q", test.want, got)
			}
			for control, want := range test.want {
				sent := got.Get(control)
				if plain, ok := want.(string); ok {
					if sent != plain {
						t.Errorf("expected %s to send %q, got %q", control, plain, sent)
					}
					continue
				}
				var value any
				if err := json.Unmarshal([]byte(sent), &value); err != nil || jsonTextForTest(t, value) != jsonTextForTest(t, want) {
					t.Errorf("expected %s to send %s, got %q", control, jsonTextForTest(t, want), sent)
				}
			}
			if after := jsonTextForTest(t, test.stored); after != before {
				t.Errorf("expected the stored value to stay %s, got %s", before, after)
			}
		})
	}
}

func TestFormsKeepSensitiveObjectsHidden(t *testing.T) {
	secret := map[string]any{"type": "object", "x-formgen": map[string]any{"sensitive": true}}
	account := map[string]any{
		"type":       "object",
		"properties": map[string]any{"user": map[string]any{"type": "string"}, "key": secret},
		"x-formgen":  map[string]any{"widget": "json-editor"},
	}
	html := renderFormForTest(t, map[string]any{
		"type":       "object",
		"properties": map[string]any{"secret": secret, "account": account},
	}, map[string]any{
		"secret":  map[string]any{"token": "hidden-value"},
		"account": map[string]any{"user": "ada", "key": map[string]any{"token": "hidden-value"}},
	})
	if strings.Contains(html, "hidden-value") {
		t.Errorf("expected the form to keep sensitive objects to itself, got html: %s", html)
	}
}

func jsonTextForTest(t *testing.T, value any) string {
	t.Helper()
	if raw, ok := value.([]byte); ok {
		return string(raw)
	}
	var text bytes.Buffer
	if err := json.NewEncoder(&text).Encode(value); err != nil {
		t.Fatalf("write %#v as JSON: %v", value, err)
	}
	return strings.TrimSpace(text.String())
}
