package tkl_test

import (
	"testing"

	"github.com/yuce/go-tkl"
)

// TestPlaceholderSliceValue verifies that a Resolver may return a slice, which
// becomes a Tickle list. This includes the exact []any type, typed slices and
// nested containers.
func TestPlaceholderSliceValue(t *testing.T) {
	input := `l: $(l)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"l": []any{int64(1), "two", true, 3.5},
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{"l": []any{int64(1), "two", true, 3.5}}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

func TestPlaceholderEmptySliceValue(t *testing.T) {
	input := `l: $(l)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"l": []any{},
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{"l": []any{}}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

// TestPlaceholderNilSliceValue verifies that a nil slice is treated as an
// empty list rather than an unsupported value.
func TestPlaceholderNilSliceValue(t *testing.T) {
	input := `l: $(l)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"l": []any(nil),
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{"l": []any{}}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

func TestPlaceholderTypedSliceValue(t *testing.T) {
	input := `ints: $(ints)
strs: $(strs)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"ints": []int{1, 2, 3},
		"strs": []string{"a", "b"},
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{
		"ints": []any{int64(1), int64(2), int64(3)},
		"strs": []any{"a", "b"},
	}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

func TestPlaceholderNestedContainerValue(t *testing.T) {
	input := `l: $(l)
m: $(m)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"l": []any{[]any{int64(1), int64(2)}, []any{"a"}},
		"m": map[string]any{
			"x": int64(1),
			"y": []any{map[string]any{"z": "deep"}},
		},
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{
		"l": []any{
			[]any{int64(1), int64(2)},
			[]any{"a"},
		},
		"m": map[string]any{
			"x": int64(1),
			"y": []any{map[string]any{"z": "deep"}},
		},
	}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

// TestPlaceholderMapValue verifies that a Resolver may return a map, which
// becomes a Tickle map.
func TestPlaceholderMapValue(t *testing.T) {
	input := `m: $(m)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"m": map[string]any{
			"a": int64(1),
			"b": "two",
		},
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{"m": map[string]any{"a": int64(1), "b": "two"}}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

func TestPlaceholderEmptyMapValue(t *testing.T) {
	input := `m: $(m)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"m": map[string]any{},
	})))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{"m": map[string]any{}}
	if !isEqual(m, target) {
		t.Fatalf("expected %v, got %v", target, m)
	}
}

// TestPlaceholderSliceInList tests the exact scenario from the bug report: a
// slice resolved for a placeholder used inside a list written with pipe
// syntax.
func TestPlaceholderSliceInPipeList(t *testing.T) {
	input := `
p1 = [
	| foo
]

value: {
	inner: $(p1)
}
`
	m := map[string]any{}
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(func(name string) (any, bool) {
		if name == "p1" {
			return []any{}, true
		}
		return nil, false
	}))
	if err != nil {
		t.Fatal(err)
	}
	value, ok := m["value"].(map[string]any)
	if !ok {
		t.Fatalf("expected m[value] to be a map, got %#v", m["value"])
	}
	if _, ok := value["inner"].([]any); !ok {
		t.Fatalf("expected m[value][inner] to be a list, got %#v", value["inner"])
	}
}

// TestPlaceholderUnsupportedElementError verifies that a slice whose elements
// have an unsupported type is reported as an error.
func TestPlaceholderUnsupportedElementError(t *testing.T) {
	input := `l: $(l)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"l": []any{int64(1), struct{ A int }{1}},
	})))
	if err == nil {
		t.Fatal("expected error for unsupported slice element type")
	}
}

// TestPlaceholderNonStringKeyMapError verifies that a map with non-string keys
// is reported as an error.
func TestPlaceholderNonStringKeyMapError(t *testing.T) {
	input := `m: $(m)`
	m := make(map[string]any)
	err := tkl.Parse([]byte(input), m, tkl.WithResolver(mapResolver(map[string]any{
		"m": map[int]string{1: "a"},
	})))
	if err == nil {
		t.Fatal("expected error for map with non-string keys")
	}
}
