package openviking

import "testing"

func testMapValue[V any](t *testing.T, m map[string]V, key string) V {
	t.Helper()
	v, ok := m[key]
	if !ok {
		t.Fatalf("missing map key %q", key)
	}
	return v
}

func testMapObj(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	raw := testMapValue(t, m, key)
	obj, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("map key %q has type %T, want map[string]any", key, raw)
	}
	return obj
}

func testMapSlice(t *testing.T, m map[string]any, key string) []any {
	t.Helper()
	raw := testMapValue(t, m, key)
	arr, ok := raw.([]any)
	if !ok {
		t.Fatalf("map key %q has type %T, want []any", key, raw)
	}
	return arr
}
