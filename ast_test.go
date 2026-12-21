package tickle

import (
	"testing"
	"time"
)

func TestMapGetNotFound(t *testing.T) {
	m := newMap()
	m.index["key"] = 0
	m.Entries = append(m.Entries, &MapEntry{Key: "key", value: newStringValue("value", Location{})})

	// Test that get returns nil, false for non-existent key
	v, ok := m.get("nonexistent")
	if ok {
		t.Errorf("expected key 'nonexistent' not to exist, got %v", v)
	}
	if v != nil {
		t.Errorf("expected nil value, got %v", v)
	}
}

func TestValueToNativeAllTypes(t *testing.T) {
	loc := Location{Line: 1, Column: 1}

	tests := []struct {
		name   string
		val    *value
		expect any
	}{
		{"int64", newInt64Value(42, loc), int64(42)},
		{"uint64", newUint64Value(42, loc), uint64(42)},
		{"float64", newFloat64Value(3.14, loc), float64(3.14)},
		{"string", newStringValue("hello", loc), "hello"},
		{"bool true", newBoolValue(true, loc), true},
		{"bool false", newBoolValue(false, loc), false},
		{"map", newMapValue(newMap(), loc), map[string]any{}},
		{"list", newListValue(newList(), loc), []any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.val.toNative()
			if !equalAny(got, tt.expect) {
				t.Errorf("%s: expected %v (%T), got %v (%T)", tt.name, tt.expect, tt.expect, got, got)
			}
		})
	}
}

func TestValueToNativeUnknownType(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	// Create a value with an unknown valueType (99)
	v := &value{typ: 99, location: loc}
	got := v.toNative()
	if got != nil {
		t.Errorf("expected nil for unknown valueType, got %v", got)
	}
}

func equalAny(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	switch a := a.(type) {
	case int64:
		return b == int64(a)
	case uint64:
		return b == uint64(a)
	case float64:
		return b == float64(a)
	case string:
		return b == string(a)
	case bool:
		return b == bool(a)
	case map[string]any:
		bm, ok := b.(map[string]any)
		return ok && len(a) == len(bm)
	case []any:
		bl, ok := b.([]any)
		return ok && len(a) == len(bl)
	default:
		return false
	}
}

func TestGetDurationMultiplierAllCases(t *testing.T) {
	tests := []struct {
		suffix string
		expect int64
	}{
		{"ns", int64(1)},
		{"us", int64(1000)},
		{"ms", int64(1000000)},
		{"s", int64(1000000000)},
		{"m", int64(60000000000)},
		{"h", int64(3600000000000)},
	}

	for _, tt := range tests {
		t.Run(tt.suffix, func(t *testing.T) {
			got := getDurationMultiplier(tt.suffix)
			if int64(got) != tt.expect {
				t.Errorf("%s: expected %d, got %d", tt.suffix, tt.expect, int64(got))
			}
		})
	}
}

func TestGetDurationMultiplierUnknown(t *testing.T) {
	got := getDurationMultiplier("unknown")
	if got != 0 {
		t.Errorf("expected 0 for unknown suffix, got %d", got)
	}
}

func TestGetSizeMultiplierAllCases(t *testing.T) {
	tests := []struct {
		suffix string
		expect uint64
	}{
		{"kb", 1 << 10},
		{"mb", 1 << 20},
		{"gb", 1 << 30},
		{"tb", 1 << 40},
		{"pb", 1 << 50},
		{"eb", 1 << 60},
	}

	for _, tt := range tests {
		t.Run(tt.suffix, func(t *testing.T) {
			got := getSizeMultiplier(tt.suffix)
			if got != tt.expect {
				t.Errorf("%s: expected %d, got %d", tt.suffix, tt.expect, got)
			}
		})
	}
}

func TestGetSizeMultiplierUnknown(t *testing.T) {
	got := getSizeMultiplier("unknown")
	if got != 0 {
		t.Errorf("expected 0 for unknown suffix, got %d", got)
	}
}

func TestSplitDottedKey(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"key", []string{"key"}},
		{"key.sub", []string{"key", "sub"}},
		{"a.b.c", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := splitDottedKey(tt.input)
			if len(got) != len(tt.expected) {
				t.Errorf("%s: expected %v, got %v", tt.input, tt.expected, got)
				return
			}
			for i, v := range got {
				if v != tt.expected[i] {
					t.Errorf("%s[%d]: expected %q, got %q", tt.input, i, tt.expected[i], v)
				}
			}
		})
	}
}

func TestValidateKeyParts(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	tests := []struct {
		name    string
		parts   []string
		wantErr bool
	}{
		{"single key", []string{"key"}, false},
		{"nested keys", []string{"a", "b", "c"}, false},
		{"quoted key holding a dot", []string{"a.b"}, false},
		{"empty single key", []string{""}, true},
		{"empty nested key", []string{"a", "", "c"}, true},
		{"empty leaf", []string{"a", "b", ""}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateKeyParts(tt.parts, loc)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error for parts %q, got nil", tt.parts)
				}
				if err.Error() != "empty key" {
					t.Errorf("expected \"empty key\", got %q", err.Error())
				}
				return
			}
			if err != nil {
				t.Errorf("expected no error for parts %q, got %v", tt.parts, err)
			}
		})
	}
}

