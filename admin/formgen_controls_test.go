package admin

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	"github.com/goliatone/go-formgen/pkg/submission"
)

// Saving an untouched form sends back every text with the lines that it had.
func TestFormTextKeepsItsLines(t *testing.T) {
	text := func(key string, hint any) map[string]any { return map[string]any{"type": "string", key: hint} }
	fields := map[string]map[string]any{
		"several lines": text("x-formgen", map[string]any{"widget": "textarea"}),
		"panel field":   text("x-formgen:widget", "textarea"),
		"code":          text("x-formgen", map[string]any{"widget": "code-editor"}),
		"rich text":     text("x-formgen", map[string]any{"widget": "wysiwyg"}),
		"hidden":        text("x-formgen", map[string]any{"inputType": "hidden"}),
	}
	texts := map[string]string{
		"lines":            "first\nsecond\n\n\n  third\n\tfourth  ",
		"line at the end":  "first\n",
		"blank line first": "\n\nfirst",
		"only a line":      "\n",
		"markup":           "</textarea>\n<b>&amp;</b>\n\"&#10;'",
		"other line ends":  "first\r\nsecond\rthird",
		"private use":      "\uE000\n\uE001",
	}
	for fieldName, field := range fields {
		for textName, stored := range texts {
			t.Run(fieldName+"/"+textName, func(t *testing.T) {
				html := renderFormForTest(t, map[string]any{"type": "object", "properties": map[string]any{
					"f":    field,
					"info": map[string]any{"type": "object", "properties": map[string]any{"f": field}},
					"rows": map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"f": field}}},
				}}, map[string]any{
					"f":    stored,
					"info": map[string]any{"f": stored},
					"rows": []any{map[string]any{"f": stored}},
				})
				want := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(stored)
				sent := submittedByForm(t, html)
				for _, name := range []string{"f", "info.f", "rows[0].f"} {
					if got := sent.Get(name); got != want {
						t.Errorf("expected %s to send %q, got %q", name, want, got)
					}
				}
			})
		}
	}
}

// go-formgen draws only an empty box for rich text. The website editor draws the
// fields of a form without the form itself.
func TestFormsStartTheEditorOfRichText(t *testing.T) {
	text := map[string]any{"type": "string"}
	rich := map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "wysiwyg"}}
	list := func(items, hints map[string]any) map[string]any {
		return map[string]any{"type": "array", "items": items, "x-formgen": hints}
	}
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	for name, test := range map[string]struct {
		field map[string]any
		want  int
	}{
		"own field": {rich, 1},
		"object":    {objectForTest(map[string]any{"a": rich, "b": rich}), 1},
		"rows":      {list(objectForTest(map[string]any{"a": rich}), nil), 1},
		"blocks": {list(map[string]any{"oneOf": []any{
			objectForTest(map[string]any{"_type": map[string]any{"const": "card"}, "a": rich}),
		}}, map[string]any{"widget": "block"}), 1},
		"library": {list(map[string]any{"type": "object"}, map[string]any{"component.name": "block-library-picker"}), 1},
		"text":    {text, 0},
	} {
		for _, mode := range []formgenrender.RenderMode{formgenrender.RenderModeDocument, formgenrender.RenderModeFields} {
			t.Run(fmt.Sprintf("%s/%s", name, mode), func(t *testing.T) {
				schema := objectForTest(map[string]any{"f": test.field})
				schema["$schema"] = "https://json-schema.org/draft/2020-12/schema"
				html, err := validator.RenderForm(t.Context(), schema, SchemaValidationOptions{Slug: "page"}, formgenrender.RenderOptions{RenderMode: mode})
				if err != nil {
					t.Fatalf("render form: %v", err)
				}
				scripts := slices.DeleteFunc(attributesForTest(t, html, "src"), func(script map[string]string) bool {
					return script["src"] != "/admin/assets/dist/formgen/rich_text.js" || script["type"] != "module"
				})
				if len(scripts) != test.want {
					t.Errorf("expected the script %d times, got %v", test.want, attributeValuesForTest(t, html, "src"))
				}
			})
		}
	}
}

