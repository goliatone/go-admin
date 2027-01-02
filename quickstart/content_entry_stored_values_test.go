package quickstart

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/goliatone/go-admin/admin"
	"golang.org/x/net/html"
)

const (
	storedNote      = "A value is stored but not shown. It stays unless you enter a new one."
	storedAgainNote = "The new value was not saved. Enter it again, or leave this empty to keep the stored one."
	// Every stored secret has this word, so that no page may contain it.
	secretWord = "hidden-value"
)

// storedValueFields has a field of every kind, and describes the keys of
// storedValues but one.
func storedValueFields() map[string]any {
	kind := func(kind string, more map[string]any) map[string]any {
		out := map[string]any{"type": kind}
		maps.Copy(out, more)
		return out
	}
	text, free := kind("string", nil), kind("object", nil)
	widget := func(name string) map[string]any {
		return kind("string", map[string]any{"x-formgen": map[string]any{"widget": name}})
	}
	format := func(name string) map[string]any { return kind("string", map[string]any{"format": name}) }
	menu := func(of string, choices ...any) map[string]any { return kind(of, map[string]any{"enum": choices}) }
	list := func(items map[string]any) map[string]any { return kind("array", map[string]any{"items": items}) }
	object := func(properties map[string]any) map[string]any {
		return kind("object", map[string]any{"properties": properties})
	}
	secret := func(schema map[string]any) map[string]any {
		schema = deepCloneAnyMap(schema)
		schema["x-formgen"] = map[string]any{"sensitive": true}
		return schema
	}
	memo := widget("textarea")
	memo["x-formgen"] = map[string]any{"widget": "textarea", "sensitive": true}
	return map[string]any{
		"title": text, "line": text, "config": text, "nothing": text, "notes": widget("textarea"), "windows": widget("textarea"),
		"code": widget("code-editor"), "story": widget("wysiwyg"), "size": menu("integer", 1, 2, 3), "sizes": list(menu("integer", 1, 2, 3)),
		"color": menu("string", "red", "green"), "starts": format("date-time"), "due": format("date"), "soon": format("date"), "at": format("time"),
		"count": kind("integer", nil), "price": kind("number", nil), "visible": kind("boolean", nil), "extra": free, "words": list(text),
		"seo":  object(map[string]any{"title": text, "robots": text, "more": object(map[string]any{"a": text})}),
		"none": text, "nomenu": menu("string", "a", "b"), "nocount": kind("integer", nil), "noflag": kind("boolean", nil), "noextra": free,
		"nolist": list(text), "noobject": object(map[string]any{"a": text}),
		// These are secret.
		"password": format("password"), "token": secret(text), "memo": memo, "pin": secret(kind("integer", nil)), "flag": secret(kind("boolean", nil)),
		"level": secret(menu("string", "low", "high")), "vault": secret(free), "codes": secret(list(text)), "scopes": secret(list(menu("string", "a", "b"))),
		"login": object(map[string]any{"user": text, "pass": secret(text)}), "vaults": secret(list(free)),
	}
}

// storedValues are what a careless save would change. Some do not fit their fields.
func storedValues(at string) map[string]any {
	return map[string]any{
		"title": "Title " + at, "line": "one\ntwo", "config": map[string]any{"a": "b"}, "nothing": nil, "notes": "\n\n  First\n\n\tsecond  \n    third\n\n",
		"windows": "first\r\nsecond\r\n", "code": "{\n\n    \"a\": 1\n}\n", "story": "<p>One</p>\n<pre>\na\n\n  b</pre>\n", "size": 2.0, "sizes": []any{3.0, 1.0},
		"color": "blue", "starts": "2026-12-31T23:30:15+02:00", "due": "2026-12-31T10:00:00Z", "soon": "soon", "at": "10:20:30Z",
		"count": "about 5", "price": 12.345, "visible": false, "extra": map[string]any{"list": []any{1.0, "2", nil}}, "words": []any{"one", "two\nlines", "", map[string]any{"a": 1.0}, map[string]any{"a": 1.0}},
		"seo":      map[string]any{"title": "T", "robots": nil, "more": map[string]any{"a": "A", "old": 1.0}, "legacy": "keep me"},
		"password": secretWord + " password " + at, "token": secretWord + " token " + at, "memo": secretWord + "\n\n  memo " + at, "pin": 90071.0, "flag": true,
		"level": "high", "vault": map[string]any{"key": secretWord + at}, "codes": []any{secretWord, secretWord + at}, "scopes": []any{"b"},
		"vaults": []any{map[string]any{"key": secretWord + at}, map[string]any{}},
		"login":  map[string]any{"user": "ada", "pass": secretWord + " pass " + at, "legacy": []any{at}},
		"legacy": map[string]any{"kept": at},
	}
}

