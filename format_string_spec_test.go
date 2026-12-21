package tickle_test

import (
	"strings"
	"testing"

	"codeberg.org/yuce/go-tickle"
)

// TestSpecFormatStringPrefixIsLowercase asserts the spec rule that only the
// lowercase "f" introduces a format string (§13).
func TestSpecFormatStringPrefixIsLowercase(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"double quoted", `x = 1` + "\n" + `a: F"$(x)"`},
		{"single quoted", `x = 1` + "\n" + `a: F'$(x)'`},
		{"pipe", `x = 1` + "\n" + `a: F| $(x)`},
		{"raw block", `x = 1` + "\n" + "a: F~~~\n  $(x)\n~~~"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err == nil {
				t.Errorf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
		})
	}
}

// TestSpecFIsStillABareKey asserts the corollary: F remains an ordinary key.
func TestSpecFIsStillABareKey(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  map[string]any
	}{
		{"F key", "F: 1", map[string]any{"F": int64(1)}},
		{"f key", "f: 1", map[string]any{"f": int64(1)}},
		{"file key", "file: 1", map[string]any{"file": int64(1)}},
		{"F nested", "a: {F: 2}", map[string]any{"a": map[string]any{"F": int64(2)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if !equalMaps(m, tc.want) {
				t.Errorf("for %q:\n got: %#v\nwant: %#v", tc.input, m, tc.want)
			}
		})
	}
}

// TestSpecFormatStringNeedsPlaceholder asserts that a format string with no
// placeholder is an error rather than a plain string.
func TestSpecFormatStringNeedsPlaceholder(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"double quoted", `a: f"hello"`},
		{"single quoted", `a: f'hello'`},
		{"pipe", `a: f| hello`},
		{"raw block", "a: f~~~\n  hello\n~~~"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			err := tickle.Parse([]byte(tc.input), m)
			if err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
			if !strings.Contains(err.Error(), "format string contains no placeholder") {
				t.Errorf("error for %q: got %v, want the no-placeholder message", tc.input, err)
			}
		})
	}
}

// TestSpecQuotedFormatEscape asserts that \$ escapes the placeholder introducer
// in a double-quoted, single-quoted and pipe-style format string.
func TestSpecQuotedFormatEscape(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"double quoted", `x = "V"` + "\n" + `a: f"\$(x) $(x)"`, `$(x) V`},
		{"single quoted", `x = "V"` + "\n" + `a: f'\$(x) $(x)'`, `$(x) V`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if m["a"] != tc.want {
				t.Errorf("for %q:\n got: %#v\nwant: %#v", tc.input, m["a"], tc.want)
			}
		})
	}

	t.Run("an escaped form alone has no placeholder", func(t *testing.T) {
		m := make(map[string]any)
		err := tickle.Parse([]byte(`a: f"\$(x)"`), m)
		if err == nil {
			t.Fatalf("expected an error, got none (output: %#v)", m)
		}
		if !strings.Contains(err.Error(), "format string contains no placeholder") {
			t.Errorf("got %v, want the no-placeholder message", err)
		}
	})
}

// TestSpecPipeFormatHasNoEscape records that the pipe form does not honour the
// \$ escape, so a backslash is kept literally.
func TestSpecPipeFormatHasNoEscape(t *testing.T) {
	m := make(map[string]any)
	src := `x = "V"` + "\n" + `a: f| \$(x) $(x)`
	if err := tickle.Parse([]byte(src), m); err != nil {
		t.Fatalf("unexpected error for %q: %v", src, err)
	}
	if m["a"] != `\V V` {
		t.Errorf("got %#v, want %#v", m["a"], `\V V`)
	}
}

// TestSpecRawFormatBackslashIsLiteral asserts that a backslash is not an escape
// character in a raw format string block, so \$ cannot produce a literal $(.
func TestSpecRawFormatBackslashIsLiteral(t *testing.T) {
	x := `x = "V"` + "\n"

	t.Run("backslash stays and the placeholder renders", func(t *testing.T) {
		m := make(map[string]any)
		src := x + "a: f~~~\n  \\$(x) $(x)\n~~~"
		if err := tickle.Parse([]byte(src), m); err != nil {
			t.Fatalf("unexpected error for %q: %v", src, err)
		}
		if m["a"] != `\V V`+"\n" {
			t.Errorf("got %#v, want %#v", m["a"], `\V V`+"\n")
		}
	})

	t.Run("an unrelated backslash is literal", func(t *testing.T) {
		m := make(map[string]any)
		src := x + "a: f~~~\n  a\\b $(x)\n~~~"
		if err := tickle.Parse([]byte(src), m); err != nil {
			t.Fatalf("unexpected error for %q: %v", src, err)
		}
		if m["a"] != `a\b V`+"\n" {
			t.Errorf("got %#v, want %#v", m["a"], `a\b V`+"\n")
		}
	})

	t.Run("a backslash never cancels the placeholder", func(t *testing.T) {
		// The placeholder is still resolved, which is the observable proof that
		// the backslash did not escape it.
		m := make(map[string]any)
		src := `name = "N"` + "\n" + "a: f~~~\n  \\$(name)\n~~~"
		if err := tickle.Parse([]byte(src), m); err != nil {
			t.Fatalf("unexpected error for %q: %v", src, err)
		}
		if m["a"] != `\N`+"\n" {
			t.Errorf("got %#v, want %#v", m["a"], `\N`+"\n")
		}
	})
}

// TestSpecRawFormatCannotEscape is the direct statement of the rule: a raw
// format block has no escape for $(, unlike the quoted forms.
func TestSpecRawFormatCannotEscape(t *testing.T) {
	x := `x = "V"` + "\n"
	src := x + "a: f~~~\n  \\$(x) $(x)\n~~~"
	m := make(map[string]any)
	if err := tickle.Parse([]byte(src), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(m["a"].(string), "V V") && strings.HasPrefix(m["a"].(string), `$(x)`) {
		t.Errorf("a raw block escaped \\$(, but the spec says it cannot: %#v", m["a"])
	}
	if m["a"].(string) != `\V V`+"\n" {
		t.Errorf("got %#v, want %#v", m["a"], `\V V`+"\n")
	}
}

func equalMaps(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range b {
		got, ok := a[k]
		if !ok {
			return false
		}
		gm, ok1 := got.(map[string]any)
		bm, ok2 := v.(map[string]any)
		if ok1 && ok2 {
			if !equalMaps(gm, bm) {
				return false
			}
			continue
		}
		if got != v {
			return false
		}
	}
	return true
}
