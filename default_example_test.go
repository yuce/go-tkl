package tickle_test

import (
	"reflect"
	"testing"

	"codeberg.org/yuce/go-tickle"
)

// The example in SPEC_tickle.md, "Default Placeholder Values", is asserted
// literally here: the code block, the prose result, and the claim that a
// placeholder definition is not configuration data.
func TestSpecDefaultPlaceholderExample(t *testing.T) {
	const src = "source = \"www\"\n\ncomponent: {\n    data_source: $(source)\n}\n"

	out := make(map[string]any)
	if err := tickle.Parse([]byte(src), out); err != nil {
		t.Fatalf("the spec example must parse, got %v", err)
	}

	want := map[string]any{
		"component": map[string]any{
			"data_source": "www",
		},
	}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("got %#v, want %#v", out, want)
	}

	// "The `source` key is a placeholder definition, not configuration data,
	// so it does not appear in the resulting configuration."
	if _, exists := out["source"]; exists {
		t.Errorf("`source` leaked into the result: %#v", out)
	}
	if len(out) != 1 {
		t.Errorf("expected exactly one top-level key, got %d: %#v", len(out), out)
	}
}

// "$(source) will be replaced with \"www\"" — the quotes in the default make
// it a string, so the substituted value keeps the string type.
func TestSpecDefaultPlaceholderValueIsQuotedString(t *testing.T) {
	out := make(map[string]any)
	if err := tickle.Parse([]byte("v = \"www\"\nk: $(v)\n"), out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, ok := out["k"].(string)
	if !ok {
		t.Fatalf("k = %#v (%T), want a string", out["k"], out["k"])
	}
	if got != "www" {
		t.Errorf("k = %q, want \"www\"", got)
	}
}

// The example is written with the placeholder definition first, but the ordering
// does not matter: placeholders are resolved once the whole file has been read,
// so a use before its definition works just as well (§12 of
// REPORT_consistency.md).
func TestSpecDefaultPlaceholderExampleInEitherOrder(t *testing.T) {
	for _, tt := range []struct {
		name string
		src  string
	}{
		{
			"definition before use, as in the spec example",
			"source = \"www\"\ncomponent: { data_source: $(source) }\n",
		},
		{
			"use before definition",
			"component: { data_source: $(source) }\nsource = \"www\"\n",
		},
		{
			"use in the middle",
			"first: 1\ncomponent: { data_source: $(source) }\nsource = \"www\"\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			if err := tickle.Parse([]byte(tt.src), out); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			comp, ok := out["component"].(map[string]any)
			if !ok {
				t.Fatalf("component is %T, want a map: %#v", out["component"], out)
			}
			if got := comp["data_source"]; got != "www" {
				t.Errorf("data_source = %v, want \"www\"", got)
			}
		})
	}
}