func TestPanelTextWithSeveralLinesOpensInTextarea(t *testing.T) {
	for name, test := range map[string]struct {
		field  Field
		schema map[string]any
		want   string
	}{
		"several lines": {Field{Name: "f", Label: "F", Type: "textarea"}, nil, "textarea"},
		"one line":      {Field{Name: "f", Label: "F", Type: "text"}, nil, "input"},
		"own widget": {
			Field{Name: "f", Label: "F", Type: "textarea"},
			map[string]any{"type": "object", "properties": map[string]any{"f": map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "wysiwyg"}}}},
			"wysiwyg",
		},
		"picture": {Field{Name: "f", Label: "F", Type: "media"}, nil, "input"},
	} {
		t.Run(name, func(t *testing.T) {
			panel := &Panel{formFields: []Field{test.field}, formSchema: test.schema}
			html := renderFormForTest(t, panel.Schema().FormSchema, map[string]any{"f": "first\nsecond"})
			if !strings.Contains(html, `data-component="`+test.want+`"`) {
				t.Errorf("expected the control %q, got html: %s", test.want, html)
			}
		})
	}
}

// attributesWithForTest returns the attributes of the element where one has a value.
func attributesWithForTest(t *testing.T, form, name, value string) map[string]string {
	t.Helper()
	for _, attributes := range attributesForTest(t, form, name) {
		if attributes[name] == value {
			return attributes
		}
	}
	return nil
}

// A control that opens empty although there is a value says so, also to people who
// listen to the page, and offers to remove the value.
func TestControlsSayWhatTheyDoNotShow(t *testing.T) {
	text := map[string]any{"type": "string"}
	stored := map[string]any{
		"text": secretForTest, "lines": secretForTest, "json": map[string]any{"key": secretForTest}, "texts": []any{secretForTest, secretForTest}, "box": true, "menu": "high", "date": "soon",
	}
	fields := map[string]any{
		"text": secretFieldForTest(text), "lines": secretFieldForTest(map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "textarea"}}),
		"json": secretFieldForTest(map[string]any{"type": "object"}), "texts": secretFieldForTest(map[string]any{"type": "array", "items": text}),
		"box": secretFieldForTest(map[string]any{"type": "boolean"}), "menu": secretFieldForTest(map[string]any{"type": "string", "enum": []any{"low", "high"}}),
		"date": map[string]any{"type": "string", "format": "date", "title": "Day"},
	}
	form := newEntryFormForTest(false, fields)
	html := form.open(t, stored, nil)
	if strings.Contains(html, secretForTest) || strings.Contains(html, "soon") {
		t.Errorf("expected no stored value in the form, got %s", html)
	}
	for name := range fields {
		note, control := "fg-"+name+"-stored", attributesWithForTest(t, html, "id", "fg-"+name)
		if !slices.Contains(strings.Fields(control["aria-describedby"]), note) {
			t.Errorf("expected %s to be described by its note, got %v", name, control)
		}
		if attributesWithForTest(t, html, "id", note) == nil || attributesWithForTest(t, html, "name", name+"__hidden") == nil {
			t.Errorf("expected a note and a mark for %s", name)
		}
		removal := attributesWithForTest(t, html, "name", name+"__clear")
		if _, checked := removal["checked"]; removal["type"] != "checkbox" || checked || !strings.HasPrefix(removal["aria-label"], "Remove the stored value: ") {
			t.Errorf("expected an open box to remove the value of %s, got %v", name, removal)
		}
	}
	// A browser sends nothing else than the marks, so nobody has to touch these.
	for name, value := range submittedByForm(t, html) {
		if !strings.HasSuffix(name, "__hidden") && strings.Join(value, "") != "" {
			t.Errorf("expected %s to open empty, got %q", name, value)
		}
	}
	if day := attributesWithForTest(t, html, "name", "date__clear"); day["aria-label"] != "Remove the stored value: Day" {
		t.Errorf("expected the box to name its field, got %v", day)
	}

	// There is nothing to say about a field without a value.
	if html = form.open(t, map[string]any{"id": "1"}, nil); strings.Contains(html, "data-stored-value") || strings.Contains(html, "__hidden") {
		t.Errorf("expected no notes without stored values, got %s", html)
	}
	form.admin.translator = menuLocalizationTranslatorStub{map[string]string{"en:formgen.storedValue.stored": "Gespeichert.", "en:formgen.storedValue.remove": "Entfernen"}}
	if html = form.open(t, stored, nil); !strings.Contains(html, ">Gespeichert.<") || !strings.Contains(html, `aria-label="Entfernen: Day"`) {
		t.Errorf("expected the notes in the language of the page, got %s", html)
	}
}

