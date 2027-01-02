package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	cms "github.com/goliatone/go-cms"
	formgenrender "github.com/goliatone/go-formgen/pkg/render"
)

// entryFormForTest opens and saves the form of an entry, as a page does.
type entryFormForTest struct {
	admin            *Admin
	panel            *Panel
	schema, uiSchema map[string]any
}

func newEntryFormForTest(show bool, properties map[string]any) entryFormForTest {
	return entryFormForTest{&Admin{config: Config{ShowSensitiveValues: show}}, &Panel{name: "notes", repo: NewMemoryRepository()}, objectForTest(properties), nil}
}

// open returns the form of an entry. After a save that was refused, it shows what
// somebody has submitted.
func (f entryFormForTest) open(t *testing.T, stored, submitted map[string]any) string {
	t.Helper()
	ctx, values, err := f.admin.PrepareEntryForm(context.Background(), f.panel, f.schema, f.uiSchema, stored, submitted, "en")
	if err != nil {
		t.Fatalf("prepare form: %v", err)
	}
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	document := maps.Clone(f.schema)
	document["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	html, err := validator.RenderForm(ctx, document, SchemaValidationOptions{Slug: "notes", UISchema: f.uiSchema}, formgenrender.RenderOptions{Values: values})
	if err != nil {
		t.Fatalf("render form: %v", err)
	}
	return html
}

// save returns what is stored afterwards, and the rows that it cannot complete.
func (f entryFormForTest) save(t *testing.T, stored, sent map[string]any) (map[string]any, []string) {
	t.Helper()
	var changed []string
	record, finish, err := f.admin.CompleteEntryForm(context.Background(), f.panel, f.schema, f.uiSchema, stored, sent, func(label string) { changed = append(changed, label) })
	if err != nil {
		t.Fatalf("complete form: %v", err)
	}
	return finish(record), changed
}

// sentForTest reads what a browser sends for an untouched form. All values are
// texts, like those of the fields that need it.
func sentForTest(t *testing.T, html string) map[string]any {
	t.Helper()
	return recordForTest(submittedByForm(t, html))
}

var formNameForTest = regexp.MustCompile(`[^.\[\]]+|\[[0-9]*\]`)

func recordForTest(values url.Values) map[string]any {
	var record any = map[string]any{}
	var put func(node any, path []string, value any) any
	put = func(node any, path []string, value any) any {
		if len(path) == 0 {
			return value
		}
		if position, ok := strings.CutPrefix(path[0], "["); ok {
			rows := formgenRows(node)
			i, err := strconv.Atoi(strings.TrimSuffix(position, "]"))
			for err == nil && len(rows) <= i {
				rows = append(rows, nil)
			}
			rows[i] = put(rows[i], path[1:], value)
			return rows
		}
		object, ok := node.(map[string]any)
		if !ok {
			object = map[string]any{}
		}
		object[path[0]] = put(object[path[0]], path[1:], value)
		return object
	}
	for name, texts := range values {
		record = put(record, formNameForTest.FindAllString(name, -1), texts[0])
	}
	return mustAs[map[string]any](record)
}

func secretFieldForTest(schema map[string]any) map[string]any {
	schema = maps.Clone(schema)
	hints := maps.Clone(extractMap(schema["x-formgen"]))
	if hints == nil {
		hints = map[string]any{}
	}
	hints["sensitive"] = true
	schema["x-formgen"] = hints
	return schema
}

// An empty control says nothing about a hidden value, so there has to be another
// way to remove it.
func TestFormsKeepReplaceAndRemoveHiddenValues(t *testing.T) {
	text := map[string]any{"type": "string"}
	for name, test := range map[string]struct {
		field                                  map[string]any
		stored, untouched, typed, new, without any
	}{
		"text":               {text, "old", "", "new", "new", ""},
		"several lines":      {map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "textarea"}}, "old\n\nlines", "", "new\r\n\r\nlines", "new\n\nlines", ""},
		"text with a length": {map[string]any{"type": "string", "minLength": 3}, "old", "", "new", "new", nil},
		"number":             {map[string]any{"type": "integer"}, 5, "", 7.0, 7.0, nil},
		"box":                {map[string]any{"type": "boolean"}, true, false, true, true, false},
		"menu":               {map[string]any{"type": "string", "enum": []any{"low", "high"}}, "high", "", "low", "low", nil},
		"object":             {map[string]any{"type": "object"}, map[string]any{"key": "old"}, "", map[string]any{}, map[string]any{}, map[string]any{}},
		"texts":              {map[string]any{"type": "array", "items": text}, []any{"old", "older"}, []any{""}, []any{"new"}, []any{"new"}, []any{}},
		"rows": {
			map[string]any{"type": "array", "items": objectForTest(map[string]any{"a": text})},
			[]any{map[string]any{"a": "old"}}, nil, []any{map[string]any{"a": "new"}}, []any{map[string]any{"a": "new"}}, []any{},
		},
	} {
		field := secretFieldForTest(test.field)
		locked, required := secretFieldForTest(test.field), objectForTest(map[string]any{"f": field})
		mustAs[map[string]any](locked["x-formgen"])["readonly"] = true
		required["required"] = []any{"f"}
		for situation, step := range map[string]struct {
			field  map[string]any
			show   bool
			sent   map[string]any
			want   any
			stored any
		}{
			"untouched":                 {field: field, sent: map[string]any{"f": test.untouched, "f__hidden": "true"}, want: test.stored},
			"untouched without a mark":  {field: field, sent: map[string]any{"f": test.untouched}, want: test.stored},
			"not sent at all":           {field: field, sent: map[string]any{"f__hidden": "true"}, want: test.stored},
			"new value":                 {field: field, sent: map[string]any{"f": test.typed, "f__hidden": "true"}, want: test.new},
			"removed":                   {field: field, sent: map[string]any{"f": test.untouched, "f__hidden": "true", "f__clear": "true"}, want: test.without},
			"new value instead":         {field: field, sent: map[string]any{"f": test.typed, "f__hidden": "true", "f__clear": "true"}, want: test.new},
			"locked":                    {field: locked, sent: map[string]any{"f": test.typed, "f__hidden": "true", "f__clear": "true"}, want: test.stored},
			"shown since it was opened": {field: field, show: true, sent: map[string]any{"f": test.untouched, "f__hidden": "true"}, want: test.stored},
		} {
			for place, schema := range map[string]map[string]any{"entry": step.field, "object": step.field} {
				t.Run(name+"/"+situation+"/"+place, func(t *testing.T) {
					stored, sent, properties := map[string]any{"f": test.stored}, step.sent, map[string]any{"f": schema}
					if place == "object" {
						stored, sent, properties = map[string]any{"o": stored}, map[string]any{"o": sent}, map[string]any{"o": objectForTest(properties)}
					}
					before := jsonTextForTest(t, stored)
					got, changed := newEntryFormForTest(step.show, properties).save(t, stored, sent)
					if place == "object" {
						got = extractMap(got["o"])
					}
					want := map[string]any{"f": step.want}
					if place == "object" && step.want == nil {
						want = map[string]any{} // The CMS refuses null there.
					}
					if jsonTextForTest(t, got) != jsonTextForTest(t, want) || changed != nil {
						t.Errorf("expected %s, got %s and changed rows %q", jsonTextForTest(t, want), jsonTextForTest(t, got), changed)
					}
					if after := jsonTextForTest(t, stored); after != before {
						t.Errorf("expected the stored entry to stay %s, got %s", before, after)
					}
				})
			}
		}
		t.Run(name+"/required", func(t *testing.T) {
			got, _ := newEntryFormForTest(false, map[string]any{"o": required}).save(t, map[string]any{"o": map[string]any{"f": test.stored}}, map[string]any{"o": map[string]any{"f": test.untouched, "f__clear": "true"}})
			if want := map[string]any{"o": map[string]any{"f": test.stored}}; jsonTextForTest(t, got) != jsonTextForTest(t, want) {
				t.Errorf("expected nobody to remove a required value, got %s", jsonTextForTest(t, got))
			}
		})
	}
}

