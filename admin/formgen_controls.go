package admin

import (
	"bytes"
	"html"
	"maps"
	"path"
	"slices"
	"strings"

	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
	"github.com/goliatone/go-formgen/pkg/submission"
)

// prepareFormgenControls makes the controls for text keep its lines, starts the
// editor of rich text, and makes every control say when it does not show the stored
// value.
func prepareFormgenControls(registry *components.Registry, basePath string) {
	for _, name := range registry.Names() {
		descriptor, ok := registry.Descriptor(name)
		if !ok {
			continue
		}
		switch name {
		case components.NameInput:
			descriptor.Renderer = keepTextLines(acceptFractions(refuseSavedInput(descriptor.Renderer)))
		case components.NameTextarea:
			descriptor.Renderer = keepTextLines(descriptor.Renderer)
		case components.NameWysiwyg:
			descriptor.Renderer = keepTextLines(descriptor.Renderer)
			descriptor.Scripts = append(descriptor.Scripts, richTextScript(basePath))
		case components.NameObject, components.NameArray:
			descriptor.Renderer = markSecretParts(descriptor.Renderer)
		}
		descriptor.Renderer = hideStoredValue(descriptor.Renderer, registry)
		registry.MustRegister(name, descriptor)
	}
}

// richTextScript starts the editor of rich text. go-formgen draws only an empty box
// for it, next to a hidden text area.
func richTextScript(basePath string) components.Script {
	return components.Script{Src: path.Join(path.Dir(blockEditorScript(basePath)), "rich_text.js"), Defer: true, Module: true}
}

// markPasswords makes every field a secret that asks for an input for passwords.
// go-formgen only does so for the format of that name.
func markPasswords(fields []formgenmodel.Field) {
	for i := range fields {
		field := &fields[i]
		for _, hint := range []string{"inputType", "widget"} {
			field.Sensitive = field.Sensitive || strings.EqualFold(strings.TrimSpace(field.UIHints[hint]), "password")
		}
		markPasswords(field.Nested)
		markPasswords(field.OneOf)
		if field.Items != nil {
			entry := []formgenmodel.Field{*field.Items}
			markPasswords(entry)
			field.Items = &entry[0]
		}
	}
}

// keepTextLines writes the line breaks of a text as character references.
//
// go-formgen up to v0.35.1 indents every line of a control and leaves out blank
// ones, also within the text, so each save would change what is stored. This can
// go once go.mod requires a release that leaves text alone.
func keepTextLines(render components.Renderer) components.Renderer {
	return func(buf *bytes.Buffer, field formgenmodel.Field, data components.ComponentData) error {
		text, ok := field.Default.(string)
		if !ok || !strings.ContainsAny(text, "\r\n") {
			return render(buf, field, data)
		}
		text = plainLineBreaks(text)
		lineBreak := unusedCharacter(text)
		field.Default = strings.ReplaceAll(text, "\n", lineBreak)
		var control bytes.Buffer
		if err := render(&control, field, data); err != nil {
			return err
		}
		// Browsers leave out a line break right after <textarea>, however it is
		// written, so a text that starts with one needs another.
		markup := strings.ReplaceAll(control.String(), ">"+lineBreak, ">&#10;"+lineBreak)
		buf.WriteString(strings.ReplaceAll(markup, lineBreak, "&#10;"))
		return nil
	}
}

// plainLineBreaks writes all line breaks as browsers show them.
func plainLineBreaks(text string) string {
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
}

// unusedCharacter returns a character without a meaning that a text does not have.
func unusedCharacter(text string) string {
	candidate := '\uE000'
	for strings.ContainsRune(text, candidate) {
		candidate++
	}
	return string(candidate)
}

