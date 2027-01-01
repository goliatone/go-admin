package admin

import (
	"context"
	"encoding/json"
	"maps"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"testing"

	formgenrender "github.com/goliatone/go-formgen/pkg/render"
	nethtml "golang.org/x/net/html"
)

func TestSchemaHasPreviewableFields(t *testing.T) {
	if schemaHasPreviewableFields(nil) {
		t.Fatalf("expected nil schema to be non-previewable")
	}
	if schemaHasPreviewableFields(map[string]any{"type": "object", "properties": map[string]any{}}) {
		t.Fatalf("expected empty properties to be non-previewable")
	}
	if !schemaHasPreviewableFields(map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}}}) {
		t.Fatalf("expected schema with properties to be previewable")
	}
}

func TestNormalizeFormgenSchemaCompatibility_BlockLibraryPickerOneOfArray(t *testing.T) {
	input := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"blocks": map[string]any{
				"type": "array",
				"x-formgen": map[string]any{
					"widget": "block-library-picker",
				},
				"items": map[string]any{
					"oneOf": []any{
						map[string]any{"$ref": "#/$defs/hero"},
					},
				},
			},
		},
	}

	out := normalizeFormgenSchemaCompatibility(input)
	props := mustAs[map[string]any](out["properties"])
	blocks := mustAs[map[string]any](props["blocks"])
	formgen := mustAs[map[string]any](blocks["x-formgen"])
	if got := formgen["widget"]; got != "block-library-picker" {
		t.Fatalf("expected block-library-picker widget, got %v", got)
	}
	if got := formgen["component.name"]; got != "block-library-picker" {
		t.Fatalf("expected component.name block-library-picker, got %v", got)
	}
	if allowed := mustAs[[]string](formgen["allowedBlocks"]); len(allowed) != 1 || allowed[0] != "hero" {
		t.Fatalf("expected allowedBlocks [hero], got %v", formgen["allowedBlocks"])
	}
	componentConfig := mustAs[map[string]any](formgen["component.config"])
	allowedFromConfig := mustAs[[]string](componentConfig["allowedBlocks"])
	if len(allowedFromConfig) != 1 || allowedFromConfig[0] != "hero" {
		t.Fatalf("expected component.config.allowedBlocks [hero], got %v", componentConfig["allowedBlocks"])
	}
	if includeInactive := mustAs[bool](componentConfig["includeInactive"]); !includeInactive {
		t.Fatalf("expected component.config.includeInactive=true, got %v", componentConfig["includeInactive"])
	}
	items := mustAs[map[string]any](blocks["items"])
	if _, ok := items["oneOf"]; ok {
		t.Fatalf("expected oneOf removed from picker schema")
	}

	// Original input should remain unchanged.
	inProps := mustAs[map[string]any](input["properties"])
	inBlocks := mustAs[map[string]any](inProps["blocks"])
	inFormgen := mustAs[map[string]any](inBlocks["x-formgen"])
	if got := inFormgen["widget"]; got != "block-library-picker" {
		t.Fatalf("expected input widget untouched, got %v", got)
	}
	inItems := mustAs[map[string]any](inBlocks["items"])
	if _, ok := inItems["oneOf"]; !ok {
		t.Fatalf("expected input oneOf preserved")
	}
}

func TestNormalizeFormgenSchemaCompatibility_AllowsHyphenUnderscoreBlockAliases(t *testing.T) {
	input := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"blocks": map[string]any{
				"type": "array",
				"x-formgen": map[string]any{
					"widget": "block-library-picker",
				},
				"items": map[string]any{
					"oneOf": []any{
						map[string]any{"$ref": "#/$defs/rich_text"},
					},
				},
			},
		},
	}

	out := normalizeFormgenSchemaCompatibility(input)
	props := mustAs[map[string]any](out["properties"])
	blocks := mustAs[map[string]any](props["blocks"])
	formgen := mustAs[map[string]any](blocks["x-formgen"])
	allowed := mustAs[[]string](formgen["allowedBlocks"])
	if len(allowed) < 2 {
		t.Fatalf("expected alias-expanded allowedBlocks, got %v", allowed)
	}
	seen := map[string]bool{}
	for _, key := range allowed {
		seen[key] = true
	}
	if !seen["rich_text"] {
		t.Fatalf("expected rich_text in allowedBlocks, got %v", allowed)
	}
	if !seen["rich-text"] {
		t.Fatalf("expected rich-text in allowedBlocks, got %v", allowed)
	}
}