// Browsers change texts, and inputs cannot show all of them. That is no reason to
// store something else.
func TestFormsStoreAgainWhatTheyHaveShown(t *testing.T) {
	format := func(name string) map[string]any { return map[string]any{"type": "string", "format": name} }
	text, lines := map[string]any{"type": "string"}, map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "textarea"}}
	for name, test := range map[string]struct {
		field        map[string]any
		stored, sent any
		want         any
	}{
		"line ends":                 {lines, "a\n\nb\n", "a\r\n\r\nb\r\n", "a\n\nb\n"},
		"own line ends":             {lines, "a\r\nb\rc", "a\r\nb\r\nc", "a\r\nb\rc"},
		"new text with its ends":    {lines, "a\nb", "a\r\nb\r\nc", "a\nb\nc"},
		"lines in one":              {text, "a\nb", "ab", "a\nb"},
		"address with spaces":       {format("email"), " ada@example.com ", "ada@example.com", " ada@example.com "},
		"object in a text":          {text, map[string]any{"a": "b"}, `{"a":"b"}`, map[string]any{"a": "b"}},
		"changed object in a text":  {text, map[string]any{"a": "b"}, `{"a":"c"}`, map[string]any{"a": "c"}},
		"object that became a text": {text, map[string]any{"a": "b"}, "plain", "plain"},
		"time zone":                 {format("date-time"), "2026-12-31T23:30:15+02:00", "2026-12-31T23:30:15", "2026-12-31T23:30:15+02:00"},
		"other time in the zone":    {format("date-time"), "2026-12-31T23:30:15+02:00", "2026-12-31T08:15", "2026-12-31T08:15:00+02:00"},
		"date with a time":          {format("date"), "2026-12-31T10:00:00Z", "2027-01-02", "2027-01-02T10:00:00Z"},
		"time of a date":            {format("time"), "10:20:30Z", "11:00", "11:00:00Z"},
		"date without a time":       {format("date"), "2026-12-31", "2027-01-02", "2027-01-02"},
		"no date at all":            {format("date"), "soon", "", "soon"},
		"new date for it":           {format("date"), "soon", "2027-01-02", "2027-01-02"},
		"removed date":              {format("date"), "2026-12-31", "", nil},
		"no value":                  {text, nil, "", nil},
		"order of choices": {
			map[string]any{"type": "array", "enum": []any{1, 2, 3}, "items": map[string]any{"type": "integer"}, "x-formgen": map[string]any{"widget": "chips"}},
			[]any{3.0, 1.0}, []any{1.0, 2.0, 3.0}, []any{3.0, 1.0, 2.0},
		},
		"texts that moved": {
			map[string]any{"type": "array", "items": text},
			[]any{"a\nb", map[string]any{"c": 1}, "d"}, []any{"d", "ab", "new", `{"c":1}`}, []any{"d", "a\nb", "new", map[string]any{"c": 1}},
		},
		// Decoded JSON has 9007199254740992 for both 9007199254740992 and 9007199254740993.
		"long numbers in JSON": {
			map[string]any{"type": "object"},
			map[string]any{"id": int64(9007199254740993), "ids": []any{json.Number("9007199254740993")}, "count": 5, "text": "9007199254740993"},
			map[string]any{"id": 9007199254740992.0, "ids": []any{9007199254740992.0, 1.0}, "count": 6.0, "text": 9007199254740992.0},
			map[string]any{"id": 9007199254740993, "ids": []any{9007199254740993, 1}, "count": 6, "text": 9007199254740992},
		},
		"long numbers in rows of JSON": {
			map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			[]any{map[string]any{"id": int64(9007199254740993)}}, []any{map[string]any{"id": 9007199254740992.0}, map[string]any{"id": 9007199254740992.0}},
			[]any{map[string]any{"id": 9007199254740993}, map[string]any{"id": 9007199254740992}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := newEntryFormForTest(false, map[string]any{"f": test.field}).save(t, map[string]any{"f": test.stored}, map[string]any{"f": test.sent})
			if jsonTextForTest(t, got) != jsonTextForTest(t, map[string]any{"f": test.want}) {
				t.Errorf("expected %s, got %s", jsonTextForTest(t, test.want), jsonTextForTest(t, got["f"]))
			}
		})
	}
}