func storedValueSchema() map[string]any {
	fields, row := storedValueFields(), storedValueFields()
	fields["rows"] = map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": row}}
	return map[string]any{"type": "object", "properties": fields}
}

func storedValueEntry() map[string]any {
	entry := storedValues("top")
	entry["locale"] = "en"
	rows := []any{}
	for _, name := range []string{"a", "b", "c"} {
		row := storedValues(name)
		row["id"] = "id-" + name
		rows = append(rows, row)
	}
	entry["rows"] = rows
	return entry
}

// storedValueForms opens and saves the forms of entries like a person in a browser.
type storedValueForms struct{ jsonForms }

func newStoredValueForms(t *testing.T, schema map[string]any, show bool) storedValueForms {
	t.Helper()
	forms := storedValueForms{newJSONForms(t, admin.Dependencies{}, func(panel *admin.PanelBuilder) { panel.FormSchema(schema) }, showSensitiveValues(t, show))}
	if _, ok := forms.handler.storedValues(); !ok {
		t.Skip("root module predates hidden values")
	}
	return forms
}

// showSensitiveValues does not name the setting, because older root modules do not
// have it.
func showSensitiveValues(t *testing.T, show bool) func(*admin.Config) {
	t.Helper()
	return func(cfg *admin.Config) {
		if err := json.Unmarshal(fmt.Appendf(nil, `{"show_sensitive_values": %v}`, show), cfg); err != nil {
			t.Fatalf("configure admin: %v", err)
		}
	}
}

// seed stores an entry, and returns it.
func (f storedValueForms) seed(t *testing.T, entry map[string]any) (string, map[string]any) {
	t.Helper()
	created, err := f.repo.Create(context.Background(), deepCloneAnyMap(entry))
	if err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	id := anyToString(created["id"])
	return id, deepCloneAnyMap(f.stored(t, id))
}

// open returns the form of an entry, and what it sends untouched.
func (f storedValueForms) open(t *testing.T, id string) (jsonAnswer, url.Values) {
	t.Helper()
	answer := f.send(t, f.handler.editForPanel, id, "", "")
	if answer.err != nil {
		t.Fatalf("open entry %s: %v", id, answer.err)
	}
	return answer, submittedByForm(t, answer.form)
}

// save opens an entry, lets somebody change its form, and saves that.
func (f storedValueForms) save(t *testing.T, id string, change func(url.Values)) map[string]any {
	t.Helper()
	_, values := f.open(t, id)
	change(values)
	if answer := f.update(t, id, values); !answer.saved {
		t.Fatalf("expected entry %s to be saved, got status %d, %q and error %v", id, answer.status, answer.problems(t), answer.err)
	}
	return f.stored(t, id)
}

// expectEntry compares all keys of two entries, also in their objects and rows.
func expectEntry(t *testing.T, place string, got, want any) {
	t.Helper()
	gotObject, isObject := got.(map[string]any)
	wantObject, wantsObject := want.(map[string]any)
	gotList, isList := got.([]any)
	wantList, wantsList := want.([]any)
	switch {
	case isObject && wantsObject:
		names := maps.Clone(gotObject)
		maps.Copy(names, wantObject)
		for _, name := range slices.Sorted(maps.Keys(names)) {
			_, has := gotObject[name]
			if _, had := wantObject[name]; has != had {
				t.Errorf("expected %s.%s %#v (stored: %v), got %#v (stored: %v)", place, name, wantObject[name], had, gotObject[name], has)
				continue
			}
			expectEntry(t, place+"."+name, gotObject[name], wantObject[name])
		}
	case isList && wantsList && len(gotList) == len(wantList):
		for i := range gotList {
			expectEntry(t, fmt.Sprintf("%s[%d]", place, i), gotList[i], wantList[i])
		}
	case jsonForTest(t, got) != jsonForTest(t, want):
		t.Errorf("expected %s %s, got %s", place, jsonForTest(t, want), jsonForTest(t, got))
	}
}

func jsonForTest(t *testing.T, value any) string {
	t.Helper()
	text, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("write %#v as JSON: %v", value, err)
	}
	return string(text)
}

// noteOf returns what a screen reader says about a control, by its id.
func noteOf(t *testing.T, form, id string) string {
	t.Helper()
	root, err := html.Parse(strings.NewReader(form))
	if err != nil {
		t.Fatalf("parse form: %v", err)
	}
	described, texts := "", map[string]string{}
	for node := range root.Descendants() {
		attributes := attributesOf(node)
		texts[attributes["id"]] = strings.Join(strings.Fields(textOf(node)), " ")
		if attributes["id"] == id {
			described = attributes["aria-describedby"]
		}
	}
	var notes []string
	for part := range strings.FieldsSeq(described) {
		notes = append(notes, texts[part])
	}
	return strings.Join(notes, " ")
}