func TestFormgenSchemaValidator_RenderForm_UsesBlockLibraryPickerComponent(t *testing.T) {
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	schema := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"blocks": map[string]any{
				"type": "array",
				"x-formgen": map[string]any{
					"widget": "block-library-picker",
				},
				"items": map[string]any{
					"oneOf": []any{
						map[string]any{"$ref": "#/$defs/hero"},
					},
				},
			},
		},
	}

	html, err := validator.RenderForm(
		context.Background(),
		schema,
		SchemaValidationOptions{Slug: "page"},
		formgenrender.RenderOptions{},
	)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if !strings.Contains(html, `data-component="block-library-picker"`) {
		t.Fatalf("expected block-library-picker component in html: %s", html)
	}
	if !strings.Contains(html, `data-block-library-picker="true"`) {
		t.Fatalf("expected block-library-picker marker in html: %s", html)
	}
	if !strings.Contains(html, `data-block-add-label="Add block"`) {
		t.Fatalf("expected default add label in html: %s", html)
	}
	if !strings.Contains(html, `data-block-empty-label="No blocks added yet."`) {
		t.Fatalf("expected default empty label in html: %s", html)
	}
	if strings.Contains(html, `name="blocksItem"`) {
		t.Fatalf("expected no blocksItem fallback JSON editor in html: %s", html)
	}
}

func TestFormgenSchemaValidator_RenderForm_ShowsTitlesAsLabels(t *testing.T) {
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	schema := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"$defs": map[string]any{
			"tone": map[string]any{"type": "string", "x-formgen": map[string]any{"helpText": "Friendly or formal"}},
		},
		"properties": map[string]any{
			"title":    map[string]any{"type": "string", "title": "Headline"},
			"teaser":   map[string]any{"type": "string", "title": "Short <b>text</b>", "x-formgen": map[string]any{"helpText": "Two lines at most"}},
			"seo_text": map[string]any{"type": "string", "title": " "},
			"slug":     map[string]any{"type": "string", "title": "Unused", "x-formgen": map[string]any{"label": "Address"}},
			"mood":     map[string]any{"type": "string", "title": "Unused", "x-formgen-label": "Feeling"},
			"status":   map[string]any{"type": "string", "title": "Unused"},
			"tone":     map[string]any{"$ref": "#/$defs/tone", "title": "Unused"},
			"note": map[string]any{"title": "Notes", "x-formgen": map[string]any{"helpText": "May stay empty"}, "anyOf": []any{
				map[string]any{"type": "string", "title": "Unused"}, map[string]any{"type": "null"},
			}},
			"links": map[string]any{"type": "array", "title": "Web links", "items": map[string]any{
				"type":       "object",
				"title":      "Web link",
				"properties": map[string]any{"url": map[string]any{"type": "string", "title": "Web address"}},
			}},
		},
	}
	given := deepCloneAnyMap(schema)

	html, err := validator.RenderForm(
		context.Background(),
		schema,
		SchemaValidationOptions{Slug: "page", UISchema: map[string]any{"overrides": []any{
			map[string]any{"path": "#/properties/status", "x-formgen": map[string]any{"label": "Publication"}},
		}}},
		formgenrender.RenderOptions{Values: map[string]any{"links": []any{map[string]any{"url": "/about"}}}},
	)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}

	labels := map[string]string{}
	for _, match := range regexp.MustCompile(`id="fg-([^"]+)-label"[^>]*>([^<]*)`).FindAllStringSubmatch(html, -1) {
		labels[match[1]] = strings.TrimSpace(match[2])
	}
	for field, want := range map[string]string{
		"title":       "Headline",
		"teaser":      "Short &lt;b&gt;text&lt;/b&gt;",
		"seo_text":    "Seo Text",
		"slug":        "Address",
		"mood":        "Feeling",
		"status":      "Publication",
		"tone":        "Tone",
		"note":        "Notes",
		"links":       "Web links",
		"links-0":     "Web link",
		"links-0-url": "Web address",
	} {
		if labels[field] != want {
			t.Errorf("expected label %q for %s, got %q", want, field, labels[field])
		}
	}
	for _, help := range []string{"Friendly or formal", "Two lines at most", "May stay empty"} {
		if !strings.Contains(html, help) {
			t.Errorf("expected the label to leave help text %q in html: %s", help, html)
		}
	}
	if !reflect.DeepEqual(schema, given) {
		t.Errorf("expected the given schema to stay as it is, got %v", schema)
	}
}

