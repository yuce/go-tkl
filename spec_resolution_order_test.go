package tickle_test

import (
	"reflect"
	"testing"

	tickle "codeberg.org/yuce/go-tickle"
)

// TestSpecResolutionOrderSentences asserts each new sentence of SPEC_tickle.md
// against the implementation.
func TestSpecResolutionOrderSentences(t *testing.T) {
	// "A default value may itself be a placeholder, which gives a chain of
	// defaults: a = $(b) / b = 1"
	out := map[string]any{}
	if err := tickle.Parse([]byte("a = $(b)\nb = 1\n"), out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("a chain of defaults must not produce configuration data, got %#v", out)
	}

	// "A default that names itself is an error."
	// The definition alone is not read, so it cannot error on its own; the error
	// comes when the default is used.
	for _, src := range []string{"x = $(x)\na: $(x)\n", "a: $(x)\nx = $(x)\n", "x = $(x)\ny = $(y)\nb: $(x)\n"} {
		if err := tickle.Parse([]byte(src), map[string]any{}); err == nil {
			t.Errorf("expected an error for %q", src)
		}
	}
	// A self-referential default that is never used is not an error.
	if err := tickle.Parse([]byte("x = $(x)\n"), map[string]any{}); err != nil {
		t.Errorf("an unused self-referential default should not error: %v", err)
	}

	// "The following configurations are equivalent" — the two spec blocks.
	blockA := "source = \"www\"\ncomponent: {\n    data_source: $(source)\n}\n"
	blockB := "component: {\n    data_source: $(source)\n}\nsource = \"www\"\n"
	gotA, gotB := map[string]any{}, map[string]any{}
	if err := tickle.Parse([]byte(blockA), gotA); err != nil {
		t.Fatalf("block A: %v", err)
	}
	if err := tickle.Parse([]byte(blockB), gotB); err != nil {
		t.Fatalf("block B: %v", err)
	}
	if !reflect.DeepEqual(gotA, gotB) {
		t.Errorf("the two spec blocks differ: %#v vs %#v", gotA, gotB)
	}
	if !reflect.DeepEqual(gotA, map[string]any{"component": map[string]any{"data_source": "www"}}) {
		t.Errorf("unexpected result: %#v", gotA)
	}

	// "This holds for a placeholder used on its own and for one embedded in a
	// format string, and for a chain of defaults: the definitions of a chain may
	// be written in any order."
	for _, tail := range []string{"x = 1\n", "b: 2\nx = 1\n"} {
		for _, src := range []string{"a: $(x)\n" + tail, "x = 1\n" + "a: $(x)\n"} {
			out := map[string]any{}
			if err := tickle.Parse([]byte(src), out); err != nil || out["a"] != int64(1) {
				t.Errorf("%q -> %v %#v", src, err, out)
			}
			// The same ordering, with the use embedded in a format string.
			srcF := "a: f\"$(x)\"\n" + tail
			out = map[string]any{}
			if err := tickle.Parse([]byte(srcF), out); err != nil || out["a"] != "1" {
				t.Errorf("format %q -> %v %#v", srcF, err, out)
			}
		}
	}

	// Every permutation of a three-long chain of defaults resolves.
	perms := [][]string{
		{"a = $(b)", "b = $(c)", "c = 1"},
		{"a = $(b)", "c = 1", "b = $(c)"},
		{"b = $(c)", "a = $(b)", "c = 1"},
		{"b = $(c)", "c = 1", "a = $(b)"},
		{"c = 1", "a = $(b)", "b = $(c)"},
		{"c = 1", "b = $(c)", "a = $(b)"},
	}
	for _, p := range perms {
		src := ""
		for _, line := range p {
			src += line + "\n"
		}
		src += "k: $(a)\n"
		out := map[string]any{}
		if err := tickle.Parse([]byte(src), out); err != nil || out["k"] != int64(1) {
			t.Errorf("%v -> %v %#v", p, err, out)
		}
	}
}
