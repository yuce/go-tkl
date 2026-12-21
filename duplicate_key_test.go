package tickle_test

import (
	"reflect"
	"strings"
	"testing"

	"codeberg.org/yuce/go-tickle"
)

// resolverFor builds a Resolver that answers the given names and reports every
// other placeholder as missing.
func resolverFor(names ...string) tickle.Resolver {
	known := make(map[string]any, len(names))
	for _, name := range names {
		known[name] = "V_" + name
	}
	return func(name string) (any, bool) {
		v, ok := known[name]
		return v, ok
	}
}

// parseWith expects the input to parse successfully and fails the test otherwise.
func parseWith(t *testing.T, input string, resolver tickle.Resolver) map[string]any {
	t.Helper()
	m := make(map[string]any)
	if err := tickle.ParseWithResolver([]byte(input), m, resolver); err != nil {
		t.Fatalf("unexpected error for %q: %v", input, err)
	}
	return m
}

// expectError expects the input to be rejected and checks that the message
// contains want.
func expectError(t *testing.T, input string, resolver tickle.Resolver, want string) {
	t.Helper()
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, resolver)
	if err == nil {
		t.Fatalf("expected an error for %q, got none (output: %#v)", input, m)
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error for %q:\n got: %v\nwant it to contain: %s", input, err, want)
	}
}

// TestDuplicateLeafKeyIsAlwaysAnError verifies that setting the same leaf key
// twice is an error whatever the value is. Before format strings were handled
// by the regular code path, a leaf key whose value was (or became) a format
// string silently overwrote the value it clashed with, or - when its own
// placeholder was missing - leaked the unrendered "$(name)" text into the
// output.
func TestDuplicateLeafKeyIsAlwaysAnError(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		missing bool // whether the resolver provides the placeholders used
	}{
		{
			"plain then format string",
			"a: {x: 1}\na: {x: f\"$(name)\"}",
			true,
		},
		{
			"format string then plain",
			"a: {x: f\"$(name)\"}\na: {x: 1}",
			true,
		},
		{
			"plain then format string with a missing placeholder",
			"a: {x: 1}\na: {x: f\"$(missing)\"}",
			false,
		},
		{
			"format string with a missing placeholder then plain",
			"a: {x: f\"$(missing)\"}\na: {x: 1}",
			false,
		},
		{
			"format string then format string",
			"a: {x: f\"$(one)\"}\na: {x: f\"$(two)\"}",
			true,
		},
		{
			"format string then string",
			"a: {x: f\"$(name)\"}\na: {x: \"s\"}",
			true,
		},
		{
			"string then format string",
			"a: {x: \"s\"}\na: {x: f\"$(name)\"}",
			true,
		},
		{
			"nested one level down",
			"a: {x: {y: 1}}\na: {x: {y: f\"$(name)\"}}",
			true,
		},
		{
			"dotted key against a nested literal map",
			"a: {x: {y: 1}}\na: {x.y: 2}",
			true,
		},
		{
			"nested literal map against a dotted key",
			"a: {x.y: 1}\na: {x: {y: 2}}",
			true,
		},
		{
			"dotted keys",
			"x.y: 1\nx.y: f\"$(name)\"",
			true,
		},
		{
			"dotted keys three levels deep",
			"a.b.c: 1\na.b.c: f\"$(name)\"",
			true,
		},
		{
			"top level",
			"a: 1\na: f\"$(name)\"",
			true,
		},
		{
			"top level, format string first",
			"a: f\"$(name)\"\na: 1",
			true,
		},
		{
			"top level, both format strings",
			"a: f\"$(one)\"\na: f\"$(two)\"",
			true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resolver := resolverFor("name", "one", "two")
			if !tc.missing {
				resolver = resolverFor()
			}
			expectError(t, tc.input, resolver, "duplicate key")
		})
	}
}

// TestDuplicateLeafKeyStillTypesMapsAndLists checks that the duplicate-key rule
// does not turn a genuine type clash into a duplicate key: a format string
// renders to a string, so it clashes with a list but not with a scalar.
func TestDuplicateLeafKeyStillTypesMapsAndLists(t *testing.T) {
	expectError(t, "a: [1]\na: f\"$(name)\"", resolverFor("name"), "type error")
	expectError(t, "a: {x: 1}\na: {x: [2]}", nil, "type error")
	expectError(t, "a: {x: {y: 1}}\na: {x: {y: {z: 2}}}", nil, "type error")
}