// renameRow gives the controls of a row another place in its list.
func renameRow(values url.Values, from, to string) {
	for name := range maps.Clone(values) {
		if rest, ok := strings.CutPrefix(name, from); ok {
			values[to+rest] = values[name]
			values.Del(name)
		}
	}
}

func removeRow(values url.Values, row string) {
	maps.DeleteFunc(values, func(name string, _ []string) bool { return strings.HasPrefix(name, row) })
}

func TestContentEntryFormsChangeOnlyWhatPeopleChange(t *testing.T) {
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show %v", show), func(t *testing.T) {
			forms := newStoredValueForms(t, storedValueSchema(), show)
			id, before := forms.seed(t, storedValueEntry())
			for range 3 {
				expectEntry(t, "untouched", forms.save(t, id, func(url.Values) {}), before)
			}
			before["title"] = "After"
			rows := requireTestValue[[]any](t, before["rows"], "rows")
			requireTestValue[map[string]any](t, rows[1], "row")["line"] = "changed"
			requireTestValue[map[string]any](t, before["seo"], "seo")["title"] = ""
			after := forms.save(t, id, func(values url.Values) {
				values.Set("title", "After")
				values.Set("rows[1].line", "changed")
				values.Set("seo.title", "")
			})
			expectEntry(t, "changed", after, before)

			empty, without := forms.seed(t, map[string]any{"title": "Empty", "locale": "en"})
			expectEntry(t, "without values", forms.save(t, empty, func(url.Values) {}), without)
		})
	}
}

// Menus send numbers in a form of their own, and always have a first option.
func TestContentEntryNewEntriesStoreNumbersOfMenus(t *testing.T) {
	forms := newStoredValueForms(t, storedValueSchema(), false)
	answer := forms.send(t, forms.handler.newForPanel, "", "", "")
	if answer.err != nil || strings.Contains(answer.form, storedNote) {
		t.Fatalf("expected a form without notes on stored values, got error %v and html: %s", answer.err, answer.form)
	}
	values := submittedByForm(t, answer.form)
	values.Set("title", "New")
	values.Set("rows[0].title", "Row")
	values.Set("rows[0].size", values.Get("size"))
	if created := forms.create(t, values); !created.saved {
		t.Fatalf("expected the entry to be saved, got %q", created.problems(t))
	}
	got := forms.stored(t, "1")
	want := map[string]any{"title": "New", "size": 1, "color": "red", "level": "low", "token": "", "vault": map[string]any{}, "visible": false,
		"login": map[string]any{"user": "", "pass": ""}, "rows": []any{map[string]any{"title": "Row", "size": 1}}}
	for name := range want {
		expectEntry(t, name, got[name], want[name])
	}
}

func TestContentEntryFormsHideSecrets(t *testing.T) {
	for _, show := range []bool{false, true} {
		forms := newStoredValueForms(t, storedValueSchema(), show)
		id, _ := forms.seed(t, storedValueEntry())
		answer, sends := forms.open(t, id)
		page := answer.form + jsonForTest(t, answer.view["resource_item"])
		if got := strings.Contains(page, secretWord); got != show {
			t.Errorf("show %v: expected stored secrets in the page: %v, got html: %s", show, show, page)
		}
		shown := map[string]string{
			"password": secretWord + " password top", "token": secretWord + " token top", "memo": secretWord + "\r\n\r\n  memo top", "pin": "90071", "flag": "on",
			"level": "high", "codes[0]": secretWord, "scopes[0]": "b", "login.pass": secretWord + " pass top", "rows[1].token": secretWord + " token b", "rows[2].login.pass": secretWord + " pass c",
		}
		for name, want := range shown {
			if !show {
				want = ""
			}
			if got := sends.Get(name); got != want && (name != "flag" || (got == "") != (want == "")) {
				t.Errorf("show %v: expected %s to open with %q, got %q", show, name, want, got)
			}
			id := "fg-" + strings.NewReplacer("codes[0]", "codes", "scopes[0]", "scopes", "[", "-", "]", "", ".", "-").Replace(name)
			if got := noteOf(t, answer.form, id); strings.Contains(got, storedNote) == show {
				t.Errorf("show %v: unexpected note at %s: %q", show, name, got)
			}
		}
		// Forms have never shown secret objects. In a list, one opens as an empty object.
		for name, id := range map[string]string{"vault": "fg-vault", "vaults[0]": "fg-vaults", "rows[1].vault": "fg-rows-1-vault"} {
			if got := noteOf(t, answer.form, id); strings.Trim(sends.Get(name), "{}") != "" || !strings.Contains(got, storedNote) {
				t.Errorf("show %v: expected %s to stay hidden, got %q with the note %q", show, name, sends.Get(name), got)
			}
		}
	}
}