// refuseSavedInput keeps browsers from filling in secrets on their own, such as
// the password of the person who edits an entry. The next save would store them.
func refuseSavedInput(render components.Renderer) components.Renderer {
	return func(buf *bytes.Buffer, field formgenmodel.Field, data components.ComponentData) error {
		var control bytes.Buffer
		if err := render(&control, field, data); err != nil {
			return err
		}
		markup := control.String()
		switch {
		case strings.Contains(markup, `type="password"`):
			markup = strings.Replace(markup, `type="password"`, `type="password" autocomplete="new-password"`, 1)
		case field.Sensitive:
			markup = strings.Replace(markup, "<input", `<input autocomplete="off"`, 1)
		}
		buf.WriteString(markup)
		return nil
	}
}

// markSecretParts lets the controls inside a secret object or list know that they
// are secret too.
func markSecretParts(render components.Renderer) components.Renderer {
	return func(buf *bytes.Buffer, field formgenmodel.Field, data components.ComponentData) error {
		field.Nested = entryFields{}.nested(field)
		if field.Items != nil && field.Sensitive {
			entry := *field.Items
			entry.Sensitive = true
			field.Items = &entry
		}
		return render(buf, field, data)
	}
}

// acceptFractions lets people type what browsers refuse without a step: decimals in
// a field that takes any number, and another time where the stored one has seconds.
func acceptFractions(render components.Renderer) components.Renderer {
	return func(buf *bytes.Buffer, field formgenmodel.Field, data components.ComponentData) error {
		kind := inputKind(field)
		at, _, isTime := storedTime(field.Default)
		switch {
		case kind == "number" && field.Type == formgenmodel.FieldTypeNumber:
		case isTime && (kind == "time" || kind == "datetime-local") && (at.Second() != 0 || at.Nanosecond() != 0):
		default:
			return render(buf, field, data)
		}
		var control bytes.Buffer
		if err := render(&control, field, data); err != nil {
			return err
		}
		markup := control.String()
		if !strings.Contains(markup, ` step="`) {
			markup = strings.Replace(markup, "<input", `<input step="any"`, 1)
		}
		buf.WriteString(markup)
		return nil
	}
}

// hideStoredValue draws the control of a field whose stored value stays on the
// server. It opens empty, says that there is a value, and offers to remove it.
// Lists and their rows say which stored ones they show.
func hideStoredValue(render components.Renderer, registry *components.Registry) components.Renderer {
	return func(buf *bytes.Buffer, field formgenmodel.Field, data components.ComponentData) error {
		field = findStoredChoice(field)
		state, texts, ok := storedControlOf(field)
		if !ok {
			return render(buf, field, data)
		}
		name := html.EscapeString(field.Metadata["control.name"])
		if state.Choice {
			return drawStoredChoice(buf, render, field, data)
		}
		if state.Mark != "" || state.Rows {
			flag := `<input type="hidden" name="` + name + entryRowsShown + `" value="true">`
			if state.Mark != "" {
				flag = `<input type="hidden" name="` + name + "." + entryHiddenKey + `" value="` + html.EscapeString(state.Mark) + `">`
			}
			var control bytes.Buffer
			if err := render(&control, field, data); err != nil {
				return err
			}
			// Inside the element, and first there, it does not change any spacing.
			buf.WriteString(strings.Replace(control.String(), ">", ">"+flag, 1))
			return nil
		}
		return drawHiddenValue(buf, render, registry, hiddenValue{field, state, texts, name}, data)
	}
}

type hiddenValue struct {
	field formgenmodel.Field
	state storedControl
	texts storedValueTexts
	name  string
}

