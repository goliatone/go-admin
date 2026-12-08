package templateview

import (
	"reflect"
	"testing"

	router "github.com/goliatone/go-router"
)

func TestNormalizeContextNumbersConvertsWholeFloatToInt64(t *testing.T) {
	input := map[string]any{
		"span": 6.0,
		"nested": map[string]any{
			"pending": 1.0,
		},
		"items": []any{
			2.0,
			2.5,
		},
		"areas": []map[string]any{
			{
				"widgets": []map[string]any{
					{"span": 12.0},
				},
			},
		},
	}

	outAny := NormalizeContextNumbers(input)
	out, ok := outAny.(map[string]any)
	if !ok {
		t.Fatalf("expected map output, got %T", outAny)
	}

	if _, spanOK := out["span"].(int64); !spanOK {
		t.Fatalf("expected span int64, got %T", out["span"])
	}
	nested, ok := out["nested"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested map, got %T", out["nested"])
	}
	if _, pendingOK := nested["pending"].(int64); !pendingOK {
		t.Fatalf("expected nested pending int64, got %T", nested["pending"])
	}
	items, ok := out["items"].([]any)
	if !ok {
		t.Fatalf("expected items slice, got %T", out["items"])
	}
	if _, itemOK := items[0].(int64); !itemOK {
		t.Fatalf("expected items[0] int64, got %T", items[0])
	}
	if _, itemOK := items[1].(float64); !itemOK {
		t.Fatalf("expected items[1] float64, got %T", items[1])
	}
	areas, ok := out["areas"].([]map[string]any)
	if !ok {
		t.Fatalf("expected areas []map[string]any, got %T", out["areas"])
	}
	widgets, ok := areas[0]["widgets"].([]map[string]any)
	if !ok {
		t.Fatalf("expected widgets []map[string]any, got %T", areas[0]["widgets"])
	}
	if _, widgetOK := widgets[0]["span"].(int64); !widgetOK {
		t.Fatalf("expected widgets[0].span int64, got %T", widgets[0]["span"])
	}
}

func TestNormalizeContextNumbersLeavesInputUntouched(t *testing.T) {
	build := func() map[string]any {
		return map[string]any{
			"span":   6.0,
			"ratio":  2.5,
			"labels": map[string]string{"created": "Created"},
			"nested": map[string]any{
				"pending": 1.0,
				"name":    "queue",
			},
			"items":   []any{2.0, 2.5, "three"},
			"classes": []string{"nav-item"},
			"areas": []map[string]any{
				{"widgets": []map[string]any{{"span": 12.0, "code": "stats"}}},
			},
			"static": map[string]any{"code": "static", "ratio": 0.5},
			"view":   router.ViewContext{"count": 3.0},
		}
	}
	want := map[string]any{
		"span":   int64(6),
		"ratio":  2.5,
		"labels": map[string]string{"created": "Created"},
		"nested": map[string]any{
			"pending": int64(1),
			"name":    "queue",
		},
		"items":   []any{int64(2), 2.5, "three"},
		"classes": []string{"nav-item"},
		"areas": []map[string]any{
			{"widgets": []map[string]any{{"span": int64(12), "code": "stats"}}},
		},
		"static": map[string]any{"code": "static", "ratio": 0.5},
		"view":   router.ViewContext{"count": int64(3)},
	}
	input := build()

	outAny := NormalizeContextNumbers(input)
	if !reflect.DeepEqual(input, build()) {
		t.Fatalf("expected input to remain untouched, got %#v", input)
	}
	if !reflect.DeepEqual(outAny, want) {
		t.Fatalf("expected normalized output %#v, got %#v", want, outAny)
	}
	out, ok := outAny.(map[string]any)
	if !ok {
		t.Fatalf("expected map output, got %T", outAny)
	}

	// Branches without whole-number floats are reused rather than copied.
	for _, key := range []string{"labels", "classes", "static"} {
		if !sameContainer(input[key], out[key]) {
			t.Fatalf("expected unchanged %q to be shared with the input", key)
		}
	}
	for _, key := range []string{"nested", "items", "areas", "view"} {
		if sameContainer(input[key], out[key]) {
			t.Fatalf("expected normalized %q to be a copy of the input", key)
		}
	}

	unchanged := map[string]any{"title": "Admin", "labels": map[string]string{"created": "Created"}}
	if !sameContainer(unchanged, NormalizeContextNumbers(unchanged)) {
		t.Fatalf("expected input without whole-number floats to be returned as-is")
	}
}

func sameContainer(a, b any) bool {
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	return av.Kind() == bv.Kind() && av.UnsafePointer() == bv.UnsafePointer()
}