func TestContentEntryFormsReplaceAndRemoveSecrets(t *testing.T) {
	forms := newStoredValueForms(t, storedValueSchema(), false)
	secrets := map[string]struct {
		typed string
		want  any
		gone  any
	}{
		"password":   {"new", "new", ""},
		"token":      {" new ", " new ", ""},
		"memo":       {"new\r\n\r\n  memo", "new\n\n  memo", ""},
		"pin":        {"7", 7, nil},
		"flag":       {"on", true, false},
		"level":      {"low", "low", nil},
		"vault":      {`{"new": [1]}`, map[string]any{"new": []any{1}}, map[string]any{}},
		"codes":      {"new", []any{"new"}, []any{}},
		"vaults":     {`{"new": 1}`, []any{map[string]any{"new": 1}}, []any{}},
		"scopes":     {"a", []any{"a"}, []any{}},
		"login.pass": {"new", "new", ""},
	}
	for _, place := range []string{"", "rows[1]."} {
		for action, does := range map[string]struct{ types, removes bool }{"typed": {types: true}, "removed": {removes: true}, "removed and typed": {true, true}} {
			id, before := forms.seed(t, storedValueEntry())
			target := before
			if place != "" {
				target = requireTestValue[map[string]any](t, requireTestValue[[]any](t, before["rows"], "rows")[1], "row")
			}
			answer, values := forms.open(t, id)
			for name, test := range secrets {
				if !strings.Contains(answer.form, `name="`+place+name+`__clear"`) {
					t.Errorf("expected a box that removes the stored value of %s, got html: %s", place+name, answer.form)
				}
				if does.removes {
					values.Set(place+name+"__clear", "true")
				}
				object, field, value := target, name, test.gone
				if does.types {
					values.Set(place+strings.NewReplacer("codes", "codes[0]", "scopes", "scopes[0]", "vaults", "vaults[0]").Replace(name), test.typed)
					value = test.want
				}
				if parent, child, ok := strings.Cut(name, "."); ok {
					object, field = requireTestValue[map[string]any](t, target[parent], parent), child
				}
				if object[field] = value; value == nil && place != "" {
					delete(object, field) // Rows replace the stored ones as a whole.
				}
			}
			if saved := forms.update(t, id, values); !saved.saved {
				t.Fatalf("%s: expected the entry to be saved, got %q", action, saved.problems(t))
			}
			expectEntry(t, place+action, forms.stored(t, id), before)
		}
	}
	id, before := forms.seed(t, storedValueEntry())
	before["vault"] = map[string]any{}
	expectEntry(t, "typed on purpose", forms.save(t, id, func(values url.Values) { values.Set("vault", "{}") }), before)
}

func TestContentEntryRowsKeepTheirOwnSecrets(t *testing.T) {
	forms := newStoredValueForms(t, storedValueSchema(), false)
	rows := func(names ...string) []any {
		stored := map[string]any{}
		for _, row := range requireTestValue[[]any](t, storedValueEntry()["rows"], "rows") {
			row := requireTestValue[map[string]any](t, row, "row")
			stored[strings.TrimPrefix(anyToString(row["id"]), "id-")] = row
		}
		out := []any{}
		for _, name := range names {
			out = append(out, stored[name])
		}
		return out
	}
	for name, test := range map[string]struct {
		change func(url.Values)
		want   []any
	}{
		"first one removed": {func(values url.Values) { removeRow(values, "rows[0]") }, rows("b", "c")},
		"all removed":       {func(values url.Values) { removeRow(values, "rows[") }, []any{}},
		"moved": {func(values url.Values) {
			renameRow(values, "rows[0]", "moved")
			renameRow(values, "rows[2]", "rows[0]")
			renameRow(values, "moved", "rows[2]")
		}, rows("c", "b", "a")},
		"added": {func(values url.Values) {
			removeRow(values, "rows[0]")
			values.Set("rows[3].title", "New")
			values.Set("rows[3].token", "new")
		}, append(rows("b", "c"), map[string]any{"title": "New", "token": "new"})},
	} {
		t.Run(name, func(t *testing.T) {
			id, before := forms.seed(t, storedValueEntry())
			before["rows"] = test.want
			expectEntry(t, "entry", forms.save(t, id, test.change), before)
		})
	}

	// Somebody else saves while the form is open.
	edit := func(row any, key string, value any) any {
		changed := deepCloneAnyMap(requireTestValue[map[string]any](t, row, "row"))
		changed[key] = value
		return changed
	}
	stored := rows("a", "b", "c")
	for name, test := range map[string]struct {
		theirs []any
		want   []any // Without it, the form comes back.
	}{
		"another order":     {rows("c", "a", "b"), rows("a", "b", "c")},
		"a row before":      {append([]any{map[string]any{"title": "Theirs", "token": secretWord + " theirs"}}, stored...), stored},
		"a new secret":      {[]any{stored[0], edit(stored[1], "token", secretWord+" new"), stored[2]}, []any{stored[0], edit(stored[1], "token", secretWord+" new"), stored[2]}},
		"a new title":       {[]any{stored[0], edit(edit(stored[1], "id", "id-d"), "title", "Theirs"), stored[2]}, nil},
		"the row is gone":   {rows("a", "c"), nil},
		"two rows are left": {rows("b", "b"), nil},
	} {
		t.Run("somebody else: "+name, func(t *testing.T) {
			id, before := forms.seed(t, storedValueEntry())
			_, values := forms.open(t, id)
			values.Set("token", secretWord+" typed")
			if _, err := forms.repo.Update(context.Background(), id, map[string]any{"rows": test.theirs}); err != nil {
				t.Fatalf("save the change of somebody else: %v", err)
			}
			answer := forms.update(t, id, values)
			if test.want != nil {
				before["rows"], before["token"] = test.want, secretWord+" typed"
				expectEntry(t, "entry", forms.stored(t, id), before)
				return
			}
			before["rows"] = test.theirs
			expectEntry(t, "refused", forms.stored(t, id), before)
			problems := answer.problems(t)
			if answer.status != http.StatusUnprocessableEntity || len(problems) == 0 || !strings.Contains(problems[0], "someone else has changed or removed this row") {
				t.Fatalf("expected the form to say what happened, got status %d and %q", answer.status, problems)
			}
			if strings.Contains(answer.form, secretWord) || !strings.Contains(noteOf(t, answer.form, "fg-token"), storedAgainNote) {
				t.Errorf("expected the typed secret to be asked for again, got html: %s", answer.form)
			}
			// The second save does what the message says, and no row gets the secret of another.
			if second := forms.update(t, id, submittedByForm(t, answer.form)); !second.saved {
				t.Fatalf("expected the second save to work, got %q", second.problems(t))
			}
			if got := jsonForTest(t, forms.stored(t, id)["rows"]); strings.Count(got, `"token"`) > 2+strings.Count(got, `"token":""`) || !strings.Contains(got, "Title b") {
				t.Errorf("expected the row to replace theirs without its secrets, got %s", got)
			}
		})
	}
}