// Nobody can remove a value that has to stay. It counts as filled in.
func TestControlsOfRequiredAndLockedSecrets(t *testing.T) {
	secret := map[string]any{"type": "string", "x-formgen": map[string]any{"sensitive": true}}
	locked := map[string]any{"type": "string", "x-formgen": map[string]any{"sensitive": true, "readonly": true}}
	form := newEntryFormForTest(false, map[string]any{"must": secret, "fixed": locked})
	form.schema["required"] = []any{"must"}
	html := form.open(t, map[string]any{"must": secretForTest, "fixed": secretForTest}, nil)
	if strings.Contains(html, "__clear") {
		t.Errorf("expected no way to remove these values, got %s", html)
	}
	control := attributesWithForTest(t, html, "id", "fg-must")
	if _, required := control["required"]; required || control["data-validation-required"] != "" {
		t.Errorf("expected the stored value to count as filled in, got %v", control)
	}
	if !strings.Contains(html, "A value is stored but not shown.<") {
		t.Errorf("expected the locked field not to ask for a new value, got %s", html)
	}
	if control = attributesWithForTest(t, form.open(t, nil, nil), "id", "fg-must"); control["data-validation-required"] != "true" {
		t.Errorf("expected a new entry to need the value, got %v", control)
	}
}

// Browsers would fill in the password of the person who edits the entry, and the
// next save would store it.
func TestControlsForSecretsRefuseSavedLogins(t *testing.T) {
	text := map[string]any{"type": "string"}
	password, marked := map[string]any{"type": "string", "format": "password"}, secretFieldForTest(text)
	html := newEntryFormForTest(true, map[string]any{
		"plain": text, "password": password, "marked": marked, "login": secretFieldForTest(objectForTest(map[string]any{"user": text, "pass": password})),
	}).open(t, map[string]any{"plain": "a", "password": "b", "marked": "c"}, nil)
	for name, want := range map[string]string{"plain": "", "password": "new-password", "marked": "off", "login.user": "off", "login.pass": "new-password"} {
		if control := attributesWithForTest(t, html, "name", name); control["autocomplete"] != want {
			t.Errorf("expected %s to have the autocomplete value %q, got %v", name, want, control)
		}
	}
}

// A menu shows and sends the stored choice, whatever it is. Otherwise a browser
// takes the first option, and the next save stores that.
func TestMenusSendTheStoredChoice(t *testing.T) {
	number := func(value float64) string { return submission.EncodeEnumControlValue(value) }
	numbers := map[string]any{"type": "number", "enum": []any{1, 2.5, 3}}
	texts := map[string]any{"type": "string", "enum": []any{"low", "high"}}
	required := objectForTest(map[string]any{"f": texts})
	required["required"] = []any{"f"}
	for name, test := range map[string]struct {
		field  map[string]any
		stored any
		want   []string
	}{
		"text":                 {texts, "high", []string{"high"}},
		"number":               {numbers, 2.5, []string{number(2.5)}},
		"whole number":         {numbers, 3, []string{number(3)}},
		"number as a text":     {numbers, "3", []string{number(3)}},
		"number of old forms":  {numbers, number(3), []string{number(3)}},
		"choice of the past":   {texts, "medium", []string{"medium"}},
		"number of the past":   {numbers, 7.0, []string{"7"}}, // Fields for numbers read it as one.
		"no choice":            {texts, nil, []string{""}},
		"no number":            {numbers, nil, []string{""}},
		"several":              {map[string]any{"type": "array", "enum": []any{"a", "b", "c"}, "items": map[string]any{"type": "string"}, "x-formgen": map[string]any{"widget": "chips"}}, []any{"c", "old"}, []string{"old", "c"}},
		"no choice for a must": {required, nil, []string{"low"}},
	} {
		t.Run(name, func(t *testing.T) {
			path, stored := "f", map[string]any{"id": "1", "f": test.stored}
			if name == "no choice for a must" {
				path, stored = "f.f", map[string]any{"id": "1", "f": map[string]any{}}
			}
			html := newEntryFormForTest(false, map[string]any{"f": test.field}).open(t, stored, nil)
			if got := submittedByForm(t, html)[path]; !slices.Equal(got, test.want) {
				t.Errorf("expected the menu to send %q, got %q from %s", test.want, got, html)
			}
		})
	}
	html := newEntryFormForTest(false, map[string]any{"f": texts}).open(t, nil, nil)
	if got := submittedByForm(t, html)["f"]; !slices.Equal(got, []string{"low"}) {
		t.Errorf("expected a new entry to open with the first option, got %q", got)
	}
}