func TestListToNative(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	l := newList()
	l.append(newInt64Value(1, loc))
	l.append(newStringValue("two", loc))
	l.append(newBoolValue(true, loc))

	got := l.toNative()
	if len(got) != 3 {
		t.Fatalf("expected 3 items, got %d", len(got))
	}
	if got[0] != int64(1) {
		t.Errorf("item 0: expected int64(1), got %v", got[0])
	}
	if got[1] != "two" {
		t.Errorf("item 1: expected 'two', got %v", got[1])
	}
	if got[2] != true {
		t.Errorf("item 2: expected true, got %v", got[2])
	}
}

func TestListAppend(t *testing.T) {
	l := newList()
	loc := Location{Line: 1, Column: 1}
	l.append(newInt64Value(1, loc))
	l.append(newInt64Value(2, loc))

	if len(l.items) != 2 {
		t.Errorf("expected 2 items, got %d", len(l.items))
	}
}

func TestMergeMapSimple(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	dst := newMap()
	dst.Entries = append(dst.Entries, &MapEntry{Key: "a", value: newInt64Value(1, loc)})
	dst.index["a"] = 0

	src := newMap()
	src.Entries = append(src.Entries, &MapEntry{Key: "b", value: newInt64Value(2, loc)})
	src.index["b"] = 0

	err := mergeMap(dst, src, loc)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(dst.Entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(dst.Entries))
	}
}

func TestMergeMapDuplicateNonMap(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	dst := newMap()
	dst.Entries = append(dst.Entries, &MapEntry{Key: "b", value: newInt64Value(1, loc)})
	dst.index["b"] = 0

	src := newMap()
	src.Entries = append(src.Entries, &MapEntry{Key: "b", value: newInt64Value(2, loc)})
	src.index["b"] = 0

	err := mergeMap(dst, src, loc)
	if err == nil {
		t.Fatal("expected error for duplicate non-map key")
	}
	_, ok := err.(*DuplicateKeyError)
	if !ok {
		t.Errorf("expected DuplicateKeyError, got %T", err)
	}
}

func TestMergeMapTypeMismatch(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	dst := newMap()
	dst.Entries = append(dst.Entries, &MapEntry{Key: "b", value: newInt64Value(1, loc)})
	dst.index["b"] = 0

	src := newMap()
	src.Entries = append(src.Entries, &MapEntry{Key: "b", value: newStringValue("str", loc)})
	src.index["b"] = 0

	err := mergeMap(dst, src, loc)
	if err == nil {
		t.Fatal("expected error for type mismatch")
	}
	_, ok := err.(*TypeError)
	if !ok {
		t.Errorf("expected TypeError, got %T", err)
	}
}

func TestMergeMapNestedMaps(t *testing.T) {
	loc := Location{Line: 1, Column: 1}
	nested1 := newMap()
	nested1.Entries = append(nested1.Entries, &MapEntry{Key: "x", value: newInt64Value(1, loc)})
	nested1.index["x"] = 0

	nested2 := newMap()
	nested2.Entries = append(nested2.Entries, &MapEntry{Key: "y", value: newInt64Value(2, loc)})
	nested2.index["y"] = 0

	dst := newMap()
	dst.Entries = append(dst.Entries, &MapEntry{Key: "b", value: newMapValue(nested1, loc)})
	dst.index["b"] = 0

	src := newMap()
	src.Entries = append(src.Entries, &MapEntry{Key: "b", value: newMapValue(nested2, loc)})
	src.index["b"] = 0

	err := mergeMap(dst, src, loc)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	// Check that both x and y are present
	bVal, _ := dst.get("b")
	xVal, ok := bVal.m.get("x")
	if !ok {
		t.Error("expected x to be present after merge")
	}
	if xVal.int64 != 1 {
		t.Errorf("expected x=1, got %d", xVal.int64)
	}
	yVal, ok := bVal.m.get("y")
	if !ok {
		t.Error("expected y to be present after merge")
	}
	if yVal.int64 != 2 {
		t.Errorf("expected y=2, got %d", yVal.int64)
	}
}

func TestMapHas(t *testing.T) {
	m := newMap()
	m.index["key"] = 0
	m.Entries = append(m.Entries, &MapEntry{Key: "key", value: newStringValue("value", Location{})})

	if !m.has("key") {
		t.Error("expected key to exist")
	}
	if m.has("nonexistent") {
		t.Error("expected key to not exist")
	}
}

func TestNewMap(t *testing.T) {
	m := newMap()
	if m == nil {
		t.Fatal("expected non-nil map")
	}
	if len(m.Entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(m.Entries))
	}
}

func TestNewList(t *testing.T) {
	l := newList()
	if l == nil {
		t.Fatal("expected non-nil list")
	}
	if len(l.items) != 0 {
		t.Errorf("expected 0 items, got %d", len(l.items))
	}
}

func TestDurationMultiplierValues(t *testing.T) {
	if getDurationMultiplier("ns") != time.Nanosecond {
		t.Error("expected Nanosecond for ns")
	}
	if getDurationMultiplier("us") != time.Microsecond {
		t.Error("expected Microsecond for us")
	}
	if getDurationMultiplier("ms") != time.Millisecond {
		t.Error("expected Millisecond for ms")
	}
	if getDurationMultiplier("s") != time.Second {
		t.Error("expected Second for s")
	}
	if getDurationMultiplier("m") != time.Minute {
		t.Error("expected Minute for m")
	}
	if getDurationMultiplier("h") != time.Hour {
		t.Error("expected Hour for h")
	}
}