// Nobody can tell rows that look the same from each other.
func TestContentEntryRowsThatLookTheSame(t *testing.T) {
	forms := newStoredValueForms(t, storedValueSchema(), false)
	twin := func(secret string) any { return map[string]any{"title": "Twin", "token": secretWord + secret} }
	id, before := forms.seed(t, map[string]any{"title": "T", "locale": "en", "rows": []any{twin("1"), twin("2")}})
	before["rows"] = []any{twin("2")}
	expectEntry(t, "first one removed", forms.save(t, id, func(values url.Values) { removeRow(values, "rows[0]") }), before)

	id, _ = forms.seed(t, map[string]any{"title": "T", "rows": []any{twin("1"), twin("2")}})
	_, values := forms.open(t, id)
	if _, err := forms.repo.Update(context.Background(), id, map[string]any{"rows": []any{twin("2")}}); err != nil {
		t.Fatalf("save the change of somebody else: %v", err)
	}
	if answer := forms.update(t, id, values); answer.saved {
		t.Errorf("expected the form to come back, got %v", forms.stored(t, id))
	}
}

func TestContentEntryRefusedFormsAskForSecretsAgain(t *testing.T) {
	forms := newStoredValueForms(t, storedValueSchema(), false)
	id, before := forms.seed(t, storedValueEntry())
	_, values := forms.open(t, id)
	typed := map[string]string{
		"password": secretWord, "token": secretWord, "memo": secretWord, "pin": "77001", "flag": "on", "level": "low", "vault": `{"a": "` + secretWord + `"}`,
		"codes[0]": secretWord, "login.pass": secretWord, "rows[1].token": secretWord, "rows[1].vault": `{"broken": "` + secretWord,
	}
	for name, text := range typed {
		values.Set(name, text)
	}
	values.Set("extra", "{broken")
	values.Set("title", "Mine")
	values.Set("rows[0].token__clear", "true")
	answer := forms.update(t, id, values)
	if answer.saved || answer.status != http.StatusUnprocessableEntity {
		t.Fatalf("expected the form again, got status %d and saved %v", answer.status, answer.saved)
	}
	expectEntry(t, "refused", forms.stored(t, id), before)
	page := answer.form + jsonForTest(t, answer.view["resource_item"])
	if strings.Contains(page, secretWord) || strings.Contains(page, "77001") {
		t.Errorf("expected no secret in the form, got html: %s", page)
	}
	for name := range typed {
		if got := noteOf(t, answer.form, "fg-"+strings.NewReplacer("codes[0]", "codes", "[", "-", "]", "", ".", "-").Replace(name)); name != "flag" && !strings.Contains(got, storedAgainNote) {
			t.Errorf("expected %s to be asked for again, got the note %q", name, got)
		}
	}
	if got := noteOf(t, answer.form, "fg-rows-2-token"); !strings.Contains(got, storedNote) {
		t.Errorf("expected nothing to be asked for where nobody typed, got the note %q", got)
	}
	again := submittedByForm(t, answer.form)
	if again.Get("title") != "Mine" || again.Get("rows[0].token__clear") != "true" {
		t.Errorf("expected the form to keep everything else, got title %q and box %q", again.Get("title"), again.Get("rows[0].token__clear"))
	}
	again.Set("extra", "{}")
	again.Set("token", "typed again")
	if second := forms.update(t, id, again); !second.saved {
		t.Fatalf("expected the second save to work, got %q", second.problems(t))
	}
	before["title"], before["extra"], before["token"] = "Mine", map[string]any{}, "typed again"
	requireTestValue[map[string]any](t, requireTestValue[[]any](t, before["rows"], "rows")[0], "row")["token"] = ""
	expectEntry(t, "second save", forms.stored(t, id), before)
}

