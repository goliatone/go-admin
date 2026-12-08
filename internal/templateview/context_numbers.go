package templateview

import (
	"math"
	"reflect"
)

// NormalizeContextNumbers converts whole-number float64 values to int64
// recursively across maps/slices to avoid float artifacts in templates.
//
// The input is never mutated. View contexts routinely carry maps and slices
// shared across requests (host config, cached payloads), so containers are
// copied only along paths where a value changes and unchanged branches are
// returned as-is. Callers must use the returned value.
func NormalizeContextNumbers(value any) any {
	normalized, _ := normalizeNumbers(value)
	return normalized
}

// normalizeNumbers returns the normalized value and whether it differs from
// the input.
func normalizeNumbers(value any) (any, bool) {
	if typed, ok := value.(float64); ok {
		return normalizeWholeFloat(typed)
	}

	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Map:
		if out, changed := normalizeMapNumbers(rv); changed {
			return out.Interface(), true
		}
	case reflect.Slice:
		if out, changed := normalizeSliceNumbers(rv); changed {
			return out.Interface(), true
		}
	}
	return value, false
}

func normalizeWholeFloat(value float64) (any, bool) {
	if value == math.Trunc(value) && value >= math.MinInt64 && value <= math.MaxInt64 {
		return int64(value), true
	}
	return value, false
}

func normalizeMapNumbers(rv reflect.Value) (reflect.Value, bool) {
	mapType := rv.Type()
	if mapType.Key().Kind() != reflect.String || !mayHoldNumbers(mapType.Elem()) {
		return rv, false
	}
	var out reflect.Value
	iter := rv.MapRange()
	for iter.Next() {
		normalized, changed := normalizeElem(iter.Value(), mapType.Elem())
		if !changed {
			continue
		}
		if !out.IsValid() {
			out = reflect.MakeMapWithSize(mapType, rv.Len())
			entries := rv.MapRange()
			for entries.Next() {
				out.SetMapIndex(entries.Key(), entries.Value())
			}
		}
		out.SetMapIndex(iter.Key(), normalized)
	}
	if !out.IsValid() {
		return rv, false
	}
	return out, true
}

func normalizeSliceNumbers(rv reflect.Value) (reflect.Value, bool) {
	sliceType := rv.Type()
	if !mayHoldNumbers(sliceType.Elem()) {
		return rv, false
	}
	var out reflect.Value
	for idx := range rv.Len() {
		normalized, changed := normalizeElem(rv.Index(idx), sliceType.Elem())
		if !changed {
			continue
		}
		if !out.IsValid() {
			out = reflect.MakeSlice(sliceType, rv.Len(), rv.Len())
			reflect.Copy(out, rv)
		}
		out.Index(idx).Set(normalized)
	}
	if !out.IsValid() {
		return rv, false
	}
	return out, true
}

// normalizeElem normalizes a container element and reports a change only when
// the result can be stored in the container's element type.
func normalizeElem(elem reflect.Value, elemType reflect.Type) (reflect.Value, bool) {
	normalized, changed := normalizeNumbers(elem.Interface())
	if !changed {
		return reflect.Value{}, false
	}
	normalizedValue := reflect.ValueOf(normalized)
	if !normalizedValue.IsValid() || !normalizedValue.Type().AssignableTo(elemType) {
		return reflect.Value{}, false
	}
	return normalizedValue, true
}

// mayHoldNumbers reports whether container elements of type t can change:
// interfaces may hold a whole-number float64 and accept the int64 result, and
// nested maps/slices may be normalized. Typed leaves (string, float64, ...)
// cannot change, so their containers are skipped without walking them.
func mayHoldNumbers(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface, reflect.Map, reflect.Slice:
		return true
	default:
		return false
	}
}
