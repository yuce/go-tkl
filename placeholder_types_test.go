package tickle_test

import (
	"testing"
)

// TestPlaceholderAllSupportedTypes verifies that every scalar type a Resolver
// may return is converted to the correct native Go value.
func TestPlaceholderAllSupportedTypes(t *testing.T) {
	values := map[string]any{
		"nil":     nil,
		"i8":      int8(-5),
		"i16":     int16(200),
		"i32":     int32(70000),
		"i64":     int64(-9000000000),
		"u":       uint(12),
		"u8":      uint8(255),
		"u16":     uint16(65535),
		"u32":     uint32(4000000000),
		"u64":     uint64(1 << 62),
		"f32":     float32(2.5),
		"f64":     float64(-0.75),
		"s":       "text",
		"b":       true,
	}

	input := `nil: $(nil)
i8: $(i8)
i16: $(i16)
i32: $(i32)
i64: $(i64)
u: $(u)
u8: $(u8)
u16: $(u16)
u32: $(u32)
u64: $(u64)
f32: $(f32)
f64: $(f64)
s: $(s)
b: $(b)`

	m := mustParseWithResolver(t, input, mapResolver(values))

	if m["nil"] != "" {
		t.Errorf("nil: expected empty string, got %v", m["nil"])
	}
	if m["i8"] != int64(-5) {
		t.Errorf("i8: expected int64(-5), got %v", m["i8"])
	}
	if m["i16"] != int64(200) {
		t.Errorf("i16: expected int64(200), got %v", m["i16"])
	}
	if m["i32"] != int64(70000) {
		t.Errorf("i32: expected int64(70000), got %v", m["i32"])
	}
	if m["i64"] != int64(-9000000000) {
		t.Errorf("i64: expected int64(-9000000000), got %v", m["i64"])
	}
	if m["u"] != uint64(12) {
		t.Errorf("u: expected uint64(12), got %v", m["u"])
	}
	if m["u8"] != uint64(255) {
		t.Errorf("u8: expected uint64(255), got %v", m["u8"])
	}
	if m["u16"] != uint64(65535) {
		t.Errorf("u16: expected uint64(65535), got %v", m["u16"])
	}
	if m["u32"] != uint64(4000000000) {
		t.Errorf("u32: expected uint64(4000000000), got %v", m["u32"])
	}
	if m["u64"] != uint64(1<<62) {
		t.Errorf("u64: expected uint64(2^62), got %v", m["u64"])
	}
	if m["f32"] != 2.5 {
		t.Errorf("f32: expected 2.5, got %v", m["f32"])
	}
	if m["f64"] != -0.75 {
		t.Errorf("f64: expected -0.75, got %v", m["f64"])
	}
	if m["s"] != "text" {
		t.Errorf("s: expected 'text', got %v", m["s"])
	}
	if m["b"] != true {
		t.Errorf("b: expected true, got %v", m["b"])
	}
}

// TestPlaceholderResolverNotCalledForLiterals verifies the resolver is only
// invoked for placeholders actually present in the input.
func TestPlaceholderResolverNotCalledForLiterals(t *testing.T) {
	called := false
	resolver := func(name string) (any, bool) {
		called = true
		return nil, false
	}

	input := `a: 1
b: "literal"`
	m := mustParseWithResolver(t, input, resolver)
	if m["a"] != int64(1) || m["b"] != "literal" {
		t.Errorf("unexpected result: %v", m)
	}
	if called {
		t.Error("resolver should not be called when there are no placeholders")
	}
}