// Fields of a panel say neither what a list contains nor how to edit it.
func TestFormgenSchemaValidator_RenderForm_OpensListsOfPanelFields(t *testing.T) {
	stored := []any{"news", float64(7), map[string]any{"_type": "hero", "title": "Q & A"}}
	for fieldType, component := range map[string]string{
		"array":                "json_editor",
		"repeater":             "json_editor",
		"block":                "json_editor",
		"blocks":               "json_editor",
		"media-gallery":        "json_editor", // without a media library
		"block-library":        "block-library-picker",
		"block-library-picker": "block-library-picker",
	} {
		t.Run(fieldType, func(t *testing.T) {
			panel, err := (&PanelBuilder{}).WithRepository(NewMemoryRepository()).
				FormFields(Field{Name: "title", Label: "Title", Type: "text"}, Field{Name: "entries", Label: "Entries", Type: fieldType}).
				Build()
			if err != nil {
				t.Fatalf("build panel: %v", err)
			}
			for name, want := range map[string][]any{"new": {}, "stored": stored} {
				values := map[string]any{}
				if len(want) > 0 {
					values["entries"] = want
				}
				html := renderFormForTest(t, panel.Schema().FormSchema, values)
				if !strings.Contains(html, `data-component="`+component+`"`) {
					t.Errorf("%s: expected component %s in html: %s", name, component, html)
				}
				got := []any{}
				if raw := submittedByForm(t, html)["entries"]; len(raw) != 1 {
					t.Errorf("%s: expected one value for the list, got %q", name, raw)
				} else if err := json.Unmarshal([]byte(raw[0]), &got); err != nil && (raw[0] != "" || len(want) > 0) {
					t.Errorf("%s: read list %q: %v", name, raw[0], err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s: expected entries %v, got %v", name, want, got)
				}
			}
		})
	}
}

func TestFormgenSchemaValidator_RenderForm_OpensNestedListsWithoutItems(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"seo": map[string]any{"type": "object", "properties": map[string]any{
				"keywords": map[string]any{"type": "array", "description": "Words people search for"},
			}},
			"links": map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{
				"tags": map[string]any{"type": []any{"array", "null"}},
			}}},
			"names": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
	}
	given := deepCloneAnyMap(schema)

	html := renderFormForTest(t, schema, map[string]any{
		"seo":   map[string]any{"keywords": []any{"notes"}},
		"links": []any{map[string]any{"tags": []any{"home"}}},
		"names": []any{"Ada", "Grace"},
	})

	if count := strings.Count(html, `data-component="json_editor"`); count != 2 {
		t.Errorf("expected an editor for both lists without items, got %d in html: %s", count, html)
	}
	for _, hint := range []string{">Words people search for</p>", ">One row per entry.</p>"} {
		if count := strings.Count(html, hint); count != 1 {
			t.Errorf("expected hint %s once, got %d in html: %s", hint, count, html)
		}
	}
	got := submittedByForm(t, html)
	for name, want := range map[string]string{
		"seo.keywords":  `["notes"]`,
		"links[0].tags": `["home"]`,
		"names[0]":      "Ada",
		"names[1]":      "Grace",
	} {
		if text := strings.Join(strings.Fields(got.Get(name)), ""); text != want {
			t.Errorf("expected %s for %s, got %s", want, name, text)
		}
	}
	if !reflect.DeepEqual(schema, given) {
		t.Errorf("expected the given schema to stay as it is, got %v", schema)
	}
}