// blocksForTest returns the blocks that the page hands to their editor.
func blocksForTest(t *testing.T, values url.Values) []map[string]any {
	t.Helper()
	var blocks []map[string]any
	if err := json.Unmarshal([]byte(values.Get("sections")), &blocks); err != nil {
		t.Fatalf("read blocks %q: %v", values.Get("sections"), err)
	}
	return blocks
}

func setBlocks(t *testing.T, values url.Values, blocks []map[string]any) {
	t.Helper()
	values.Set("sections", jsonForTest(t, blocks))
}

// storedBlockForms has blocks of two kinds. Only the first may have other keys.
func storedBlockForms(t *testing.T, show bool) (storedValueForms, map[string]any) {
	t.Helper()
	block := func(name string, more map[string]any) map[string]any {
		fields := storedValueFields()
		fields["_type"] = map[string]any{"type": "string", "const": name}
		fields["rows"] = map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": storedValueFields()}}
		out := map[string]any{"type": "object", "title": name, "properties": fields}
		maps.Copy(out, more)
		return out
	}
	schema := map[string]any{"type": "object", "properties": map[string]any{
		"title": map[string]any{"type": "string"},
		"sections": map[string]any{"type": "array", "x-formgen": map[string]any{"widget": "block"}, "items": map[string]any{"oneOf": []any{
			block("hero", nil), block("closed", map[string]any{"additionalProperties": false}),
		}}},
	}}
	stored := func(name string) map[string]any {
		out := storedValues(name)
		out["_type"], out["_schema"], out["_cms"] = "hero", "hero@v1.0.0", map[string]any{"kept": name}
		rows := []any{}
		for _, row := range []string{"a", "b"} {
			rows = append(rows, storedValues(name+row))
		}
		out["rows"] = rows
		return out
	}
	return newStoredValueForms(t, schema, show), map[string]any{
		"title": "T", "locale": "en", "sections": []any{stored("one"), stored("two"), map[string]any{"_type": "hero", "title": "Plain"}},
	}
}

func TestContentEntryBlocksKeepWhatTheirEditorDoesNotShow(t *testing.T) {
	for _, show := range []bool{false, true} {
		forms, entry := storedBlockForms(t, show)
		id, before := forms.seed(t, entry)
		answer, values := forms.open(t, id)
		if got := strings.Contains(answer.form, secretWord); got != show {
			t.Errorf("show %v: expected stored secrets in the page: %v, got html: %s", show, show, answer.form)
		}
		if got := strings.Contains(values.Get("sections"), entryHiddenKeyForTest); got == show {
			t.Errorf("show %v: unexpected notes on hidden values in %s", show, values.Get("sections"))
		}
		expectEntry(t, "untouched", forms.save(t, id, func(url.Values) {}), before)
	}

	object := func(value any) map[string]any { return requireTestValue[map[string]any](t, value, "object") }
	for name, test := range map[string]struct {
		change func([]map[string]any) []map[string]any
		want   func([]any) []any
	}{
		"moved": {
			func(blocks []map[string]any) []map[string]any {
				return []map[string]any{blocks[1], blocks[2], blocks[0]}
			},
			func(stored []any) []any { return []any{stored[1], stored[2], stored[0]} },
		},
		"removed, and a new one": {
			func(blocks []map[string]any) []map[string]any {
				return append(blocks[1:], map[string]any{"_type": "hero", "_schema": "hero", "title": "New", "token": "new"})
			},
			func(stored []any) []any {
				return append(stored[1:], map[string]any{"_type": "hero", "_schema": "hero", "title": "New", "token": "new"})
			},
		},
		"new and removed secrets": {
			func(blocks []map[string]any) []map[string]any {
				blocks[0]["token"], blocks[0]["title"] = "new", "Changed"
				object(blocks[0][entryHiddenKeyForTest])["removed"] = []any{"password", "vault", "pin", "title"}
				return blocks
			},
			func(stored []any) []any {
				block := object(stored[0])
				block["token"], block["title"], block["password"], block["vault"] = "new", "Changed", "", map[string]any{}
				delete(block, "pin")
				return stored
			},
		},
		"a row removed": {
			func(blocks []map[string]any) []map[string]any {
				blocks[0]["rows"] = requireTestValue[[]any](t, blocks[0]["rows"], "rows")[1:]
				return blocks
			},
			func(stored []any) []any {
				block := object(stored[0])
				block["rows"] = requireTestValue[[]any](t, block["rows"], "rows")[1:]
				return stored
			},
		},
	} {
		forms, entry := storedBlockForms(t, false)
		id, before := forms.seed(t, entry)
		before["sections"] = test.want(requireTestValue[[]any](t, before["sections"], "blocks"))
		expectEntry(t, name, forms.save(t, id, func(values url.Values) { setBlocks(t, values, test.change(blocksForTest(t, values))) }), before)
	}
}