// A field that is not stored yet does not become an empty one just because its form
// has a control for it.
func TestFormsAddNoEmptyValues(t *testing.T) {
	text := map[string]any{"type": "string"}
	fields := map[string]any{
		"text": text, "box": map[string]any{"type": "boolean"}, "json": map[string]any{"type": "object"}, "texts": map[string]any{"type": "array", "items": text},
		"object": objectForTest(map[string]any{"a": text, "b": objectForTest(map[string]any{"c": text})}), "default": map[string]any{"type": "string", "default": "a"},
	}
	sent := map[string]any{"text": "", "box": false, "json": map[string]any{}, "texts": []any{}, "object": map[string]any{"a": "", "b": map[string]any{"c": ""}}, "default": ""}
	form := newEntryFormForTest(false, fields)
	for name, test := range map[string]struct{ stored, want map[string]any }{
		"stored entry": {map[string]any{"id": "1", "json": nil}, map[string]any{"json": nil, "default": ""}},
		"new entry":    {nil, sent},
	} {
		t.Run(name, func(t *testing.T) {
			if got, _ := form.save(t, test.stored, maps.Clone(sent)); !reflect.DeepEqual(got, test.want) {
				t.Errorf("expected %s, got %s", jsonTextForTest(t, test.want), jsonTextForTest(t, got))
			}
		})
	}
}

func TestFormsKeepKeysThatNoFieldDescribes(t *testing.T) {
	fields := map[string]any{"a": map[string]any{"type": "string"}}
	closed := objectForTest(fields)
	closed["additionalProperties"] = false
	stored := map[string]any{"a": "A", "other": "keep me"}
	for name, test := range map[string]struct {
		field        map[string]any
		stored, sent any
		want         any
	}{
		"object":        {objectForTest(fields), stored, map[string]any{"a": "B"}, map[string]any{"a": "B", "other": "keep me"}},
		"closed object": {closed, stored, map[string]any{"a": "B"}, map[string]any{"a": "B"}},
		"closed object that can be null": {
			map[string]any{"anyOf": []any{closed, map[string]any{"type": "null"}}}, stored, map[string]any{"a": "B"}, map[string]any{"a": "B"},
		},
		"object as JSON": {map[string]any{"type": "object"}, stored, map[string]any{"a": "B"}, map[string]any{"a": "B"}},
		"new object":     {objectForTest(fields), nil, map[string]any{"a": "B"}, map[string]any{"a": "B"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := newEntryFormForTest(false, map[string]any{"f": test.field}).save(t, map[string]any{"f": test.stored}, map[string]any{"f": test.sent})
			if jsonTextForTest(t, got["f"]) != jsonTextForTest(t, test.want) {
				t.Errorf("expected %s, got %s", jsonTextForTest(t, test.want), jsonTextForTest(t, got["f"]))
			}
		})
	}
}

