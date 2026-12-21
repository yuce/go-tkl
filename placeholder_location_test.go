package tickle_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tickle "codeberg.org/yuce/go-tickle"
)

// Deferred placeholder resolution happens after the lexer has reached the end of
// the input, so there is no "current" position left to report. An error raised
// then used to be built without formatting its location into the message, which
// silently dropped the line and column that a placeholder error reported before
// resolution was deferred.
func TestPlaceholderErrorKeepsItsLocation(t *testing.T) {
	// The position is the one the lexer had reached when it noticed the problem,
	// which for a placeholder is just past its closing ")": "a: $(nope)" is 11
	// characters, so the error lands at column 11. These are the same positions
	// the errors carried before resolution was deferred; deferring it moved
	// where the error is raised, not what it points at.
	cases := []struct {
		name     string
		input    string
		wantLine int
		wantCol  int
	}{
		{
			"use site on the first line",
			"a: $(nope)\n",
			1, 11,
		},
		{
			// The third line, and the use site rather than the end of the file.
			"use site deep in the file",
			"first: 1\nsecond: 2\na: $(nope)\n",
			3, 11,
		},
		{
			"use site inside a nested map",
			"a: {b: $(nope)}\n",
			1, 15,
		},
		{
			"use site inside a list",
			"a: [$(nope), 1]\n",
			1, 12,
		},
		{
			// Reported at the self-referential definition, which is where the chain
			// was being followed.
			"a default that names itself",
			"x = $(x)\na: $(x)\n",
			1, 9,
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
			// The position must also be readable from the message alone, which is
			// what a caller that prints err.Error() sees.
			want := fmt.Sprintf("line %d, column %d", tt.wantLine, tt.wantCol)
			if !strings.Contains(err.Error(), want) {
				t.Errorf("message %q does not mention %q", err, want)
			}
		})
	}
}

// A "%" in text that came from the configuration must survive into the message.
// The position prefix is written with a format string, so a message passed to it
// as a format rather than as text would be mangled.
func TestPercentInErrorMessageSurvives(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"single percent in a key", "\"a%b\": 1\n\"a%b\": 2\n", "duplicate key: 'a%b'"},
		{"double percent in a key", "\"a%%b\": 1\n\"a%%b\": 2\n", "duplicate key: 'a%%b'"},
		{"percent in a value", "a: 1\na: 2\n", "duplicate key: 'a'"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			out := make(map[string]any)
			err := tickle.Parse([]byte(tt.input), out)
			if err == nil {
				t.Fatalf("expected an error, got %#v", out)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("message %q does not contain %q", err, tt.want)
			}
		})
	}
}