// entryHiddenKeyForTest is a reserved key. It says what an object does not show.
const entryHiddenKeyForTest = "_hidden"

func TestContentEntryBlocksAreRefusedRatherThanMixedUp(t *testing.T) {
	for name, test := range map[string]struct {
		theirs func([]any) []any
		mine   func([]map[string]any)
	}{
		"somebody else has changed it": {theirs: func(stored []any) []any {
			changed := deepCloneAnyMap(map[string]any{"blocks": stored})
			blocks := requireTestValue[[]any](t, changed["blocks"], "blocks")
			requireTestValue[map[string]any](t, blocks[0], "block")["title"] = "Theirs"
			return blocks
		}},
		"somebody else has removed it": {theirs: func(stored []any) []any { return stored[1:] }},
		"an older script without marks": {mine: func(blocks []map[string]any) {
			delete(blocks[0], entryHiddenKeyForTest)
			blocks[0]["token"], blocks[0]["title"] = "", "Changed"
		}},
	} {
		forms, entry := storedBlockForms(t, false)
		id, before := forms.seed(t, entry)
		_, values := forms.open(t, id)
		if test.theirs != nil {
			before["sections"] = test.theirs(requireTestValue[[]any](t, before["sections"], "blocks"))
			if _, err := forms.repo.Update(context.Background(), id, map[string]any{"sections": before["sections"]}); err != nil {
				t.Fatalf("save the change of somebody else: %v", err)
			}
		}
		if test.mine != nil {
			blocks := blocksForTest(t, values)
			test.mine(blocks)
			setBlocks(t, values, blocks)
		}
		answer := forms.update(t, id, values)
		if answer.saved || answer.status != http.StatusUnprocessableEntity || strings.Contains(answer.form, secretWord) {
			t.Errorf("%s: expected the form again, without secrets, got status %d, saved %v and html: %s", name, answer.status, answer.saved, answer.form)
		}
		expectEntry(t, name, forms.stored(t, id), before)
	}
}

// A definition can forbid other keys. The CMS would refuse an entry that has some.
func TestContentEntryBlocksDropKeysThatTheirDefinitionForbids(t *testing.T) {
	forms, _ := storedBlockForms(t, false)
	id, before := forms.seed(t, map[string]any{"title": "T", "locale": "en", "sections": []any{map[string]any{
		"_type": "closed", "_schema": "closed@v1.0.0", "_cms": map[string]any{"kept": true}, "title": "Title", "token": secretWord, "legacy": "gone",
	}}})
	want := requireTestValue[map[string]any](t, requireTestValue[[]any](t, before["sections"], "blocks")[0], "block")
	delete(want, "legacy")
	expectEntry(t, "entry", forms.save(t, id, func(url.Values) {}), before)
}