// Each row keeps its own secrets and keys, wherever it is when the form is saved.
func TestFormsPairRowsWithTheirStoredOnes(t *testing.T) {
	row := func(name, number string) map[string]any {
		return map[string]any{"name": name, "pin": secretForTest + number, "legacy": number}
	}
	shown := func(sent map[string]any, i int) map[string]any {
		return mustAs[map[string]any](mustAs[[]any](sent["rows"])[i])
	}
	for name, test := range map[string]struct {
		stored []any
		// meanwhile is what somebody else stores before this form is saved.
		meanwhile []any
		change    func(sent map[string]any)
		want      []any
		changed   []string
	}{
		"untouched": {stored: []any{row("a", "1"), row("b", "2")}, change: func(map[string]any) {}, want: []any{row("a", "1"), row("b", "2")}},
		"moved": {stored: []any{row("a", "1"), row("b", "2")}, change: func(sent map[string]any) {
			sent["rows"] = []any{shown(sent, 1), nil, shown(sent, 0)}
		}, want: []any{row("b", "2"), row("a", "1")}},
		"removed": {stored: []any{row("a", "1"), row("b", "2")}, change: func(sent map[string]any) {
			sent["rows"] = []any{nil, shown(sent, 1)}
		}, want: []any{row("b", "2")}},
		"all removed": {stored: []any{row("a", "1")}, change: func(sent map[string]any) { delete(sent, "rows") }, want: []any{}},
		"changed":     {stored: []any{row("a", "1")}, change: func(sent map[string]any) { shown(sent, 0)["name"] = "c" }, want: []any{row("c", "1")}},
		"same in all": {stored: []any{row("a", "1"), row("a", "2")}, change: func(sent map[string]any) { sent["rows"] = []any{shown(sent, 1)} }, want: []any{row("a", "2")}},
		"added": {stored: []any{row("a", "1")}, change: func(sent map[string]any) {
			sent["rows"] = append(mustAs[[]any](sent["rows"]), map[string]any{"name": "a", "pin": ""})
		}, want: []any{row("a", "1"), map[string]any{"name": "a", "pin": ""}}},
		"others added in between": {
			stored: []any{row("a", "1")}, meanwhile: []any{row("x", "9"), row("a", "1")}, change: func(map[string]any) {}, want: []any{row("a", "1")},
		},
		"changed in between": {
			stored: []any{row("a", "1"), row("b", "2")}, meanwhile: []any{row("a", "1"), row("x", "2")}, change: func(map[string]any) {}, changed: []string{"Rows › 2"},
		},
		"other secret in between": {
			stored: []any{row("a", "1")}, meanwhile: []any{row("a", "2")}, change: func(map[string]any) {}, want: []any{row("a", "2")},
		},
		"changed in between, with an ID": {
			stored:    []any{map[string]any{"id": "7", "name": "a", "pin": secretForTest}},
			meanwhile: []any{map[string]any{"id": "7", "name": "x", "pin": secretForTest + "2"}},
			change:    func(map[string]any) {}, want: []any{map[string]any{"id": "7", "name": "a", "pin": secretForTest + "2"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			properties := map[string]any{"name": map[string]any{"type": "string"}, "pin": map[string]any{"type": "string", "format": "password"}}
			if strings.HasSuffix(name, "an ID") {
				properties["id"] = map[string]any{"type": "string"}
			}
			form := newEntryFormForTest(false, map[string]any{"rows": map[string]any{"type": "array", "items": objectForTest(properties)}})
			stored := map[string]any{"rows": test.stored}
			html := form.open(t, stored, nil)
			if strings.Contains(html, secretForTest) || strings.Contains(html, "legacy") {
				t.Fatalf("expected no secrets or unknown keys in the form, got %s", html)
			}
			sent := sentForTest(t, html)
			test.change(sent)
			if test.meanwhile != nil {
				stored["rows"] = test.meanwhile
			}
			got, changed := form.save(t, stored, sent)
			if !slices.Equal(changed, test.changed) {
				t.Errorf("expected the changed rows %q, got %q", test.changed, changed)
			}
			if test.changed == nil && jsonTextForTest(t, got["rows"]) != jsonTextForTest(t, test.want) {
				t.Errorf("expected %s, got %s", jsonTextForTest(t, test.want), jsonTextForTest(t, got["rows"]))
			}
		})
	}
}

// The form that comes back after a save that was refused prints no secret that
// somebody has just entered, but says that it got lost.
func TestRefusedFormsPrintNoNewSecrets(t *testing.T) {
	secret := map[string]any{"type": "string", "format": "password"}
	rows := map[string]any{"type": "array", "items": objectForTest(map[string]any{"name": map[string]any{"type": "string"}, "pin": secret})}
	form := newEntryFormForTest(false, map[string]any{"title": map[string]any{"type": "string"}, "kept": secret, "new": secret, "first": secret, "gone": secret, "rows": rows})
	stored := map[string]any{"title": "Before", "kept": secretForTest, "new": secretForTest, "gone": secretForTest, "rows": []any{map[string]any{"name": "a", "pin": secretForTest}}}
	sent := sentForTest(t, form.open(t, stored, nil))
	sent["title"], sent["new"], sent["first"], sent["gone__clear"] = "After", secretForTest+"2", secretForTest+"3", "true"
	sent["rows"] = append(mustAs[[]any](sent["rows"]), map[string]any{"name": "b", "pin": secretForTest + "4"})
	record, _, err := form.admin.CompleteEntryForm(context.Background(), form.panel, form.schema, nil, stored, sent, func(string) {})
	if err != nil {
		t.Fatalf("complete form: %v", err)
	}
	html := form.open(t, stored, record)
	if strings.Contains(html, secretForTest) {
		t.Errorf("expected no secrets in the form, got %s", html)
	}
	texts := newStoredValueTexts(nil, "")
	for name, want := range map[string]string{"kept": texts.Stored, "new": texts.StoredAgain, "first": texts.Again, "gone": texts.Stored, "rows-0-pin": texts.Stored, "rows-1-pin": texts.Again} {
		if _, after, _ := strings.Cut(html, `id="fg-`+name+`-stored"`); !strings.HasPrefix(after[strings.Index(after, ">")+1:], want+"<") {
			t.Errorf("expected %s to say %q, got %.200s", name, want, after)
		}
	}

	// Sending it again does what the first try should have done, but for the secrets.
	got, changed := form.save(t, stored, sentForTest(t, html))
	want := map[string]any{
		"title": "After", "kept": secretForTest, "new": secretForTest, "gone": "",
		"rows": []any{map[string]any{"name": "a", "pin": secretForTest}, map[string]any{"name": "b", "pin": ""}},
	}
	if jsonTextForTest(t, got) != jsonTextForTest(t, want) || changed != nil {
		t.Errorf("expected %s, got %s and changed rows %q", jsonTextForTest(t, want), jsonTextForTest(t, got), changed)
	}
}

// The editor of blocks sends its blocks back as JSON. It says there which secrets
// it did not show, and which of them somebody wants to remove.
func TestFormsCompleteTheirBlocks(t *testing.T) {
	text, secret := map[string]any{"type": "string"}, map[string]any{"type": "string", "format": "password"}
	block := func(kind string, closed bool, properties map[string]any) map[string]any {
		properties["_type"] = map[string]any{"type": "string", "const": kind}
		out := objectForTest(properties)
		if closed {
			out["additionalProperties"] = false
		}
		return out
	}
	card := block("card", false, map[string]any{"title": text, "pin": secret, "must": secret, "login": objectForTest(map[string]any{"user": text, "pass": secret})})
	card["required"] = []any{"must"}
	form := newEntryFormForTest(false, map[string]any{"blocks": map[string]any{
		"type": "array", "x-formgen": map[string]any{"widget": "block"},
		"items": map[string]any{"oneOf": []any{card, block("plain", true, map[string]any{"title": text})}},
	}})
	stored := []any{
		map[string]any{"_type": "card", "title": "A", "pin": secretForTest + "1", "must": secretForTest, "login": map[string]any{"user": "ada", "pass": secretForTest}, "old": "keep me", "_cms": map[string]any{"position": 0}},
		map[string]any{"_type": "plain", "title": "B", "old": "B", "_cms": map[string]any{"position": 1}},
		map[string]any{"_type": "gone", "text": secretForTest, "_cms": map[string]any{"position": 2}},
	}
	at := func(block any, position int, changes map[string]any) any {
		out := maps.Clone(mustAs[map[string]any](block))
		out["_cms"] = map[string]any{"position": position}
		maps.Copy(out, changes)
		return out
	}
	plain := map[string]any{"_type": "plain", "title": "B", "_cms": map[string]any{"position": 1}}
	sent := func(blocks []any, i int) map[string]any { return mustAs[map[string]any](blocks[i]) }
	for name, test := range map[string]struct {
		change  func(blocks []any) []any
		want    []any
		changed []string
	}{
		"untouched": {func(blocks []any) []any { return blocks }, []any{stored[0], plain, stored[2]}, nil},
		"moved": {func(blocks []any) []any { return []any{blocks[2], blocks[0], blocks[1]} }, []any{
			at(stored[2], 0, nil), at(stored[0], 1, nil), at(plain, 2, nil),
		}, nil},
		"removed":      {func(blocks []any) []any { return blocks[2:] }, []any{at(stored[2], 0, nil)}, nil},
		"new secret":   {func(blocks []any) []any { sent(blocks, 0)["pin"] = "new"; return blocks[:1] }, []any{at(stored[0], 0, map[string]any{"pin": "new"})}, nil},
		"empty secret": {func(blocks []any) []any { sent(blocks, 0)["pin"] = ""; return blocks[:1] }, stored[:1], nil},
		"removed secrets": {func(blocks []any) []any {
			mustAs[map[string]any](sent(blocks, 0)[entryHiddenKey])["removed"] = []any{"pin", "must"}
			return blocks[:1]
		}, []any{at(stored[0], 0, map[string]any{"pin": ""})}, nil},
		"new block": {
			func([]any) []any { return []any{map[string]any{"_type": "card", "title": "New"}} },
			[]any{map[string]any{"_type": "card", "title": "New", "must": ""}}, nil,
		},
		// An old script in the cache of a browser drops what it does not know.
		"without marks": {func(blocks []any) []any {
			delete(sent(blocks, 0), entryHiddenKey)
			sent(blocks, 0)["pin"] = ""
			return blocks[:1]
		}, nil, []string{"Blocks › 1. Card"}},
	} {
		t.Run(name, func(t *testing.T) {
			entry := map[string]any{"blocks": stored}
			html := form.open(t, entry, nil)
			if strings.Contains(html, secretForTest) {
				t.Fatalf("expected no secrets in the form, got %s", html)
			}
			var blocks []any
			if err := json.Unmarshal([]byte(submittedByForm(t, html).Get("blocks")), &blocks); err != nil {
				t.Fatalf("read blocks: %v", err)
			}
			got, changed := form.save(t, entry, map[string]any{"blocks": test.change(blocks)})
			if !slices.Equal(changed, test.changed) {
				t.Errorf("expected the changed blocks %q, got %q", test.changed, changed)
			}
			if test.changed == nil && jsonTextForTest(t, got["blocks"]) != jsonTextForTest(t, test.want) {
				t.Errorf("expected %s, got %s", jsonTextForTest(t, test.want), jsonTextForTest(t, got["blocks"]))
			}
		})
	}
}

// The editor of blocks sends whatever somebody types as text.
func TestFormsReadTheNumbersOfTheirBlocks(t *testing.T) {
	whole, number := map[string]any{"type": "integer"}, map[string]any{"type": "number"}
	list := func(items map[string]any) map[string]any { return map[string]any{"type": "array", "items": items} }
	properties := map[string]any{
		"columns": whole, "price": number, "pin": secretFieldForTest(whole), "size": map[string]any{"type": "integer", "enum": []any{1, 2}},
		"points": list(number), "layout": objectForTest(map[string]any{"width": number}), "rows": list(objectForTest(map[string]any{"count": whole})),
		"zip": map[string]any{"type": "string", "x-formgen": map[string]any{"inputType": "number"}}, "title": map[string]any{"type": "string"},
	}
	inline := maps.Clone(properties)
	inline["_type"] = map[string]any{"type": "string", "const": "card"}
	form := newEntryFormForTest(false, map[string]any{
		"blocks":  map[string]any{"type": "array", "x-formgen": map[string]any{"widget": "block"}, "items": map[string]any{"oneOf": []any{objectForTest(inline)}}},
		"library": map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "x-formgen": map[string]any{"component.name": "block-library-picker"}},
	})
	content := NewInMemoryContentService()
	if _, err := content.CreateBlockDefinition(context.Background(), CMSBlockDefinition{ID: "card", Slug: "card", Type: "card", Status: "active", Schema: objectForTest(properties)}); err != nil {
		t.Fatalf("create block: %v", err)
	}
	form.admin.contentSvc = content
	stored := map[string]any{"_type": "card", "columns": 3.0, "price": 1.25, "pin": 1234.0, "title": "15"}
	for name, test := range map[string]struct{ sent, want map[string]any }{
		"untouched": {nil, nil},
		"typed":     {map[string]any{"columns": "15", "price": "1.50", "pin": "42", "size": "2"}, map[string]any{"columns": 15.0, "price": 1.5, "pin": 42.0, "size": 2.0}},
		"emptied":   {map[string]any{"columns": "", "price": " ", "size": "", "pin": ""}, map[string]any{"columns": nil, "price": nil}},
		"inside": {
			map[string]any{"points": []any{"1", "", 2.5, "3"}, "layout": map[string]any{"width": "9"}, "rows": []any{map[string]any{"count": "7"}, map[string]any{"count": ""}}},
			map[string]any{"points": []any{1.0, 2.5, 3.0}, "layout": map[string]any{"width": 9.0}, "rows": []any{map[string]any{"count": 7.0}, map[string]any{}}},
		},
		"removed secret": {map[string]any{entryHiddenKey: map[string]any{"removed": []any{"pin"}}}, map[string]any{"pin": nil}},
		"no numbers":     {map[string]any{"columns": "9007199254740993", "price": "about 5", "zip": "0123"}, map[string]any{"columns": "9007199254740993", "price": "about 5", "zip": "0123"}},
	} {
		for _, field := range []string{"blocks", "library"} {
			t.Run(name+" "+field, func(t *testing.T) {
				entry := map[string]any{field: []any{stored}}
				var blocks []any
				if err := json.Unmarshal([]byte(submittedByForm(t, form.open(t, entry, nil)).Get(field)), &blocks); err != nil {
					t.Fatalf("read blocks: %v", err)
				}
				block := mustAs[map[string]any](blocks[0])
				note := mustAs[map[string]any](block[entryHiddenKey])
				maps.Copy(note, extractMap(test.sent[entryHiddenKey]))
				maps.Copy(block, test.sent)
				block[entryHiddenKey] = note
				want := maps.Clone(stored)
				maps.Copy(want, test.want)
				maps.DeleteFunc(want, func(_ string, value any) bool { return value == nil })
				got, changed := form.save(t, entry, map[string]any{field: blocks})
				if len(changed) > 0 || !reflect.DeepEqual(got[field], []any{want}) {
					t.Errorf("expected %#v, got %#v, changed by others: %v", want, got[field], changed)
				}
			})
		}
	}
}

