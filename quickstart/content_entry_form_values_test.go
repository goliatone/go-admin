package quickstart

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/goliatone/go-formgen/pkg/model"
	"github.com/goliatone/go-formgen/pkg/submission"
	router "github.com/goliatone/go-router"
)

func requireSliceValue(t *testing.T, values map[string]any, key string) []any {
	t.Helper()

	value, ok := values[key].([]any)
	if !ok {
		t.Fatalf("expected %s to be []any, got %#v", key, values[key])
	}

	return value
}

func requireMapItem(t *testing.T, values []any, index int) map[string]any {
	t.Helper()

	if index < 0 || index >= len(values) {
		t.Fatalf("expected item %d in slice of length %d", index, len(values))
	}

	value, ok := values[index].(map[string]any)
	if !ok {
		t.Fatalf("expected item %d to be map[string]any, got %#v", index, values[index])
	}

	return value
}

func TestParseMultiValueScalarCollapsesIdenticalDuplicates(t *testing.T) {
	value, err := parseMultiValue([]string{"temp_123", "temp_123"}, schemaPathInfo{})
	if err != nil {
		t.Fatalf("parseMultiValue: %v", err)
	}
	if got := anyToString(value); got != "temp_123" {
		t.Fatalf("expected temp_123, got %q", got)
	}
}

func TestParseMultiValueScalarRejectsConflictingDuplicates(t *testing.T) {
	if _, err := parseMultiValue([]string{"temp_123", "temp_456"}, schemaPathInfo{}); err == nil {
		t.Fatal("expected conflicting duplicate scalar values error")
	}
}

func TestParseMultiValueArrayRemainsArray(t *testing.T) {
	value, err := parseMultiValue([]string{"1", "2"}, schemaPathInfo{
		Schema: map[string]any{
			"type": "array",
			"items": map[string]any{
				"type": "integer",
			},
		},
		Type: "array",
	})
	if err != nil {
		t.Fatalf("parseMultiValue: %v", err)
	}
	values, ok := value.([]any)
	if !ok {
		t.Fatalf("expected []any result, got %T", value)
	}
	if len(values) != 2 {
		t.Fatalf("expected 2 values, got %d", len(values))
	}
	first, ok := values[0].(int)
	if !ok || first != 1 {
		t.Fatalf("expected first value 1, got %#v", values[0])
	}
	second, ok := values[1].(int)
	if !ok || second != 2 {
		t.Fatalf("expected second value 2, got %#v", values[1])
	}
}

func TestParseFormPayloadNormalizesRepeatedArrayFieldSuffix(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte("gallery%5B%5D=/admin/api/media/delivery/media-1/asset&gallery%5B%5D=/admin/api/media/delivery/media-2/asset&hero=/admin/api/media/delivery/media-hero/asset"))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"hero": map[string]any{
				"type": "string",
			},
			"gallery": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "string",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	gallery, ok := record["gallery"].([]any)
	if !ok {
		t.Fatalf("expected gallery array, got %#v", record["gallery"])
	}
	if len(gallery) != 2 || gallery[0] != "/admin/api/media/delivery/media-1/asset" || gallery[1] != "/admin/api/media/delivery/media-2/asset" {
		t.Fatalf("expected ordered gallery values, got %#v", gallery)
	}
	if _, exists := record["gallery[]"]; exists {
		t.Fatalf("did not expect raw gallery[] key in record: %#v", record)
	}
	if got := record["hero"]; got != "/admin/api/media/delivery/media-hero/asset" {
		t.Fatalf("expected scalar hero value, got %#v", got)
	}
}

func TestParseFormPayloadNormalizesSingleArrayFieldSuffixValue(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte("gallery%5B%5D=/admin/api/media/delivery/media-solo/asset"))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"gallery": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "string",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	gallery, ok := record["gallery"].([]any)
	if !ok {
		t.Fatalf("expected gallery array, got %#v", record["gallery"])
	}
	if len(gallery) != 1 || gallery[0] != "/admin/api/media/delivery/media-solo/asset" {
		t.Fatalf("expected one-item gallery array, got %#v", gallery)
	}
}

func TestParseFormPayloadKeepsSingleArrayFieldAsArray(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte("gallery=/admin/api/media/delivery/media-solo/asset"))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"gallery": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "string",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	gallery, ok := record["gallery"].([]any)
	if !ok {
		t.Fatalf("expected gallery array, got %#v", record["gallery"])
	}
	if len(gallery) != 1 || gallery[0] != "/admin/api/media/delivery/media-solo/asset" {
		t.Fatalf("expected one-item gallery array, got %#v", gallery)
	}
}