// Browsers show a time only if it is written in one certain way.
func TestInputsShowStoredTimes(t *testing.T) {
	for name, test := range map[string]struct{ format, stored, want, step string }{
		"time zone":     {"date-time", "2026-12-31T23:30:00+02:00", "2026-12-31T23:30:00", ""},
		"seconds":       {"date-time", "2026-12-31T23:30:15Z", "2026-12-31T23:30:15", "any"},
		"with a space":  {"date-time", "2026-12-31 23:30:00", "2026-12-31T23:30:00", ""},
		"date":          {"date", "2026-12-31", "2026-12-31", ""},
		"date and time": {"date", "2026-12-31T10:00:00Z", "2026-12-31", ""},
		"clock":         {"time", "10:20:30Z", "10:20:30", "any"},
	} {
		t.Run(name, func(t *testing.T) {
			html := newEntryFormForTest(false, map[string]any{"f": map[string]any{"type": "string", "format": test.format}}).open(t, map[string]any{"f": test.stored}, nil)
			if control := attributesWithForTest(t, html, "name", "f"); control["value"] != test.want || control["step"] != test.step {
				t.Errorf("expected the value %q and the step %q, got %v", test.want, test.step, control)
			}
		})
	}
}

// Without a step, browsers refuse every number that is not a whole one.
func TestInputsTakeTheDecimalsOfANumber(t *testing.T) {
	properties := map[string]any{"price": map[string]any{"type": "number"}, "count": map[string]any{"type": "integer"}, "code": map[string]any{"type": "string"}}
	html := newEntryFormForTest(false, properties).open(t, map[string]any{"price": 1.5, "count": 2}, nil)
	for name, want := range map[string]string{"price": "any", "count": "", "code": ""} {
		if control := attributesWithForTest(t, html, "name", name); control["id"] == "" || control["step"] != want {
			t.Errorf("expected the step %q for %s, got %v", want, name, control)
		}
	}
}

// The editor of blocks draws the fields of a block only once for all blocks of a
// kind, so its template has every text, and shows none.
func TestBlockTemplatesExplainTheirSecrets(t *testing.T) {
	schema := map[string]any{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object", "required": []any{"must", "lock"}, "properties": map[string]any{
		"title": map[string]any{"type": "string"}, "pin": map[string]any{"type": "string", "format": "password"}, "must": map[string]any{"type": "string", "format": "password"},
		"lock": map[string]any{"type": "boolean", "x-formgen": map[string]any{"sensitive": true}},
	}}
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show %v", show), func(t *testing.T) {
			render := blockLibraryRenderFunc(context.Background(), validator, &Admin{config: Config{ShowSensitiveValues: show}})
			html, err := render(blockLibraryRenderInput{Slug: "card", Schema: schema})
			if err != nil {
				t.Fatalf("render block: %v", err)
			}
			notes := attributesForTest(t, html, "data-stored-value-note")
			if len(notes) != map[bool]int{false: 3, true: 0}[show] {
				t.Fatalf("expected notes for three secrets unless they are shown, got %v from %s", notes, html)
			}
			for _, note := range notes {
				if note["data-stored"] == "" || note["data-stored-again"] == "" || note["data-again"] == "" {
					t.Errorf("expected the texts of a note, got %v", note)
				}
			}
			if removals := attributesForTest(t, html, "data-stored-value-remove"); len(removals) != len(notes)/3 {
				t.Errorf("expected a box for the secret that is not required, got %v", removals)
			}
		})
	}
}