// The CMS refuses text where a block definition has a number.
func TestTheCMSTakesTheNumbersOfBlocks(t *testing.T) {
	module, err := cms.New(cms.DefaultConfig())
	if err != nil {
		t.Fatalf("new cms module: %v", err)
	}
	container := NewGoCMSContainerAdapter(module)
	ctx, content, text := t.Context(), container.ContentService(), map[string]any{"type": "string"}
	card := objectForTest(map[string]any{"title": text, "columns": map[string]any{"type": "integer"}, "price": map[string]any{"type": "number"}})
	if _, err = content.CreateBlockDefinition(ctx, CMSBlockDefinition{ID: "card", Name: "Card", Slug: "card", Type: "card", Status: "active", Schema: card}); err != nil {
		t.Fatalf("create block: %v", err)
	}
	form := newEntryFormForTest(false, map[string]any{
		"title":  text,
		"blocks": map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "x-formgen": map[string]any{"component.name": "block-library-picker"}},
	})
	form.admin.contentSvc = content
	kind, err := container.ContentTypeService().CreateContentType(ctx, CMSContentType{Name: "Page", Slug: "page", Status: "active", Schema: form.schema})
	if err != nil {
		t.Fatalf("create content type: %v", err)
	}
	pages := NewCMSContentTypeEntryRepository(content, *kind)
	block := func(more map[string]any) map[string]any {
		block := map[string]any{"_type": "card", "title": "A"}
		maps.Copy(block, more)
		return block
	}
	page, err := pages.Create(ctx, map[string]any{"title": "T", "slug": "t", "locale": "en", "status": "draft", "blocks": []any{block(map[string]any{"columns": 3, "price": 2.5}), block(nil)}})
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	id, typed := toString(page["id"]), map[string]any{"blocks": []any{block(map[string]any{"columns": "15", "price": ""}), block(map[string]any{"price": "1.50"})}}
	if _, err = pages.Update(ctx, id, typed); err == nil {
		t.Error("expected the CMS to refuse text, which makes this test useful")
	}
	saved, _ := form.save(t, page, typed)
	if _, err = pages.Update(ctx, id, map[string]any{"blocks": saved["blocks"]}); err != nil {
		t.Fatalf("update page: %v", err)
	}
	if page, err = pages.Get(ctx, id); err != nil {
		t.Fatalf("get page: %v", err)
	}
	if got, want := jsonLine(page["blocks"]), jsonLine([]any{block(map[string]any{"columns": 15}), block(map[string]any{"price": 1.5})}); got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}