func drawHiddenValue(buf *bytes.Buffer, render components.Renderer, registry *components.Registry, hidden hiddenValue, data components.ComponentData) error {
	field, state := hidden.field, hidden.state
	field.Default = nil
	field.Metadata = maps.Clone(field.Metadata)
	delete(field.Metadata, storedControlsMetadata)
	if state.Stored {
		// The stored value counts as filled in.
		field.Required = false
		field.Metadata["__data_attrs"] = strings.ReplaceAll(field.Metadata["__data_attrs"], ` data-validation-required="true"`, "")
		if text, ok := registry.Descriptor(components.NameTextarea); ok && formgenSendsJSON(field, formgenControl(field)) {
			// The JSON editor would submit an empty object without being touched.
			render = text.Renderer
		}
		field, hidden.texts.Stored = withEntry(field, hidden.texts)
	}
	var control bytes.Buffer
	if err := render(&control, field, data); err != nil {
		return err
	}
	markup := control.String()
	if (state.Stored || state.Again) && field.Type != formgenmodel.FieldTypeArray && !strings.Contains(markup, `<option value=""`) {
		markup = withOptions(markup, "")
	}
	if field.UIHints["inputType"] == "hidden" {
		buf.WriteString(markup + hidden.flag())
		return nil
	}
	id := field.Metadata["control.id"]
	note := hidden.note(html.EscapeString(id))
	if state.Template {
		note = hidden.templateNote(html.EscapeString(id))
	}
	buf.WriteString(describedBy(markup, id, id+"-stored") + note)
	return nil
}

// withEntry gives a list one empty entry for a new value if it has no button to add
// one. Its rows can only be removed, because an empty row could not be told from a
// new one. It also returns what to say about the stored value.
func withEntry(list formgenmodel.Field, texts storedValueTexts) (formgenmodel.Field, string) {
	switch {
	case list.Items == nil, formgenControl(list) != components.NameArray, list.UIHints["cardinality"] == "many", lockedField(list):
	case len(list.Items.Nested) > 0:
		return list, texts.Locked
	default:
		list.Default, list.Items = []any{nil}, withoutChoice(*list.Items)
	}
	return list, texts.Stored
}

// withoutChoice makes an entry of a list open without a choice if it is a menu.
func withoutChoice(entry formgenmodel.Field) *formgenmodel.Field {
	setFieldMetadata(&entry, storedControls{}.text(map[string]storedControl{"": {Choice: true}}))
	return &entry
}

// findStoredChoice lets a menu find its stored choice. go-formgen up to v0.35.1
// hands numbers over as texts, finds none of them among the options, and then the
// browser shows and submits the first one.
func findStoredChoice(field formgenmodel.Field) formgenmodel.Field {
	options := menuOptions(field)
	if len(options) == 0 || field.Default == nil {
		return field
	}
	if field.Type != formgenmodel.FieldTypeArray {
		field.Default, _ = offeredChoice(options, field.Default)
		return field
	}
	chosen := slices.Clone(formgenRows(field.Default))
	for i := range chosen {
		chosen[i], _ = offeredChoice(options, chosen[i])
	}
	field.Default = chosen
	return field
}

// drawStoredChoice draws a menu that also offers what is stored, although it is no
// option any more, or no choice at all if there is none yet. Otherwise the browser
// would submit the first option, or leave out a stored one.
func drawStoredChoice(buf *bytes.Buffer, render components.Renderer, field formgenmodel.Field, data components.ComponentData) error {
	var control bytes.Buffer
	if err := render(&control, field, data); err != nil {
		return err
	}
	if isEmptyValue(field.Default) {
		buf.WriteString(withOptions(control.String(), ""))
		return nil
	}
	stored := []any{field.Default}
	if field.Type == formgenmodel.FieldTypeArray {
		stored = formgenRows(field.Default)
	}
	options := menuOptions(field)
	stored = slices.DeleteFunc(slices.Clone(stored), func(choice any) bool {
		_, offered := offeredChoice(options, choice)
		return offered
	})
	buf.WriteString(withOptions(control.String(), stored...))
	return nil
}

