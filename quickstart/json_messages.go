package quickstart

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/goliatone/go-admin/admin"
	router "github.com/goliatone/go-router"
)

// jsonEditorMessageKey starts the keys of the messages that go-formgen's JSON
// editor shows. The server uses some of them too.
const jsonEditorMessageKey = "formgen.jsonEditor."

// jsonMessages words what is wrong with a JSON field in the language of a page.
type jsonMessages struct {
	translator admin.Translator
	locale     string
}

func (m jsonMessages) text(name, fallback string) string {
	return m.translated(jsonEditorMessageKey+name, fallback)
}

// changedRow says why a row was not saved that somebody else has changed.
func (m jsonMessages) changedRow() string {
	return m.translated("formgen.storedValue.rowChanged", "Not saved: someone else has changed or removed this row, and it has values that this page does not show. "+
		"Reload the page to see their version. If you save again, yours replaces it without those values.")
}

func (m jsonMessages) translated(key, fallback string) string {
	if m.translator == nil {
		return fallback
	}
	text, err := m.translator.Translate(m.locale, key)
	if err != nil || text == key || strings.TrimSpace(text) == "" {
		return fallback
	}
	return text
}

// refusal says why a text was not saved. Valid JSON gets the message wrongKind.
func (m jsonMessages) refusal(text, wrongKind string) string {
	err := json.Unmarshal([]byte(text), new(any))
	if err == nil {
		return wrongKind
	}
	message := m.text("invalidNotSaved", "Not saved: this isn't valid JSON.")
	// A number that is too large is no syntax error, so its place is unknown.
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) && strings.Contains(text, "\n") {
		line := 1 + strings.Count(text[:syntax.Offset], "\n")
		message += " " + strings.ReplaceAll(m.text("line", "Look at line {line}."), "{line}", strconv.Itoa(line))
	}
	return message
}

// jsonMessageTranslator leaves the labels of a form alone, because they are
// translated before go-formgen gets them.
type jsonMessageTranslator struct{ admin.Translator }

func (t jsonMessageTranslator) Translate(locale, key string, args ...any) (string, error) {
	if !strings.HasPrefix(key, jsonEditorMessageKey) {
		return "", errors.New("not a message of the JSON editor")
	}
	return t.Translator.Translate(locale, key, args...)
}

// setRefusedFormStatus starts the answer to a form that was not saved and is
// shown again. Some routers send the headers with the status.
func setRefusedFormStatus(c router.Context) {
	c.SetHeader("Cache-Control", "private, no-store")
	c.SetHeader("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusUnprocessableEntity)
}