func TestParseFormPayloadKeepsEmptyArrayFieldAsEmptyArray(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte("gallery="))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"gallery": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "string",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	gallery, ok := record["gallery"].([]any)
	if !ok {
		t.Fatalf("expected gallery array, got %#v", record["gallery"])
	}
	if len(gallery) != 0 {
		t.Fatalf("expected empty gallery array, got %#v", gallery)
	}
}

func TestParseFormPayloadPreservesJSONArrayFieldValue(t *testing.T) {
	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte("blocks=%5B%7B%22_type%22%3A%22hero%22%7D%5D"))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"blocks": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	blocks, ok := record["blocks"].([]any)
	if !ok {
		t.Fatalf("expected blocks array, got %#v", record["blocks"])
	}
	if len(blocks) != 1 {
		t.Fatalf("expected one block, got %#v", blocks)
	}
	block, ok := blocks[0].(map[string]any)
	if !ok || block["_type"] != "hero" {
		t.Fatalf("expected decoded block value, got %#v", blocks[0])
	}
}

func TestParseFormPayloadPreservesIndexedNestedArrayObjects(t *testing.T) {
	form := url.Values{}
	form.Set("columns[0].title", "Subjects")
	form.Set("columns[0].entries[0].topic_id", "topic-refuge-id")
	form.Set("columns[0].entries[0].topic_slug", "refuge")
	form.Set("columns[0].entries[1].topic_id", "topic-bodhisattva-id")
	form.Set("columns[1].title", "Deity Practice")
	form.Set("columns[1].entries[0].topic_id", "topic-tara-id")

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"columns": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title": map[string]any{
							"type": "string",
						},
						"entries": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"enabled": map[string]any{
										"type": "boolean",
									},
									"topic_id": map[string]any{
										"type": "string",
									},
									"topic_slug": map[string]any{
										"type": "string",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	columns, ok := record["columns"].([]any)
	if !ok {
		t.Fatalf("expected columns array, got %#v", record["columns"])
	}
	if len(columns) != 2 {
		t.Fatalf("expected two columns, got %#v", columns)
	}
	firstColumn, ok := columns[0].(map[string]any)
	if !ok {
		t.Fatalf("expected first column object, got %#v", columns[0])
	}
	if got := firstColumn["title"]; got != "Subjects" {
		t.Fatalf("expected first column title, got %#v", got)
	}
	firstEntries, ok := firstColumn["entries"].([]any)
	if !ok {
		t.Fatalf("expected first column entries array, got %#v", firstColumn["entries"])
	}
	if len(firstEntries) != 2 {
		t.Fatalf("expected two first-column entries, got %#v", firstEntries)
	}
	firstEntry, ok := firstEntries[0].(map[string]any)
	if !ok {
		t.Fatalf("expected first entry object, got %#v", firstEntries[0])
	}
	if got := firstEntry["topic_id"]; got != "topic-refuge-id" {
		t.Fatalf("expected first entry topic_id, got %#v", got)
	}
	if got := firstEntry["topic_slug"]; got != "refuge" {
		t.Fatalf("expected first entry topic_slug, got %#v", got)
	}
	secondColumn, ok := columns[1].(map[string]any)
	if !ok {
		t.Fatalf("expected second column object, got %#v", columns[1])
	}
	secondEntries, ok := secondColumn["entries"].([]any)
	if !ok || len(secondEntries) != 1 {
		t.Fatalf("expected one second-column entry, got %#v", secondColumn["entries"])
	}
	secondEntry, ok := secondEntries[0].(map[string]any)
	if !ok || secondEntry["topic_id"] != "topic-tara-id" {
		t.Fatalf("expected second-column topic_id, got %#v", secondEntries[0])
	}
	if _, exists := record["columns[0].entries[0].topic_id"]; exists {
		t.Fatalf("did not expect raw indexed key in record: %#v", record)
	}
}

func TestParseFormPayloadIndexedNestedScalarCollapsesBlankDuplicate(t *testing.T) {
	form := url.Values{}
	form.Add("columns[0].entries[0].topic_id", "")
	form.Add("columns[0].entries[0].topic_id", "topic-refuge-id")

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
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
										"type": "string",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	columns := requireSliceValue(t, record, "columns")
	firstColumn := requireMapItem(t, columns, 0)
	entries := requireSliceValue(t, firstColumn, "entries")
	firstEntry := requireMapItem(t, entries, 0)
	if got := firstEntry["topic_id"]; got != "topic-refuge-id" {
		t.Fatalf("expected duplicate scalar collapse to keep selected value, got %#v", got)
	}
}