// Programs send JSON. What they leave out stays, and null or an empty text removes
// a secret.
func TestContentEntryJSONRequestsKeepSecrets(t *testing.T) {
	forms := newStoredValueForms(t, storedValueSchema(), false)
	send := func(id string, body any) jsonAnswer {
		t.Helper()
		return forms.send(t, forms.handler.updateForPanel, id, "application/json", jsonForTest(t, body))
	}
	id, before := forms.seed(t, storedValueEntry())
	stored := requireTestValue[map[string]any](t, requireTestValue[[]any](t, before["rows"], "rows")[1], "row")
	if answer := send(id, map[string]any{"title": "After", "token": nil, "password": "", "login": map[string]any{"user": "eve"}, "rows": []any{
		map[string]any{"id": "id-b", "title": "Only these", "pin": nil},
	}}); !answer.saved {
		t.Fatalf("expected the entry to be saved, got status %d and error %v", answer.status, answer.err)
	}
	before["title"], before["token"], before["password"] = "After", nil, ""
	before["login"] = map[string]any{"user": "eve", "pass": secretWord + " pass top"}
	// The row is what was sent, with the secrets that it says nothing about.
	row := map[string]any{"id": "id-b", "title": "Only these", "pin": nil}
	for _, name := range []string{"password", "token", "memo", "flag", "level", "vault", "vaults", "codes", "scopes"} {
		row[name] = stored[name]
	}
	before["rows"] = []any{row}
	expectEntry(t, "entry", forms.stored(t, id), before)
	if answer := send(id, map[string]any{"rows": []any{map[string]any{"title": "New"}, map[string]any{"id": "id-b"}}}); !answer.saved {
		t.Fatalf("expected a new row to be saved, got status %d and error %v", answer.status, answer.err)
	}
	delete(row, "title")
	before["rows"] = []any{map[string]any{"title": "New"}, row}
	expectEntry(t, "new row", forms.stored(t, id), before)

	id, before = forms.seed(t, storedValueEntry())
	answer := send(id, map[string]any{"rows": []any{map[string]any{"title": "Which one?", "line": "changed"}}})
	if answer.saved || answer.err == nil || !strings.Contains(answer.err.Error(), admin.TextCodeConflict) {
		t.Errorf("expected a request that would lose secrets to be refused, got saved %v and error %v", answer.saved, answer.err)
	}
	expectEntry(t, "refused", forms.stored(t, id), before)
}

// websiteRecorder notes which fields of an entry the form of a website wants to store.
type websiteRecorder struct {
	websiteStub
	fields map[string]any
}

func (w *websiteRecorder) Write(ctx admin.AdminContext, operation, id string, body map[string]any) (map[string]any, error) {
	fields, ok := body["editor_fields"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected fields, got %v", body)
	}
	w.fields = fields
	return w.websiteStub.Write(ctx, operation, id, body)
}

// The record of a website entry has its fields in "data", and "content" and
// "snapshot" repeat them.
func TestWebsiteFormsKeepWhatTheyDoNotShow(t *testing.T) {
	for _, show := range []bool{false, true} {
		forms := newStoredValueForms(t, storedValueSchema(), show)
		panel, ok := forms.handler.admin.Registry().Panel("pages")
		if !ok {
			t.Fatal("expected the panel")
		}
		data := storedValueEntry()
		delete(data, "locale")
		website := &websiteRecorder{websiteStub: websiteStub{entry: map[string]any{
			"id": "1", "revision": 3, "expected": "abc", "title": data["title"], "data": data, "content": data,
			"snapshot": map[string]any{"translations": []any{map[string]any{"locale": "en", "content": data}}},
		}}}
		if err := panel.BindEditorial(website); err != nil {
			t.Fatalf("bind website: %v", err)
		}
		answer, values := forms.open(t, "1")
		if page := answer.form + jsonForTest(t, answer.view["resource_item"]); strings.Contains(page, secretWord) != show {
			t.Errorf("show %v: expected stored secrets in the page: %v, got html: %s", show, show, page)
		}
		// The website keeps every field that the form does not send.
		want := deepCloneAnyMap(data)
		delete(want, "legacy")
		save := func(name string, change func(url.Values)) {
			t.Helper()
			website.fields = nil
			change(values)
			if saved := forms.update(t, "1", values); !saved.saved {
				t.Fatalf("show %v: expected the entry to be saved, got %q and error %v", show, saved.problems(t), saved.err)
			}
			expectEntry(t, fmt.Sprintf("show %v, %s", show, name), website.fields, want)
		}
		save("untouched", func(url.Values) {})
		want["title"] = "After"
		rows := requireTestValue[[]any](t, want["rows"], "rows")
		want["rows"] = rows[1:]
		save("changed", func(values url.Values) {
			values.Set("title", "After")
			removeRow(values, "rows[0]")
		})
		if !show {
			want["password"], want["token"] = "", "new"
			save("new and removed secrets", func(values url.Values) {
				values.Set("password__clear", "true")
				values.Set("token", "new")
			})
		}
	}
}

func TestContentEntryDetailPagesHideSecrets(t *testing.T) {
	for _, show := range []bool{false, true} {
		forms := newStoredValueForms(t, storedValueSchema(), show)
		id, _ := forms.seed(t, storedValueEntry())
		forms.handler.detailTemplate = "resources/content/detail"
		answer := forms.send(t, forms.handler.detailForPanel, id, "", "")
		page := fmt.Sprint(answer.view)
		if answer.err != nil || strings.Contains(page, secretWord) != show || strings.Contains(page, "Stored, not shown") == show {
			t.Errorf("show %v: unexpected detail page with error %v: %s", show, answer.err, page)
		}
	}
}