func TestFormgenSchemaValidator_RenderForm_RejectsOtherListsWithoutItems(t *testing.T) {
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	for name, hints := range map[string]map[string]any{
		"widget":       {"x-formgen": map[string]any{"widget": "chips"}},
		"component":    {"x-formgen": map[string]any{"component.name": "file_uploader"}},
		"relationship": {"x-relationships": map[string]any{"type": "hasMany", "target": "tags"}},
	} {
		list := map[string]any{"type": "array"}
		maps.Copy(list, hints)
		_, err := validator.RenderForm(context.Background(), map[string]any{
			"$schema":    "https://json-schema.org/draft/2020-12/schema",
			"type":       "object",
			"properties": map[string]any{"entries": list},
		}, SchemaValidationOptions{Slug: "page"}, formgenrender.RenderOptions{})
		if err == nil || !strings.Contains(err.Error(), "array schema requires items") {
			t.Errorf("%s: expected the form to ask for items, got %v", name, err)
		}
	}
}

func TestFormgenSchemaValidator_RenderForm_ShowsStoredGallery(t *testing.T) {
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"cover":   map[string]any{"type": "string", "x-formgen": map[string]any{"widget": "media-picker"}},
			"gallery": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "x-formgen": map[string]any{"widget": "media-picker"}},
		},
	}
	for name, stored := range map[string][]string{
		"empty": {},
		"one":   {"/media/a.jpg"},
		"three": {"/media/c.jpg", "/media/a.jpg", `/media/"b" & <more>.jpg`},
	} {
		html := renderFormForTest(t, schema, map[string]any{"cover": "/media/cover.jpg", "gallery": stored})
		got := submittedByForm(t, html)
		want := url.Values{"cover": {"/media/cover.jpg"}, "gallery": stored}
		if len(stored) == 0 {
			want["gallery"] = []string{""}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: expected %q, got %q", name, want, got)
		}
	}
}