func TestParseFormPayloadCoercesIndexedArrayItems(t *testing.T) {
	form := url.Values{}
	form.Set("scores[0]", "1")
	form.Set("scores[1]", "2")
	form.Add("columns[0].weights[]", "3")
	form.Add("columns[0].weights[]", "4")

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	h := &contentEntryHandlers{}
	record, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"scores": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "integer",
				},
			},
			"columns": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"weights": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type": "integer",
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	scores, ok := record["scores"].([]any)
	if !ok || len(scores) != 2 {
		t.Fatalf("expected two scores, got %#v", record["scores"])
	}
	if first, firstOK := scores[0].(int); !firstOK || first != 1 {
		t.Fatalf("expected first score int 1, got %#v", scores[0])
	}
	if second, secondOK := scores[1].(int); !secondOK || second != 2 {
		t.Fatalf("expected second score int 2, got %#v", scores[1])
	}
	columns := requireSliceValue(t, record, "columns")
	firstColumn := requireMapItem(t, columns, 0)
	weights, ok := firstColumn["weights"].([]any)
	if !ok || len(weights) != 2 {
		t.Fatalf("expected two weights, got %#v", firstColumn["weights"])
	}
	if first, ok := weights[0].(int); !ok || first != 3 {
		t.Fatalf("expected first weight int 3, got %#v", weights[0])
	}
	if second, ok := weights[1].(int); !ok || second != 4 {
		t.Fatalf("expected second weight int 4, got %#v", weights[1])
	}
}

// A block editor submits its blocks as JSON, and its controls next to it.
func TestParseFormPayloadTakesListsFromTheirJSON(t *testing.T) {
	object := map[string]any{"type": "object"}
	schema := map[string]any{"type": "object", "properties": map[string]any{
		"blocks": map[string]any{"type": "array", "items": object},
		"body":   map[string]any{"type": "object", "properties": map[string]any{"blocks": map[string]any{"type": "array", "items": object}}},
		"tags":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"links":  map[string]any{"type": "array", "items": map[string]any{"type": "object", "properties": map[string]any{"label": map[string]any{"type": "string"}}}},
	}}
	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(url.Values{
		"blocks":                     {`[{"_type":"card","links":[{"label":"A"}]}]`},
		"blocks[0][title]":           {"A"},
		"blocks[0][links][0][label]": {"A"},
		"blocks[0].title":            {"A"},
		"body.blocks":                {`[]`},
		"body.blocks[0][points][0]":  {"A"},
		"tags":                       {""},
		"tags[]":                     {"news"},
		"links[0].label":             {"Home"},
	}.Encode()))
	payload, err := (&contentEntryHandlers{}).parseFormPayload(ctx, schema)
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	want := map[string]any{
		"blocks": []any{map[string]any{"_type": "card", "links": []any{map[string]any{"label": "A"}}}},
		"body":   map[string]any{"blocks": []any{}},
		"links":  []any{map[string]any{"label": "Home"}},
	}
	for name, value := range want {
		if !reflect.DeepEqual(payload[name], value) {
			t.Errorf("expected %s %#v, got %#v", name, value, payload[name])
		}
	}
	if len(payload) != 4 {
		t.Errorf("expected no other values than blocks, body, links and tags, got %#v", payload)
	}
}

func TestParseFormPayloadRejectsNestedAppendObjectFields(t *testing.T) {
	form := url.Values{}
	form.Set("columns[0].entries[].topic_id", "topic-refuge-id")

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	h := &contentEntryHandlers{}
	_, err := h.parseFormPayload(ctx, map[string]any{
		"type": "object",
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
										"type": "string",
									},
								},
							},
						},
					},
				},
			},
		},
	})
	if err == nil {
		t.Fatal("expected ambiguous nested append object field to be rejected")
	}
}