// withOptions adds selected options to the start of a menu. An empty one is for a
// menu that opens without a choice.
func withOptions(markup string, choices ...any) string {
	before, menu, ok := strings.Cut(markup, "<select")
	if !ok {
		return markup
	}
	tag, options, _ := strings.Cut(menu, ">")
	var added strings.Builder
	for _, choice := range choices {
		added.WriteString(`<option value="` + html.EscapeString(submission.EncodeEnumControlValue(choice)) + `" selected>` + html.EscapeString(toString(choice)) + `</option>`)
	}
	return before + "<select" + tag + ">" + added.String() + options
}

// describedBy makes screen readers read a note with the control.
func describedBy(markup, id, note string) string {
	if before, after, ok := strings.Cut(markup, ` aria-describedby="`); ok {
		return before + ` aria-describedby="` + html.EscapeString(note) + " " + after
	}
	tag := `id="` + html.EscapeString(id) + `"`
	return strings.Replace(markup, tag, tag+` aria-describedby="`+html.EscapeString(note)+`"`, 1)
}

// flag says that the form knew of the stored value, so an empty control keeps it.
func (h hiddenValue) flag() string {
	return `<input type="hidden" name="` + h.name + entryValueHidden + `" value="true">`
}

const storedNoteClass = "text-xs text-gray-600 dark:text-gray-300"

// note says what the control does not show.
func (h hiddenValue) note(id string) string {
	text, removal := h.texts.Again, ""
	switch {
	case h.state.Stored && lockedField(h.field):
		text = h.texts.Locked
	case h.state.Stored && h.state.Again:
		text = h.texts.StoredAgain
	case h.state.Stored:
		text = h.texts.Stored
	}
	if h.state.Stored && !lockedField(h.field) && !h.field.Required {
		removal = h.removal(id, `name="`+h.name+entryValueRemoved+`" value="true"`)
	}
	return `<div class="space-y-2" data-stored-value><p id="` + id + `-stored" class="` + storedNoteClass + `">` + html.EscapeString(text) + `</p>` + removal + h.flag() + `</div>`
}

// templateNote is for the template of a block. The block editor writes the text that
// is true for a block. Until then there is nothing to see or to read.
func (h hiddenValue) templateNote(id string) string {
	locked := lockedField(h.field) && !isPrototype(h.field)
	stored, removal := h.texts.Stored, ""
	if locked {
		stored = h.texts.Locked
	}
	if !locked && !h.field.Required {
		removal = `<div data-stored-value-removal hidden>` + h.removal(id, "data-block-ignore data-stored-value-remove") + `</div>`
	}
	text := func(kind, text string) string { return ` data-` + kind + `="` + html.EscapeString(text) + `"` }
	return `<div class="space-y-2" data-stored-value hidden><p id="` + id + `-stored" class="` + storedNoteClass + `" data-stored-value-note` +
		text("stored", stored) + text("stored-again", h.texts.StoredAgain) + text("again", h.texts.Again) + `></p>` + removal + `</div>`
}

// isPrototype reports whether a control belongs to the pattern for new rows. It is
// only disabled there, not in a row.
func isPrototype(field formgenmodel.Field) bool {
	return strings.Contains(field.Metadata["__data_attrs"], "data-formgen-prototype-disabled")
}

// removal offers to remove the stored value, because an empty control keeps it.
func (h hiddenValue) removal(id, attributes string) string {
	if h.state.Removed {
		attributes += " checked"
	}
	label := html.EscapeString(h.texts.Remove)
	title := html.EscapeString(strings.TrimSpace(h.texts.Remove + ": " + h.field.Label))
	return `<div class="flex items-center">` +
		`<input type="checkbox" id="` + id + `-remove" ` + attributes + ` aria-label="` + title + `" class="shrink-0 border-gray-200 rounded text-blue-600 focus:ring-blue-500 dark:bg-slate-900 dark:border-gray-700 dark:checked:bg-blue-500 dark:checked:border-blue-500 dark:focus:ring-offset-gray-800">` +
		`<label for="` + id + `-remove" class="text-sm text-gray-500 ms-3 dark:text-neutral-400">` + label + `</label></div>`
}