// A list of plain objects opens with an empty one. That is no new value.
func TestFormsKeepHiddenListsOfObjects(t *testing.T) {
	object := map[string]any{"type": "object"}
	stored := map[string]any{"value": []any{map[string]any{"key": secretForTest}}}
	for name, list := range map[string]map[string]any{
		"sensitive list":    secretFieldForTest(map[string]any{"type": "array", "items": object}),
		"sensitive entries": {"type": "array", "items": secretFieldForTest(object)},
	} {
		form := newEntryFormForTest(false, map[string]any{"value": list})
		html := form.open(t, stored, nil)
		if strings.Contains(html, secretForTest) {
			t.Errorf("%s: expected no secrets in the form, got %s", name, html)
		}
		for change, want := range map[string]any{`{}`: stored["value"], `{"key":"new"}`: []any{`{"key":"new"}`}} {
			sent := sentForTest(t, html)
			if rows := formgenRows(sent["value"]); len(rows) != 1 || rows[0] != "{}" {
				t.Fatalf("%s: expected one empty object in the form, got %v", name, sent)
			}
			sent["value"] = []any{change}
			if saved, _ := form.save(t, stored, sent); jsonTextForTest(t, saved["value"]) != jsonTextForTest(t, want) {
				t.Errorf("%s: expected %s after sending %s, got %s", name, jsonTextForTest(t, want), change, jsonTextForTest(t, saved["value"]))
			}
		}
		sent := sentForTest(t, html)
		sent["value"+entryValueRemoved] = "true"
		if saved, _ := form.save(t, stored, sent); len(formgenRows(saved["value"])) > 0 {
			t.Errorf("%s: expected no value after removing it, got %s", name, jsonTextForTest(t, saved["value"]))
		}
	}
}