func TestParseFormPayloadMatchesFormgenSubmissionForNestedArraysBooleansAndAppendPaths(t *testing.T) {
	form := url.Values{}
	form.Set("published", "on")
	form.Set("columns[0].title", "Subjects")
	form.Set("columns[0].featured", "true")
	form.Set("columns[0].entries[0].topic_id", "topic-refuge-id")
	form.Set("columns[0].entries[0].topic_slug", "refuge")
	form.Add("columns[0].tags[]", "intro")
	form.Add("columns[0].tags[]", "featured")

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"published": map[string]any{"type": "boolean"},
			"columns": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title":    map[string]any{"type": "string"},
						"featured": map[string]any{"type": "boolean"},
						"tags": map[string]any{
							"type":  "array",
							"items": map[string]any{"type": "string"},
						},
						"entries": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"topic_id":   map[string]any{"type": "string"},
									"topic_slug": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
		},
	}

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	record, err := (&contentEntryHandlers{}).parseFormPayload(ctx, schema)
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}

	parsed := submission.ParseValues(model.FormModel{Fields: []model.Field{
		{Name: "published", Type: model.FieldTypeBoolean},
		{
			Name: "columns",
			Type: model.FieldTypeArray,
			Items: &model.Field{
				Type: model.FieldTypeObject,
				Nested: []model.Field{
					{Name: "title", Type: model.FieldTypeString},
					{Name: "featured", Type: model.FieldTypeBoolean},
					{
						Name: "tags",
						Type: model.FieldTypeArray,
						Items: &model.Field{
							Type: model.FieldTypeString,
						},
					},
					{
						Name: "entries",
						Type: model.FieldTypeArray,
						Items: &model.Field{
							Type: model.FieldTypeObject,
							Nested: []model.Field{
								{Name: "topic_id", Type: model.FieldTypeString},
								{Name: "topic_slug", Type: model.FieldTypeString},
							},
						},
					},
				},
			},
		},
	}}, form)
	if len(parsed.Issues) != 0 {
		t.Fatalf("formgen submission parse issues: %+v", parsed.Issues)
	}
	if !reflect.DeepEqual(record, map[string]any(parsed.Values)) {
		t.Fatalf("quickstart payload differs from formgen submission values\nquickstart=%#v\nformgen=%#v", record, parsed.Values)
	}
}

func TestParseFormPayloadDistinguishesBlankOmittedAndExplicitlyDeletedNestedRelationshipRows(t *testing.T) {
	form := url.Values{}
	form.Set("columns[0].entries[0].topic_id", "")
	form.Set("columns[0].entries[0]._delete", "on")
	form.Set("columns[0].entries[1].topic_slug", "tara")

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	record, err := (&contentEntryHandlers{}).parseFormPayload(ctx, map[string]any{
		"type": "object",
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
									"_delete":    map[string]any{"type": "boolean"},
									"topic_id":   map[string]any{"type": "string"},
									"topic_slug": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	columns := requireSliceValue(t, record, "columns")
	firstColumn := requireMapItem(t, columns, 0)
	entries := requireSliceValue(t, firstColumn, "entries")
	blankDeleted := requireMapItem(t, entries, 0)
	if topicID, exists := blankDeleted["topic_id"]; !exists || topicID != "" {
		t.Fatalf("expected blank submitted topic_id to remain present and blank, got %#v", blankDeleted)
	}
	if deleted, ok := blankDeleted["_delete"].(bool); !ok || !deleted {
		t.Fatalf("expected explicit delete sentinel to parse as true, got %#v", blankDeleted)
	}
	omitted := requireMapItem(t, entries, 1)
	if _, exists := omitted["topic_id"]; exists {
		t.Fatalf("expected omitted topic_id to remain absent, got %#v", omitted)
	}
	if got := omitted["topic_slug"]; got != "tara" {
		t.Fatalf("expected second row topic_slug, got %#v", got)
	}
}

func TestParseFormPayloadPreservesHiddenStringDeleteSentinel(t *testing.T) {
	form := url.Values{}
	form.Set("columns[0].entries[0]._delete", "true")
	form.Set("columns[0].entries[0].topic_id", "topic-tara-id")

	ctx := router.NewMockContext()
	ctx.On("Body").Return([]byte(form.Encode()))
	record, err := (&contentEntryHandlers{}).parseFormPayload(ctx, map[string]any{
		"type": "object",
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
									"_delete":  map[string]any{"type": "string"},
									"topic_id": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("parseFormPayload: %v", err)
	}
	columns := requireSliceValue(t, record, "columns")
	firstColumn := requireMapItem(t, columns, 0)
	entries := requireSliceValue(t, firstColumn, "entries")
	entry := requireMapItem(t, entries, 0)
	if got := entry["_delete"]; got != "true" {
		t.Fatalf("expected hidden string delete sentinel to remain true, got %#v", got)
	}
	if got := entry["topic_id"]; got != "topic-tara-id" {
		t.Fatalf("expected topic_id to remain present, got %#v", got)
	}
}