// TestMergedMapLeafKeysAreIndependent verifies that merging two maps only
// clashes on the leaves they share: {x.y: 1} followed by {x.z: 2} extends the
// map at x, exactly as {x: {y: 1}} followed by {x: {z: 2}} does.
func TestMergedMapLeafKeysAreIndependent(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected map[string]any
	}{
		{
			"dotted key extends the nested map",
			"x.y: 1\nx.z: 2",
			map[string]any{"x": map[string]any{"y": int64(1), "z": int64(2)}},
		},
		{
			"nested literal extends the nested map",
			"a: {x: {y: 1}}\na: {x: {z: 2}}",
			map[string]any{"a": map[string]any{"x": map[string]any{"y": int64(1), "z": int64(2)}}},
		},
		{
			"three levels deep",
			"a.b.c: 1\na.b.d: 2",
			map[string]any{"a": map[string]any{"b": map[string]any{"c": int64(1), "d": int64(2)}}},
		},
		{
			"nested literal and a dotted key in the same map",
			"a: {x: {y: 1}, x.z: 2}",
			map[string]any{"a": map[string]any{"x": map[string]any{"y": int64(1), "z": int64(2)}}},
		},
		{
			"dotted key against a nested literal across two statements",
			"a: {x: {y: 1}}\na: {x.z: 2}",
			map[string]any{"a": map[string]any{"x": map[string]any{"y": int64(1), "z": int64(2)}}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := mustParse(t, tc.input)
			if !mapsEqual(m, tc.expected) {
				t.Errorf("got %#v, want %#v", m, tc.expected)
			}
		})
	}
}

// TestMergedMapFormatStringLeafKeys verifies the format string counterpart of
// the rule above, which is the case that used to corrupt the output: the leaf
// keys are merged, and a format string whose placeholder is missing drops only
// its own entry.
func TestMergedMapFormatStringLeafKeys(t *testing.T) {
	t.Run("distinct leaves are merged", func(t *testing.T) {
		m := parseWith(t, "a: {x: {y: 1}}\na: {x: {z: f\"$(name)\"}}", resolverFor("name"))
		want := map[string]any{"a": map[string]any{"x": map[string]any{"y": int64(1), "z": "V_name"}}}
		if !mapsEqual(m, want) {
			t.Errorf("got %#v, want %#v", m, want)
		}
	})

	t.Run("dotted keys are merged", func(t *testing.T) {
		m := parseWith(t, "a.b.c: 1\na.b.d: f\"$(name)\"", resolverFor("name"))
		want := map[string]any{"a": map[string]any{"b": map[string]any{"c": int64(1), "d": "V_name"}}}
		if !mapsEqual(m, want) {
			t.Errorf("got %#v, want %#v", m, want)
		}
	})

	t.Run("a missing placeholder drops only its own entry", func(t *testing.T) {
		m := parseWith(t, "a: {y: 2}\na: {x: f\"$(missing)\"}", resolverFor())
		want := map[string]any{"a": map[string]any{"y": int64(2)}}
		if !mapsEqual(m, want) {
			t.Errorf("got %#v, want %#v", m, want)
		}
	})

	t.Run("a missing placeholder in a literal drops only its own entry", func(t *testing.T) {
		m := parseWith(t, "a: {y: 2, x: f\"$(missing)\"}", resolverFor())
		want := map[string]any{"a": map[string]any{"y": int64(2)}}
		if !mapsEqual(m, want) {
			t.Errorf("got %#v, want %#v", m, want)
		}
	})

	t.Run("a missing placeholder in a list drops only its own item", func(t *testing.T) {
		m := parseWith(t, "a: {l: [1, f\"$(missing)\"]}\na: {k: 2}", resolverFor())
		want := map[string]any{"a": map[string]any{"k": int64(2), "l": []any{int64(1)}}}
		if !mapsEqual(m, want) {
			t.Errorf("got %#v, want %#v", m, want)
		}
	})

	t.Run("a list is a leaf and cannot be merged", func(t *testing.T) {
		expectError(t, "a: {l: [1]}\na: {l: [2, 3]}", nil, "duplicate key")
	})

	t.Run("a missing placeholder drops a nested entry", func(t *testing.T) {
		m := parseWith(t, `a: {p: {y: 2}}
a: {p: {x: f"$(missing)"}}`, resolverFor())
		want := map[string]any{"a": map[string]any{"p": map[string]any{"y": int64(2)}}}
		if !mapsEqual(m, want) {
			t.Errorf("got %#v, want %#v", m, want)
		}
	})
}

// TestFormatStringIsRenderedOnceItIsStored checks that a format string is still
// rendered after it has been moved into a merged map, and that its resolved
// text ends up under the key it was written with.
func TestFormatStringIsRenderedOnceItIsStored(t *testing.T) {
	m := parseWith(t, `a: {x: 1}
a: {y: f"Hello $(name)!"}
a: {z: f"$(name) and $(name)"}`, resolverFor("name"))
	want := map[string]any{"a": map[string]any{
		"x": int64(1),
		"y": "Hello V_name!",
		"z": "V_name and V_name",
	}}
	if !mapsEqual(m, want) {
		t.Errorf("got %#v, want %#v", m, want)
	}
}

// mapsEqual compares two decoded configurations deeply.
func mapsEqual(got, want map[string]any) bool {
	return reflect.DeepEqual(got, want)
}