func renderFormForTest(t *testing.T, schema, values map[string]any) string {
	t.Helper()
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	document := maps.Clone(schema)
	document["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	html, err := validator.RenderForm(context.Background(), document, SchemaValidationOptions{Slug: "page"}, formgenrender.RenderOptions{Values: values})
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return html
}

// submittedByForm returns what a browser sends when nobody touches the form.
func submittedByForm(t *testing.T, form string) url.Values {
	t.Helper()
	root, err := nethtml.Parse(strings.NewReader(form))
	if err != nil {
		t.Fatalf("parse form: %v", err)
	}
	values := url.Values{}
	for node := range root.Descendants() {
		attributes := nodeAttributesForTest(node)
		if _, disabled := attributes["disabled"]; disabled || attributes["name"] == "" {
			continue
		}
		switch node.Data {
		case "input":
			if _, checked := attributes["checked"]; checked || attributes["type"] != "checkbox" {
				values.Add(attributes["name"], attributes["value"])
			}
		case "textarea":
			text := ""
			if node.FirstChild != nil {
				text = node.FirstChild.Data
			}
			values.Add(attributes["name"], text)
		case "select":
			for _, choice := range chosenOptionsForTest(node) {
				values.Add(attributes["name"], choice)
			}
		}
	}
	return values
}

// chosenOptionsForTest returns what a browser sends for a menu. Without a choice, a
// menu for a single one shows its first option.
func chosenOptionsForTest(menu *nethtml.Node) []string {
	var options, chosen []string
	for option := range menu.Descendants() {
		if option.Data != "option" {
			continue
		}
		attributes := nodeAttributesForTest(option)
		options = append(options, attributes["value"])
		if _, selected := attributes["selected"]; selected {
			chosen = append(chosen, attributes["value"])
		}
	}
	if _, multiple := nodeAttributesForTest(menu)["multiple"]; chosen == nil && !multiple && len(options) > 0 {
		return options[:1]
	}
	return chosen
}

func nodeAttributesForTest(node *nethtml.Node) map[string]string {
	attributes := map[string]string{}
	for _, attribute := range node.Attr {
		attributes[attribute.Key] = attribute.Val
	}
	return attributes
}

func TestFormgenSchemaValidator_RenderForm_UsesPermissionMatrixComponent(t *testing.T) {
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}
	schema := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"permissions": map[string]any{
				"type": "string",
				"x-formgen": map[string]any{
					"widget":         "permission-matrix",
					"component.name": "permission-matrix",
					"component.config": map[string]any{
						"resources": []string{"admin.users"},
						"actions":   []string{"view", "edit"},
					},
				},
			},
		},
	}

	html, err := validator.RenderForm(
		context.Background(),
		schema,
		SchemaValidationOptions{Slug: "roles"},
		formgenrender.RenderOptions{},
	)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if !strings.Contains(html, `class="permission-matrix"`) {
		t.Fatalf("expected permission matrix markup in html: %s", html)
	}
	if !strings.Contains(html, `name="permissions"`) {
		t.Fatalf("expected permission matrix hidden input for permissions field in html: %s", html)
	}
	if !strings.Contains(html, `permission_matrix.js`) {
		t.Fatalf("expected permission matrix script in html: %s", html)
	}
}

func TestFormgenSchemaValidator_RenderForm_PreservesNestedRelationshipSelectPath(t *testing.T) {
	validator, err := NewFormgenSchemaValidatorWithAPIBase("/admin", "/admin/api")
	if err != nil {
		t.Fatalf("validator init failed: %v", err)
	}

	const topicID = "7a8ec46f-3024-4585-88be-f6adedf77b28"
	schema := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"columns": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"entries": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"topic_id": map[string]any{
										"type":             "string",
										"x-formgen:widget": "select",
										"x-relationships": map[string]any{
											"type":       "belongsTo",
											"target":     "#/components/schemas/ArchiveTopic",
											"foreignKey": "topic_id",
										},
										"x-endpoint": map[string]any{
											"url":          "/admin/api/options/teaching-topic",
											"mode":         "search",
											"searchParam":  "search",
											"hydrateParam": "topic_id",
											"labelField":   "label",
											"valueField":   "value",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	html, err := validator.RenderForm(
		context.Background(),
		schema,
		SchemaValidationOptions{Slug: "teaching-topics-menu"},
		formgenrender.RenderOptions{
			Values: map[string]any{
				"columns": []any{
					map[string]any{
						"entries": []any{
							map[string]any{
								"topic_id": topicID,
							},
						},
					},
				},
			},
		},
	)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}

	for _, expected := range []string{
		`id="fg-columns-0-entries-0-topic_id"`,
		`name="columns[0].entries[0].topic_id"`,
		`data-endpoint-hydrate-param="topic_id"`,
		`data-relationship-current="` + topicID + `"`,
	} {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected nested relationship select markup %q in html: %s", expected, html)
		}
	}
	for _, unexpected := range []string{
		`id="fg-topic_id"`,
		`name="topic_id"`,
	} {
		if strings.Contains(html, unexpected) {
			t.Fatalf("expected no flat topic select markup %q in html: %s", unexpected, html)
		}
	}
}
