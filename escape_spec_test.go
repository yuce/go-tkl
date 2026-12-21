package tickle_test

import (
	"strings"
	"testing"

	"codeberg.org/yuce/go-tickle"
)

// escape_spec_test.go asserts the escape rules stated in SPEC_tickle.md:
// the only backslash escapes in a quoted string are \\n, \\t, \\r and the
// escapes of the quote characters themselves. Any other escape is an error
// rather than a silent drop of the backslash.

func TestEscapeSpecValid(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"newline", `a: "\n"`, "\n"},
		{"tab", `a: "\t"`, "\t"},
		{"carriage return", `a: "\r"`, "\r"},
		{"backslash", `a: "\\"`, `\`},
		{"double quote in single-quoted string", `a: "\""`, `"`},
		{"single quote in double-quoted string", `a: "'"`, `'`},
		{"single quote in single-quoted string", `a: '\''`, `'`},
		{"all escapes at once", `a: "\n\t\r\"\\"`, "\n\t\r\"\\"},
		{"single-quoted", `a: 'say "hi"'`, `say "hi"`},
		{"no escape is an error only via backslash", `a: "plain"`, "plain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mustParse(t, tt.src)
			if m["a"] != tt.want {
				t.Errorf("got %q, want %q", m["a"], tt.want)
			}
		})
	}
}

func TestEscapeSpecInvalid(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"q", `a: "x\qy"`},
		{"x", `a: "path\xto\xfile"`},
		{"dollar", `a: "\$(x)"`},
		{"backslash-q in format string", `a: f"x\qy $(k) "`},
		{"backslash-x in single-quoted string", `a: 'x\qy'`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := make(map[string]any)
			err := tickle.Parse([]byte(tt.src), m)
			if err == nil {
				t.Fatalf("expected error for %q, got %#v", tt.src, m)
			}
			if !strings.Contains(err.Error(), "invalid escape sequence") {
				t.Errorf("expected 'invalid escape sequence' error for %q, got %v", tt.src, err)
			}
		})
	}
}

// A backslash before $( is only an escape in a quoted format string; in a
// plain string \$ is an invalid escape like any other.
func TestEscapeDollarOnlyInFormatStrings(t *testing.T) {
	t.Run("plain string", func(t *testing.T) {
		m := make(map[string]any)
		err := tickle.Parse([]byte(`a: "\$(x)"`), m)
		if err == nil {
			t.Fatal("expected error for \\$ in a plain string")
		}
	})
	t.Run("quoted format string", func(t *testing.T) {
		m := mustParseWithResolver(t, `a: f"\$(x) $(x)"`, mapResolver(map[string]any{
			"x": "V",
		}))
		if m["a"] != `$(x) V` {
			t.Errorf("got %q, want %q", m["a"], `$(x) V`)
		}
	})
}
