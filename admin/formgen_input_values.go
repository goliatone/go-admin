package admin

import (
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	formgenmodel "github.com/goliatone/go-formgen/pkg/model"
	"github.com/goliatone/go-formgen/pkg/renderers/vanilla/components"
	"github.com/goliatone/go-formgen/pkg/submission"
	"github.com/goliatone/go-formgen/pkg/widgets"
)

// An input for a date, a time or a number stays empty in the browser when its
// value is not written in one certain way, and the next save would store that. So
// forms write stored values like that, and say so where it is not possible.

// inputValue returns what an input shows of a stored value, and whether it can.
func inputValue(field formgenmodel.Field, stored any) (any, bool) {
	kind := inputKind(field)
	if kind == "" || isBlankValue(stored) {
		return stored, true
	}
	if _, isJSON := formgenJSONValue(stored).(formgenJSON); isJSON {
		return stored, kind == "text" || kind == "hidden" // Other inputs refuse the text of a list or an object.
	}
	if kind == "number" {
		return stored, inputNumber.MatchString(toString(stored))
	}
	if layout, isTime := inputTimeLayouts[kind]; isTime {
		at, _, ok := storedTime(stored)
		if !ok {
			return stored, false
		}
		return at.Format(layout), true
	}
	return stored, true
}

var inputNumber = regexp.MustCompile(`^-?([0-9]+(\.[0-9]+)?|\.[0-9]+)([eE][-+]?[0-9]+)?$`)

// inputKind returns the type of the input that go-formgen draws for a field, or
// nothing if it draws another control.
func inputKind(field formgenmodel.Field) string {
	control := formgenControl(field)
	isInput := control == components.NameInput || control == "" && field.Type != formgenmodel.FieldTypeBoolean
	if field.Relationship != nil || !isInput || len(menuOptions(field)) > 0 {
		return ""
	}
	if kind := strings.TrimSpace(field.UIHints["inputType"]); kind != "" {
		return kind
	}
	if field.Type == formgenmodel.FieldTypeInteger || field.Type == formgenmodel.FieldTypeNumber {
		return "number"
	}
	return "text"
}

// inputTimeLayouts is how browsers write the value of each input for a time.
var inputTimeLayouts = map[string]string{
	"date":           time.DateOnly,
	"time":           "15:04:05.999",
	"datetime-local": "2006-01-02T15:04:05.999",
}

// storedTimeLayouts is how entries store times.
var storedTimeLayouts = []string{
	time.RFC3339, "2006-01-02T15:04Z07:00", "2006-01-02 15:04:05Z07:00", "2006-01-02T15:04:05", "2006-01-02T15:04",
	time.DateTime, "2006-01-02 15:04", time.DateOnly, "15:04:05Z07:00", time.TimeOnly, "15:04",
}

// storedTime reads a stored date or time, and says how it is written.
func storedTime(stored any) (time.Time, string, bool) {
	switch typed := stored.(type) {
	case time.Time:
		return typed, time.RFC3339, true
	case *time.Time:
		if typed != nil {
			return *typed, time.RFC3339, true
		}
	case string:
		for _, layout := range storedTimeLayouts {
			if at, err := time.Parse(layout, strings.TrimSpace(typed)); err == nil {
				return at, layout, true
			}
		}
	}
	return time.Time{}, "", false
}

// storedInputTime returns what to store when an input for a date or a time has
// sent a text. Nobody can see or change a time zone there, nor the time of a date,
// so these stay.
func storedInputTime(kind, sent string, old any) any {
	before, layout, stored := storedTime(old)
	after, _, ok := storedTime(sent)
	shown := inputTimeLayouts[kind]
	switch {
	case !ok || !stored:
		return sent
	case before.Format(shown) == after.Format(shown):
		return old
	case !strings.Contains(layout, "Z07:00") && len(layout) <= len(shown):
		return sent
	}
	year, month, day := after.Date()
	hour, minute, second := after.Clock()
	if kind == "date" {
		hour, minute, second = before.Clock()
	}
	if kind == "time" {
		year, month, day = before.Date()
	}
	_, offset := before.Zone()
	return time.Date(year, month, day, hour, minute, second, 0, time.FixedZone("", offset)).Format(layout)
}

// drawsMenu reports whether go-formgen draws a menu for a field that has options.
func drawsMenu(field formgenmodel.Field) bool {
	control := formgenControl(field)
	return control == components.NameSelect || control == widgets.WidgetChips || control == "" && field.Type != formgenmodel.FieldTypeBoolean
}

// menuOptions returns what a menu offers, or nothing if a field has no menu. Menus
// for other entries load their options later.
func menuOptions(field formgenmodel.Field) []any {
	if field.Relationship != nil || !drawsMenu(field) {
		return nil
	}
	options := slices.Clone(field.Enum)
	for _, option := range field.Options {
		options = append(options, option.Value)
	}
	return options
}

// offeredChoice returns the option that a stored value stands for. Forms, JSON and
// databases give the same number different types. Forms used to store numbers the
// way that menus submit them.
func offeredChoice(options []any, stored any) (any, bool) {
	if text, ok := stored.(string); ok {
		stored, _ = submission.DecodeEnumValue(text)
	}
	i := slices.IndexFunc(options, func(option any) bool { return reflect.DeepEqual(option, stored) })
	if i < 0 {
		i = slices.IndexFunc(options, func(option any) bool { return sameChoice(option, stored) })
	}
	if i < 0 {
		return stored, false
	}
	return options[i], true
}

func sameChoice(one, other any) bool {
	first, second := toString(one), toString(other)
	if first == second {
		return true
	}
	x, err := strconv.ParseFloat(first, 64)
	if err != nil {
		return false
	}
	y, err := strconv.ParseFloat(second, 64)
	return err == nil && x == y
}

// storedOrder returns the choices of a menu in their stored order, and new ones at
// the end. Browsers submit them in the order of the options.
func storedOrder(sent, stored []any) []any {
	added, out := slices.Clone(sent), make([]any, 0, len(sent))
	for _, choice := range stored {
		i := slices.IndexFunc(added, func(chosen any) bool { return sameChoice(chosen, choice) })
		if i >= 0 {
			out, added = append(out, added[i]), slices.Delete(added, i, i+1)
		}
	}
	return append(out, added...)
}
