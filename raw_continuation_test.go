package tickle

import "testing"

// TestRawBlockContinuation covers backslash line continuations inside raw string
// blocks, and in particular their interaction with blank lines.
//
// The spec rule is that a line ending with a single backslash has the newline
// that follows it removed, merging it with the line below. A blank line is such
// a line: its content is empty, but merging into it still removes the newline,
// so the merged result is terminated by the *blank* line's own newline. A
// continuation across a blank line therefore loses exactly one newline, and the
// blank line is never a free separator.
func TestRawBlockContinuation(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "merged line below",
			src:  "k:\n~~~\nA\\\nB\n~~~\n",
			want: "AB\n",
		},
		{
			name: "chain of three",
			src:  "k:\n~~~\nA\\\nB\\\nC\n~~~\n",
			want: "ABC\n",
		},
		{
			name: "spec example",
			src:  "k:\n~~~\nThis is line 1.\\\nThis is line 2.\nAnd this is line 3.\\\n~~~\n",
			want: "This is line 1.This is line 2.\nAnd this is line 3.",
		},
		{
			name: "continuation merges into a blank line",
			src:  "k:\n~~~\nA\\\n\nB\n~~~\n",
			want: "A\nB\n",
		},
		{
			name: "continuation merges into a whitespace-only line",
			src:  "k:\n~~~\nA\\\n   \nB\n~~~\n",
			want: "A\nB\n",
		},
		{
			name: "one continuation consumes the following blank line only",
			src:  "k:\n~~~\nA\\\n\n\nB\n~~~\n",
			want: "A\n\nB\n",
		},
		{
			name: "two continuations separated by blank lines",
			src:  "k:\n~~~\nA\\\n\nB\\\n\nC\n~~~\n",
			want: "A\nB\nC\n",
		},
		{
			name: "continuation followed by a blank line ends the block content",
			src:  "k:\n~~~\nA\\\n\n~~~\n",
			want: "A\n",
		},
		{
			name: "continuation consuming two blank lines",
			src:  "k:\n~~~\nA\\\n\n\n~~~\n",
			want: "A\n\n",
		},
		{
			name: "continuation on the last content line",
			src:  "k:\n~~~\nA\\\n~~~\n",
			want: "A",
		},
		{
			name: "continuation on a line of its own",
			src:  "k:\n~~~\n\\\n~~~\n",
			want: "",
		},
		{
			name: "a blank line before a continuation is not merged",
			src:  "k:\n~~~\nA\n\\\nB\n~~~\n",
			want: "A\nB\n",
		},
		{
			name: "blank line between plain lines is preserved",
			src:  "k:\n~~~\nA\n\nB\n~~~\n",
			want: "A\n\nB\n",
		},
		{
			name: "continuation survives indentation stripping",
			src:  "k:\n~~~\n    A\\\n    B\n~~~\n",
			want: "AB\n",
		},
		{
			name: "continuation with the minimum indent taken from a later line",
			src:  "k:\n~~~\n    A\\\n  B\n~~~\n",
			want: "  AB\n",
		},
		{
			name: "continuation inside a tab-indented block",
			src:  "k:\n\t~~~\n\tA\\\n\tB\n\t~~~",
			want: "AB\n",
		},
		{
			name: "continuation with CRLF line endings",
			src:  "k:\r\n~~~\r\nA\\\r\n\r\nB\r\n~~~\r\n",
			want: "A\nB\n",
		},
		{
			name: "continuation with no newline at end of file",
			src:  "k:\n~~~\nA\\\n\nB\n~~~",
			want: "A\nB\n",
		},
		{
			name: "continuation with an indented closing delimiter",
			src:  "k:\n~~~\nA\\\n\n  B\n  ~~~\n",
			want: "A\n  B\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := map[string]any{}
			if err := Parse([]byte(tt.src), out); err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got := out["k"]; got != tt.want {
				t.Errorf("k = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRawBlockNonContinuation pins down the cases that must not merge lines.
func TestRawBlockNonContinuation(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "two trailing backslashes keep one and do not merge",
			src:  "k:\n~~~\nA\\\\\nB\n~~~\n",
			want: "A\\\nB\n",
		},
		{
			name: "two trailing backslashes before a blank line",
			src:  "k:\n~~~\nA\\\\\n\nB\n~~~\n",
			want: "A\\\n\nB\n",
		},
		{
			name: "three trailing backslashes keep two and continue",
			src:  "k:\n~~~\nA\\\\\\\nB\n~~~\n",
			want: "A\\\\\nB\n",
		},
		{
			name: "a backslash that does not end the line is literal",
			src:  "k:\n~~~\nA\\ B\nC\n~~~\n",
			want: "A\\ B\nC\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := map[string]any{}
			if err := Parse([]byte(tt.src), out); err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got := out["k"]; got != tt.want {
				t.Errorf("k = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRawBlockLeadingBlankLines checks that blank lines at the start of a block
// are preserved, as the spec requires, rather than being swallowed.
func TestRawBlockLeadingBlankLines(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"one leading blank line", "k:\n~~~\n\nA\n~~~\n", "\nA\n"},
		{"two leading blank lines", "k:\n~~~\n\n\nA\n~~~\n", "\n\nA\n"},
		{"leading blank between content lines", "k:\n~~~\n\nB\n\nA\n~~~\n", "\nB\n\nA\n"},
		{"only blank lines", "k:\n~~~\n\n\n~~~\n", "\n\n"},
		{"only whitespace-only lines", "k:\n~~~\n   \n   \n~~~\n", "\n\n"},
		{"empty block", "k:\n~~~\n~~~\n", "\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := map[string]any{}
			if err := Parse([]byte(tt.src), out); err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got := out["k"]; got != tt.want {
				t.Errorf("k = %q, want %q", got, tt.want)
			}
		})
	}
}
