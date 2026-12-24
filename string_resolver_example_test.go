package tkl_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yuce/go-tkl"
)

// TestStringResolverExample is the example from the specification of
// WithStringResolver.
func TestStringResolverExample(t *testing.T) {
	const sample = `placeholder_1 = "foo"
placeholder_2 = 38
placeholder_3 = 10s
placeholder_not_exist = true

value_1: $(placeholder_1)
value_2: $(placeholder_2)
value_3: $(placeholder_3)
value_4: $(placeholder_not_exist)
`
	values := map[string]string{
		"placeholder_1": "bar",
		"placeholder_2": "100",
		"placeholder_3": "12h",
	}
	m := map[string]any{}
	if err := tkl.Parse([]byte(sample), m, tkl.WithStringResolver(func(name string) (string, bool) {
		s, ok := values[name]
		return s, ok
	})); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := map[string]any{
		"value_1": "bar",
		"value_2": int64(100),
		"value_3": 12 * time.Hour,
		"value_4": true,
	}
	if len(m) != len(want) {
		t.Fatalf("got %d entries, want %d: %#v", len(m), len(want), m)
	}
	for k, want := range want {
		if got := m[k]; got != want {
			t.Errorf("m[%q] = %#v, want %#v", k, got, want)
		}
	}
}

// stringResolverFor builds a StringResolver from the given values.
func stringResolverFor(values map[string]string) tkl.StringResolver {
	return func(name string) (string, bool) {
		s, ok := values[name]
		return s, ok
	}
}

// TestStringResolverTypes checks the conversion of the resolver's answer to
// the value type it spells.
func TestStringResolverTypes(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		want  any
	}{
		{"signed integer", `a: $(n)`, "-42", int64(-42)},
		{"hex", `a: $(n)`, "0xff", uint64(0xff)},
		{"float", `a: $(n)`, "1.5", 1.5},
		{"exponent", `a: $(n)`, "1e3", float64(1000)},
		{"duration", `a: $(n)`, "10s", 10 * time.Second},
		{"size", `a: $(n)`, "2kb", uint64(2048)},
		{"bool true", `a: $(n)`, "true", true},
		{"bool false", `a: $(n)`, "false", false},
		{"quoted string", `a: $(n)`, `"12"`, "12"},
		{"bare word", `a: $(n)`, "hello", "hello"},
		{"list item", `a: [$(n)]`, "7", []any{int64(7)}},
		{"nested map", `a: {b: $(n)}`, "3", map[string]any{"b": int64(3)}},
		{"format string", `a: f"v=$(n)"`, "3", "v=3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := map[string]any{}
			err := tkl.Parse([]byte(tt.input), m, tkl.WithStringResolver(stringResolverFor(map[string]string{
				"n": tt.value,
			})))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(m["a"], tt.want) {
				t.Errorf("m[%q] = %#v, want %#v", "a", m["a"], tt.want)
			}
		})
	}
}

// TestStringResolverErrors checks the rejection of values a string resolver
// cannot provide.
func TestStringResolverErrors(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		value  string
		wantIn string
	}{
		{"map", `a: $(n)`, "{a: 1}", "maps and lists"},
		{"list", `a: $(n)`, "[1, 2]", "maps and lists"},
		{"map in format", `a: f"$(n)"`, "{a: 1}", "maps and lists"},
		{"empty", `a: $(n)`, "", "empty value"},
		{"two values", `a: $(n)`, "1 2", "a single value"},
		{"invalid literal", `a: $(n)`, "0xzz", "invalid hex number"},
		{"trailing junk", `a: $(n)`, "hello world", "a single value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := map[string]any{}
			err := tkl.Parse([]byte(tt.input), m, tkl.WithStringResolver(stringResolverFor(map[string]string{
				"n": tt.value,
			})))
			if err == nil {
				t.Fatalf("expected an error for value %q, got %#v", tt.value, m)
			}
			if !strings.Contains(err.Error(), tt.wantIn) {
				t.Errorf("error %q does not contain %q", err, tt.wantIn)
			}
		})
	}
}

// TestStringResolverMissing checks that a placeholder without a value is
// dropped, like with WithResolver, and that a default still applies.
func TestStringResolverMissing(t *testing.T) {
	// Missing: the entry is dropped.
	m := map[string]any{}
	err := tkl.Parse([]byte("a: $(x)\nb: 1\n"), m, tkl.WithStringResolver(stringResolverFor(nil)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m) != 1 || m["b"] != int64(1) {
		t.Errorf("the entry should be dropped, got %#v", m)
	}

	// A default applies when the resolver has no value.
	m = map[string]any{}
	err = tkl.Parse([]byte("x = 5\na: $(x)\n"), m, tkl.WithStringResolver(stringResolverFor(nil)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["a"] != int64(5) {
		t.Errorf("m[%q] = %#v, want %d", "a", m["a"], 5)
	}

	// The resolver takes precedence over a default.
	m = map[string]any{}
	err = tkl.Parse([]byte("x = 5\na: $(x)\n"), m, tkl.WithStringResolver(stringResolverFor(map[string]string{
		"x": "7",
	})))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["a"] != int64(7) {
		t.Errorf("m[%q] = %#v, want %d", "a", m["a"], 7)
	}
}
