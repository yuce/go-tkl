package tickle_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tickle "codeberg.org/yuce/go-tickle"
)

// Format strings are rendered after the whole file has been read, so there is no
// lexer position left to report at that point. An error raised from a format
// string used to be reported at the end of the input - wherever the lexer had
// reached - rather than at the format string's own position. The location the
// format string was read at is recorded with it, and every error about it now
// reports that location.
func TestFormatErrorReportsFormatStringLocation(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantLine int
		wantCol  int
	}{
		{
			// The exact case from REPORT_consistency.md: a format string on
			// line 1 of a 3-line file used to report the end of input.
			"quoted form deep in the file",
			"first: 1\nsecond: 2\na: f\"v=$(nope)\"\n",
			3, 4,
		},
		{
			"pipe form",
			"first: 1\na: f| v=$(nope)\nb: 3\n",
			2, 4,
		},
		{
			"raw block form, reported at the f~~~ line",
			"first: 1\na: f~~~\n  v=$(nope)\n~~~\nb: 3\n",
			2, 4,
		},
		{
			"single quoted form",
			"first: 1\na: f'v=$(nope)'\nb: 3\n",
			2, 4,
		},
		{
			"the format string is not the last entry",
			"a: f\"v=$(nope)\"\nb: 2\nc: 3\n",
			1, 4,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			err := tickle.Parse([]byte(tt.input), out)
			if err == nil {
				t.Fatalf("expected an error, got %#v", out)
			}
			pe, ok := errors.AsType[*tickle.ParseError](err)
			if !ok {
				t.Fatalf("expected *tickle.ParseError, got %T: %v", err, err)
			}
			if pe.Location.Line != tt.wantLine || pe.Location.Column != tt.wantCol {
				t.Errorf("Location = %d:%d, want %d:%d (%v)",
					pe.Location.Line, pe.Location.Column, tt.wantLine, tt.wantCol, err)
			}
			// The position must also be readable from the message alone, and
			// the message must still name the offending placeholder.
			want := fmt.Sprintf("line %d, column %d", tt.wantLine, tt.wantCol)
			if !strings.Contains(err.Error(), want) {
				t.Errorf("message %q does not mention %q", err, want)
			}
			if !strings.Contains(err.Error(), "$(nope)") {
				t.Errorf("message %q does not name the placeholder", err)
			}
		})
	}
}

// A resolver value of the wrong kind for a format string is reported at the
// format string's position too, not at the end of the input.
func TestFormatTypeClashErrorReportsFormatStringLocation(t *testing.T) {
	input := "first: 1\na: f\"v=$(m)\"\nb: 3\n"
	out := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), out, func(name string) (any, bool) {
		if name == "m" {
			return []any{1, 2}, true
		}
		return nil, false
	})
	if err == nil {
		t.Fatalf("expected an error, got %#v", out)
	}
	pe, ok := errors.AsType[*tickle.ParseError](err)
	if !ok {
		t.Fatalf("expected *tickle.ParseError, got %T: %v", err, err)
	}
	if pe.Location.Line != 2 || pe.Location.Column != 4 {
		t.Errorf("Location = %d:%d, want 2:4 (%v)", pe.Location.Line, pe.Location.Column, err)
	}
	if !strings.Contains(err.Error(), `"m"`) {
		t.Errorf("message %q does not name the placeholder", err)
	}
}