// The CMS refuses an empty text for a number, a date, a menu or a text with a rule,
// and so the whole entry. In objects and rows, it refuses null as well.
func TestTheCMSTakesEmptiedFields(t *testing.T) {
	module, err := cms.New(cms.DefaultConfig())
	if err != nil {
		t.Fatalf("new cms module: %v", err)
	}
	container, ctx := NewGoCMSContainerAdapter(module), t.Context()
	text, whole := map[string]any{"type": "string"}, map[string]any{"type": "integer"}
	format := func(name string) map[string]any { return map[string]any{"type": "string", "format": name} }
	properties, filled, left := map[string]any{}, map[string]any{}, map[string]any{}
	for name, field := range map[string]struct {
		schema map[string]any
		value  any
		left   any // What the emptied field stores, if anything.
	}{
		"text":         {text, "a", ""},
		"date":         {format("date"), "2026-12-31", nil},
		"time":         {format("date-time"), "2026-12-31T10:00:00Z", nil},
		"address":      {format("uri"), "https://example.org", nil},
		"path":         {format("uri-reference"), "/a", ""},
		"other_format": {format("color"), "red", ""},
		"author":       {map[string]any{"type": "string", "x-relationships": map[string]any{"type": "belongsTo", "target": "authors"}}, "a", nil},
		"length":       {map[string]any{"type": "string", "minLength": 3}, "abcd", nil},
		"no_length":    {map[string]any{"type": "string", "minLength": 0}, "abcd", ""},
		"pattern":      {map[string]any{"type": "string", "pattern": "^a"}, "abc", nil},
		"free_pattern": {map[string]any{"type": "string", "pattern": "^a*$"}, "aaa", ""},
		"number":       {map[string]any{"type": "number"}, 1.5, nil},
		"whole":        {whole, 2, nil},
		"menu":         {map[string]any{"type": "string", "enum": []any{"red", "green"}}, "red", nil},
		"free_menu":    {map[string]any{"type": "string", "enum": []any{"", "red"}}, "red", ""},
		"number_menu":  {map[string]any{"type": "integer", "enum": []any{1, 2}}, 2, nil},
		"json":         {map[string]any{"type": "object"}, map[string]any{"a": 1}, map[string]any{}},
		"numbers":      {map[string]any{"type": "array", "items": whole}, []any{1}, []any{}},
		"secret":       {secretFieldForTest(whole), 1234, nil},
	} {
		properties[name], filled[name] = field.schema, field.value
		if field.left != nil {
			left[name] = field.left
		}
	}
	everywhere := func(fields map[string]any, more map[string]any) map[string]any {
		block := maps.Clone(fields)
		block["_type"] = "card"
		out := map[string]any{"part": maps.Clone(fields), "rows": []any{maps.Clone(fields)}, "blocks": []any{block}}
		maps.Copy(out, fields)
		maps.Copy(out, more)
		return out
	}
	if _, err = container.ContentService().CreateBlockDefinition(ctx, CMSBlockDefinition{ID: "card", Name: "Card", Slug: "card", Type: "card", Status: "active", Schema: objectForTest(properties)}); err != nil {
		t.Fatalf("create block: %v", err)
	}
	card := maps.Clone(properties)
	card["_type"] = map[string]any{"const": "card"}
	form := newEntryFormForTest(false, everywhere(properties, map[string]any{
		"title": text, "part": objectForTest(properties), "rows": map[string]any{"type": "array", "items": objectForTest(properties)},
		"blocks": map[string]any{"type": "array", "items": map[string]any{"oneOf": []any{objectForTest(card)}}, "x-formgen": map[string]any{"widget": "block"}},
	}))
	kind, err := container.ContentTypeService().CreateContentType(ctx, CMSContentType{Name: "Page", Slug: "page", Status: "active", Schema: form.schema})
	if err != nil {
		t.Fatalf("create content type: %v", err)
	}
	pages := NewCMSContentTypeEntryRepository(container.ContentService(), *kind)
	stored, err := pages.Create(ctx, everywhere(filled, map[string]any{"title": "Stored", "slug": "stored", "locale": "en", "status": "draft"}))
	if err != nil {
		t.Fatalf("create page: %v", err)
	}
	save := func(entry map[string]any) map[string]any {
		sent, block := sentForTest(t, form.open(t, entry, nil)), map[string]any{"_type": "card", entryHiddenKey: map[string]any{}}
		if entry == nil {
			sent["rows"] = []any{map[string]any{}}
		} else if err := json.Unmarshal([]byte(toString(sent["blocks"])), &[]any{&block}); err != nil {
			t.Fatalf("read blocks: %v", err)
		}
		sent["blocks"] = []any{block}
		for _, fields := range []any{sent, sent["part"], mustAs[[]any](sent["rows"])[0], block} {
			fields := mustAs[map[string]any](fields)
			for name := range properties {
				fields[name] = ""
			}
			fields["numbers"], fields["secret"+entryValueRemoved] = []any{""}, "true"
		}
		delete(block, "secret"+entryValueRemoved)
		mustAs[map[string]any](block[entryHiddenKey])["removed"] = []any{"secret"}
		record, changed := form.save(t, entry, sent)
		if len(changed) > 0 {
			t.Errorf("expected every row to find its stored one, got %v", changed)
		}
		return record
	}
	for name, try := range map[string]func() (map[string]any, error){
		"new entry": func() (map[string]any, error) {
			record := save(nil)
			maps.Copy(record, map[string]any{"title": "New", "slug": "new", "locale": "en", "status": "draft"})
			return pages.Create(ctx, record)
		},
		"stored entry": func() (map[string]any, error) { return pages.Update(ctx, toString(stored["id"]), save(stored)) },
	} {
		t.Run(name, func(t *testing.T) {
			saved, err := try()
			if err != nil {
				t.Fatalf("save page: %v", err)
			}
			page, err := pages.Get(ctx, toString(saved["id"]))
			if err != nil {
				t.Fatalf("get page: %v", err)
			}
			row, block := formgenRows(page["rows"])[0], formgenRows(page["blocks"])[0]
			for place, fields := range map[string]any{"entry": page, "object": page["part"], "row": row, "block": block} {
				got := maps.Clone(mustAs[map[string]any](fields))
				maps.DeleteFunc(got, func(name string, _ any) bool { return properties[name] == nil })
				if jsonTextForTest(t, got) != jsonTextForTest(t, left) {
					t.Errorf("expected %s in the %s, got %s", jsonTextForTest(t, left), place, jsonTextForTest(t, got))
				}
			}
		})
	}
}

