package tickle_test

import (
	"reflect"
	"strings"
	"testing"

	"codeberg.org/yuce/go-tickle"
)

// parseQ parses input and fails the test if parsing reports an error.
func parseQ(t *testing.T, input string) map[string]any {
	t.Helper()
	out := make(map[string]any)
	if err := tickle.Parse([]byte(input), out); err != nil {
		t.Fatalf("unexpected error for %q: %v", input, err)
	}
	return out
}

// A quoted key is a single key: dots inside the quotes are part of the key and
// must not be taken for the nesting separator of a dotted key.
func TestQuotedKeyWithDotIsOneKey(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]any
	}{
		{
			"quoted key holding a dot",
			`"a.b": 1`,
			map[string]any{"a.b": int64(1)},
		},
		{
			"single quoted key holding a dot",
			`'a.b': 1`,
			map[string]any{"a.b": int64(1)},
		},
		{
			"several quoted keys holding dots",
			`"a.b": 1
"c.d": 2`,
			map[string]any{"a.b": int64(1), "c.d": int64(2)},
		},
		{
			"quoted key inside a map literal",
			`a: { "b.c": 1 }`,
			map[string]any{"a": map[string]any{"b.c": int64(1)}},
		},
		{
			"quoted key holding a dot and a map value",
			`"a": { "b.c": {z: 1} }`,
			map[string]any{"a": map[string]any{"b.c": map[string]any{"z": int64(1)}}},
		},
		{
			"quoted key holding several dots",
			`"a.b.c.d": 1`,
			map[string]any{"a.b.c.d": int64(1)},
		},
		{
			"quoted key holding adjacent dots",
			`"a..b": 1`,
			map[string]any{"a..b": int64(1)},
		},
		{
			"quoted key with a space still works",
			`"key 5": true`,
			map[string]any{"key 5": true},
		},
		{
			"bare dotted key is still nested",
			`a.b: 1`,
			map[string]any{"a": map[string]any{"b": int64(1)}},
		},
		{
			"bare dotted key merges",
			`a.b: 1
a.c: 2`,
			map[string]any{"a": map[string]any{"b": int64(1), "c": int64(2)}},
		},
		{
			"a quoted segment of a dotted key keeps its dot",
			`a."b.c": 1`,
			map[string]any{"a": map[string]any{"b.c": int64(1)}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseQ(t, tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("expected %#v, got %#v", tt.expected, got)
			}
		})
	}
}

// The §2 rules - a leaf key is never silently overwritten - must hold for a
// quoted key just as for a bare one, and a quoted key holding a dot must be
// able to merge like a nested key does.
func TestQuotedKeyDuplicateAndMerge(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedErr string
		expected    map[string]any
	}{
		{
			"the same quoted key twice",
			`"a.b": 1
"a.b": 2`,
			"duplicate key: 'a.b'",
			nil,
		},
		{
			"a quoted key and its bare prefix",
			`"a.b": 1
a.c: 2`,
			"",
			map[string]any{"a.b": int64(1), "a": map[string]any{"c": int64(2)}},
		},
		{
			"a quoted map merges into itself",
			`"a.b": {x: 1}
"a.b": {y: 2}`,
			"",
			map[string]any{"a.b": map[string]any{"x": int64(1), "y": int64(2)}},
		},
		{
			"a quoted key and a bare key of the same name clash on type",
			`"a": 1
a.b: 2`,
			"type error",
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			err := tickle.Parse([]byte(tt.input), out)
			if tt.expectedErr != "" {
				if err == nil {
					t.Fatalf("expected an error, got %#v", out)
				}
				if !strings.Contains(err.Error(), tt.expectedErr) {
					t.Errorf("expected an error containing %q, got %q", tt.expectedErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(out, tt.expected) {
				t.Errorf("expected %#v, got %#v", tt.expected, out)
			}
		})
	}
}

// A format string stored under a quoted key holding a dot must land in that one
// key rather than in a nested map, and must go through the same rules.
func TestQuotedKeyWithDotFormatString(t *testing.T) {
	t.Run("rendered into the single key", func(t *testing.T) {
		out := make(map[string]any)
		err := tickle.ParseWithResolver([]byte(`"a.b": f"$(v)"`), out, resolverFor("v"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := map[string]any{"a.b": "V_v"}
		if !reflect.DeepEqual(out, expected) {
			t.Errorf("expected %#v, got %#v", expected, out)
		}
	})

	t.Run("a duplicate of a quoted key holding a dot", func(t *testing.T) {
		out := make(map[string]any)
		err := tickle.ParseWithResolver([]byte(`"a.b": 1
"a.b": f"$(v)"`), out, resolverFor("v"))
		if err == nil {
			t.Fatalf("expected a duplicate key error, got %#v", out)
		}
		if !strings.Contains(err.Error(), "duplicate key: 'a.b'") {
			t.Errorf("expected a duplicate key error, got %q", err.Error())
		}
	})
}

// An empty key has no representation in the output map and used to crash the
// parser with a slice bounds panic; it is now an error.
func TestEmptyKeyIsAnError(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"quoted empty key", `"": 1`},
		{"single quoted empty key", `'': 1`},
		{"empty key with a map value", `"": {x: 1}`},
		{"empty key with a list value", `"": [1, 2]`},
		{"empty key inside a map literal", `x: { "": 1 }`},
		{"empty key twice", `"": 1
"": 2`},
		{"empty key in a nested dotted path", `a."" : 1`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			err := func() (err error) {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("parser panicked for %q: %v", tt.input, r)
					}
				}()
				return tickle.Parse([]byte(tt.input), out)
			}()
			if err == nil {
				t.Fatalf("expected an empty key error for %q, got %#v", tt.input, out)
			}
			if !strings.Contains(err.Error(), "empty key") {
				t.Errorf("expected an empty key error, got %q", err.Error())
			}
		})
	}
}

// An empty key is rejected the same way for a format string value.
func TestEmptyKeyFormatStringIsAnError(t *testing.T) {
	out := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(`"": f"$(v)"`), out, resolverFor("v"))
	if err == nil {
		t.Fatalf("expected an empty key error, got %#v", out)
	}
	if !strings.Contains(err.Error(), "empty key") {
		t.Errorf("expected an empty key error, got %q", err.Error())
	}
}
