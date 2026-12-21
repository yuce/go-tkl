package tickle_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	tickle "codeberg.org/yuce/go-tickle"
)

// TestLazyPlaceholderResolutionOrdering is §12 of REPORT_consistency.md: a plain
// placeholder used before its default value is defined must resolve exactly like
// one used after it.
func TestLazyPlaceholderResolutionOrdering(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected map[string]any
	}{
		{
			"definition before use",
			"source = \"www\"\na: $(source)\n",
			map[string]any{"a": "www"},
		},
		{
			"use before definition",
			"a: $(source)\nsource = \"www\"\n",
			map[string]any{"a": "www"},
		},
		{
			"chain whose definitions all come last",
			"a: $(b)\nb = $(c)\nc = 1\n",
			map[string]any{"a": int64(1)},
		},
		{
			"three-long chain, definitions last",
			"a: $(b)\nb = $(c)\nc = \"d\"\n",
			map[string]any{"a": "d"},
		},
		{
			"chain defined in reverse order",
			"k: $(a)\nb = $(c)\na = $(b)\nc = \"d\"\n",
			map[string]any{"k": "d"},
		},
		{
			"use inside a nested map",
			"a: {x: $(y)}\ny = \"def\"\n",
			map[string]any{"a": map[string]any{"x": "def"}},
		},
		{
			"use inside a list",
			"a: [$(x), 1]\nx = \"def\"\n",
			map[string]any{"a": []any{"def", int64(1)}},
		},
		{
			"a default value read by a format string",
			"a: f\"v=$(x)\"\nx = 5\n",
			map[string]any{"a": "v=5"},
		},
		{
			"a default that is a map, used after",
			"a: $(opts)\nopts = {k: 1}\n",
			map[string]any{"a": map[string]any{"k": int64(1)}},
		},
		{
			"a default that is a list, used before",
			"a: $(items)\nitems = [1, 2]\n",
			map[string]any{"a": []any{int64(1), int64(2)}},
		},
		{
			// A duration keeps its type, whatever the order of the definitions.
			"a default that is a duration",
			"a: $(t)\nt = 90s\n",
			map[string]any{"a": time.Duration(90 * time.Second)},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			if err := tickle.Parse([]byte(tt.input), out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(out, tt.expected) {
				t.Errorf("got %#v, want %#v", out, tt.expected)
			}
		})
	}
}

// TestLazyPlaceholderStillErrors confirms that deferring resolution did not turn
// a genuinely unresolved placeholder into a silent success.
func TestLazyPlaceholderStillErrors(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		expect string
	}{
		{
			"use with no definition and no resolver",
			"a: $(x)\n",
			"unresolved placeholder",
		},
		{
			"the error names the placeholder",
			"first: 1\nsecond: $(missing)\n",
			"missing",
		},
		{
			"a default that names itself",
			"x = $(x)\na: $(x)\n",
			"refers to itself",
		},
		{
			"a cycle between two defaults",
			"x = $(y)\ny = $(x)\na: $(x)\n",
			"refers to itself",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			err := tickle.Parse([]byte(tt.input), out)
			if err == nil {
				t.Fatalf("expected an error, got %#v", out)
			}
			if !strings.Contains(err.Error(), tt.expect) {
				t.Errorf("error %q does not mention %q", err, tt.expect)
			}
		})
	}
}

// TestLazyPlaceholderWithResolver checks that the resolver is still consulted
// first and that a missing value still drops its entry, whichever order the
// definitions are written in.
func TestLazyPlaceholderWithResolver(t *testing.T) {
	// The resolver is consulted first, before the defaults defined in the file.
	out := parseWith(t, "a: $(x)\nb: 2\n", resolverFor("x"))
	if out["a"] != "V_x" {
		t.Errorf("a = %v, want the resolver's value", out["a"])
	}

	// The resolver still wins over a default defined later in the file.
	out = parseWith(t, "a: $(x)\nx = \"D\"\n", resolverFor("x"))
	if out["a"] != "V_x" {
		t.Errorf("a = %v, want the resolver's value", out["a"])
	}

	// A value the resolver does not provide falls back to the default, wherever
	// the default is defined.
	out = parseWith(t, "a: $(x)\nx = \"D\"\n", resolverFor("OTHER"))
	if out["a"] != "D" {
		t.Errorf("a = %v, want the default \"D\"", out["a"])
	}
}