// The schema of a form is not the only one that can call a field secret.
func TestFormsKnowTheSecretsOfEveryDefinition(t *testing.T) {
	text := map[string]any{"type": "string"}
	hint := func(name string, value any) map[string]any {
		return map[string]any{"type": "string", "x-formgen": map[string]any{name: value}}
	}
	for name, test := range map[string]struct {
		field, uiSchema map[string]any
		contentType     *CMSContentType
		panel           []Field
		visible         bool
	}{
		"nothing":               {field: text, visible: true},
		"no panel":              {field: map[string]any{"type": "string", "format": "password"}},
		"format":                {field: map[string]any{"type": "string", "format": "password"}},
		"mark":                  {field: hint("sensitive", true)},
		"mark as a text":        {field: hint("secret", "true")},
		"mark in its own key":   {field: map[string]any{"type": "string", "x-formgen.sensitive": true}},
		"no secret":             {field: hint("sensitive", false), visible: true},
		"input":                 {field: hint("inputType", "password")},
		"widget":                {field: hint("widget", "password")},
		"widget of panels":      {field: map[string]any{"type": "string", "x-formgen:widget": "password"}},
		"display hints":         {field: text, uiSchema: map[string]any{"overrides": []any{map[string]any{"path": "/properties/f", "x-formgen": map[string]any{"sensitive": true}}}}},
		"display hints by name": {field: text, uiSchema: map[string]any{"fields": map[string]any{"f": map[string]any{"x-formgen": map[string]any{"sensitive": true}}}}},
		"panel":                 {field: text, panel: []Field{{Name: "f", Label: "F", Type: "password"}}},
		"content type":          {field: text, contentType: &CMSContentType{Schema: objectForTest(map[string]any{"f": hint("sensitive", true)})}},
		"hints of its type":     {field: text, contentType: &CMSContentType{Schema: objectForTest(map[string]any{"f": text}), UISchema: map[string]any{"overrides": []any{map[string]any{"path": "/properties/f", "x-formgen": map[string]any{"sensitive": true}}}}}},
		"named hints of it":     {field: text, contentType: &CMSContentType{Schema: objectForTest(map[string]any{"f": text}), UISchema: map[string]any{"fields": map[string]any{"f": map[string]any{"widget": "password"}}}}},
		"fields of its type":    {field: text, contentType: &CMSContentType{Schema: map[string]any{"fields": []any{map[string]any{"name": "f", "type": "password"}}}}},
		"other field of a type": {field: text, contentType: &CMSContentType{Schema: objectForTest(map[string]any{"g": hint("sensitive", true)})}, visible: true},
	} {
		for _, show := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/show %v", name, show), func(t *testing.T) {
				form := newEntryFormForTest(show, map[string]any{"f": test.field})
				form.uiSchema, form.panel.formFields = test.uiSchema, test.panel
				if form.uiSchema != nil {
					form.uiSchema["$schema"] = "x-ui-overlay/v1"
				}
				if name == "no panel" {
					form.panel = nil
				}
				if test.contentType != nil {
					form.panel.repo = NewCMSContentTypeEntryRepository(nil, *test.contentType)
				}
				html := form.open(t, map[string]any{"f": secretForTest}, nil)
				if strings.Contains(html, secretForTest) != (show || test.visible) {
					t.Errorf("expected the value in the form: %v, got %s", show || test.visible, html)
				}
				got, _ := form.save(t, map[string]any{"f": secretForTest}, sentForTest(t, html))
				if got["f"] != secretForTest {
					t.Errorf("expected the value to stay, got %v", got)
				}
			})
		}
	}
}
