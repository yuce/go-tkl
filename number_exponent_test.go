package tickle_test

import (
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

// TestFloatExponent verifies that a number may be written with an exponent, so
// that the syntax "If a number has a 'dot' in it, then it's a floating point
// number" is extended with the exponent notation that Marshal itself emits
// (REPORT_consistency.md §5). Before the fix `1e3` was a syntax error, which
// also made it impossible to round-trip Marshal's own float output.
func TestFloatExponent(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  any
	}{
		{"positive exponent", "a: 1e3", float64(1000)},
		{"uppercase exponent", "a: 1E3", float64(1000)},
		{"plus sign in exponent", "a: 1e+3", float64(1000)},
		{"minus sign in exponent", "a: 1e-3", float64(0.001)},
		{"mantissa with dot", "a: 1.5e3", float64(1500)},
		{"mantissa with dot and negative exponent", "a: 1.5E-2", float64(0.015)},
		{"large exponent", "a: 2e10", float64(2e10)},
		{"zero mantissa", "a: 0e0", float64(0)},
		{"unit exponent", "a: 5e0", float64(5)},
		{"signed number", "a: -1e3", float64(-1000)},
		{"plus signed number", "a: +1e3", float64(1000)},
		{"smallest subnormal", "a: 5e-324", float64(5e-324)},
		// Exponents appear in every position a number is valid.
		{"in a list", "a: [1e3, 2]", []any{float64(1000), int64(2)}},
		{"in a nested map", "a: {b: 1e3}", map[string]any{"b": float64(1000)}},
		{"in a dotted key", "a.b: 1e3", map[string]any{"b": float64(1000)}},
		{"as a default value", "x = 1e3\na: $(x)", float64(1000)},
		{"after a comment", "a: 1e3 # comment", float64(1000)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			got, ok := m["a"]
			if !ok {
				t.Fatalf("key 'a' missing for %q (output: %#v)", tc.input, m)
			}
			if got, want := got, tc.want; !equalValue(got, want) {
				t.Errorf("for %q:\n got: %#v (%T)\nwant: %#v (%T)", tc.input, got, got, want, want)
			}
		})
	}
}

// TestExponentIsFloat64 pins down the value type: an exponent makes a number a
// floating point number even without a dot, so `1e3` must not become an integer.
func TestExponentIsFloat64(t *testing.T) {
	cases := []struct {
		input string
		want  any
	}{
		{"a: 1e3", float64(1000)},
		{"a: 1e0", float64(1)},
		{"a: 0e5", float64(0)},
		{"a: 1.5e3", float64(1500)},
		// Without an exponent the type follows the existing rules.
		{"a: 10", int64(10)},
		{"a: 1.0", float64(1)},
		{"a: 0x10", uint64(0x10)},
		{"a: 5kb", uint64(5120)},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			got := m["a"]
			if _, ok := got.(float64); !ok && tc.want != int64(10) && tc.want != uint64(0x10) && tc.want != uint64(5120) {
				t.Fatalf("for %q: got type %T, want float64", tc.input, got)
			}
			if got != tc.want {
				t.Errorf("for %q:\n got: %#v (%T)\nwant: %#v (%T)", tc.input, got, got, tc.want, tc.want)
			}
		})
	}
}

// TestUnterminatedExponentNotAnExponent verifies what happens to a dangling "e"
// on a number: because an exponent is only recognised when a digit follows it,
// the "e" is not part of the number and is reported as unexpected input rather
// than silently accepted. This is what keeps `1eb` (exabyte) working.
func TestUnterminatedExponentNotAnExponent(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"no digits", "a: 1e"},
		{"plus and no digits", "a: 1e+"},
		{"minus and no digits", "a: 1e-"},
		{"mantissa with dot", "a: 1.5e"},
		{"uppercase", "a: 1E"},
		{"zero mantissa", "a: 0e"},
		{"signed", "a: -1e"},
		{"in a list", "a: [1e]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
		})
	}
}

// TestExponentAndSuffixCollision verifies that "e" only starts an exponent when
// a digit follows it, so the exabyte suffix and the bare keys that start with "e"
// keep working. `1eb` is 1 exabyte; `1e3` is the number 1000.
func TestExponentAndSuffixCollision(t *testing.T) {
	cases := []struct {
		name  string
		input string
		key   string
		want  any
	}{
		{"exabyte suffix", "a: 1eb", "a", uint64(1 << 60)},
		{"exabyte suffix larger", "a: 2eb", "a", uint64(2 << 60)},
		// An uppercase exabyte spelling is not a suffix and not an exponent
		// either (see TestUppercaseSuffixRejected), so it is absent here.
		{"kilobyte suffix", "a: 1kb", "a", uint64(1024)},
		{"millisecond suffix", "a: 1ms", "a", time.Millisecond},
		{"microsecond suffix", "a: 1us", "a", time.Microsecond},
		{"second suffix", "a: 1s", "a", time.Second},
		// "e" is an ordinary bare key, and an exponent-looking key still parses.
		{"e as a key", "e: 1", "e", int64(1)},
		{"E as a key", "E: 1", "E", int64(1)},
		{"ms as a key", "ms: 1", "ms", int64(1)},
		{"e as a default name", "e = 5\na: $(e)", "a", int64(5)},
		{"e1 as a key", "e1: 1", "e1", int64(1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			got, ok := m[tc.key]
			if !ok {
				t.Fatalf("key %q missing for %q (output: %#v)", tc.key, tc.input, m)
			}
			if got != tc.want {
				t.Errorf("for %q:\n got: %#v (%T) in %#v\nwant: %#v (%T)", tc.input, got, got, m, tc.want, tc.want)
			}
		})
	}
}

// TestExponentWithSuffixRejected verifies that the exponent is part of the same
// literal, so the rule from §4 that a suffixed number must be an unsigned
// integer also applies to it.
func TestExponentWithSuffixRejected(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"a: 1e3kb", `cannot have a "kb" suffix`},
		{"a: 1e3s", `cannot have a "s" suffix`},
		{"a: 1e3ms", `cannot have a "ms" suffix`},
		{"a: 1.5e3mb", `cannot have a "mb" suffix`},
		{"a: 1e3h", `cannot have a "h" suffix`},
		// A sign in front of a suffixed exponent number is still rejected.
		{"a: -1e3kb", `cannot have a "kb" suffix`},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			m := make(map[string]any)
			err := tickle.Parse([]byte(tc.input), m)
			if err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error for %q:\n got: %v\nwant it to contain: %s", tc.input, err, tc.want)
			}
		})
	}
}

// TestLeadingDotFloatRejected verifies the decision behind §5: a number needs a
// digit on both sides of the dot, so ".5" is not a number. This keeps the
// leading dot free for the key syntax and makes "1." an error rather than a
// silent 1.
func TestLeadingDotFloatRejected(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"leading dot", "a: .5"},
		{"signed leading dot", "a: +.5"},
		{"negative leading dot", "a: -.5"},
		{"trailing dot", "a: 1."},
		{"only a dot", "a: ."},
		{"signed only", "a: -"},
		{"signed only plus", "a: +"},
		{"dot in a list", "a: [.5]"},
		{"dot in a map", "a: {b: 1.}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
		})
	}
}

// TestLeadingZeroesRejected verifies the decision behind §5: a decimal number
// may not carry leading zeroes. "0" on its own is the only bare number that
// starts with a zero; "0123" used to parse as 123, silently accepting an
// ambiguous literal (octal?) rather than reporting it.
func TestLeadingZeroesRejected(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"two zeroes", "a: 00"},
		{"leading zero", "a: 0123"},
		{"signed leading zero", "a: -007"},
		{"plus signed leading zero", "a: +007"},
		{"leading zero with dot", "a: 01.5"},
		{"leading zero in a list", "a: [01]"},
		{"leading zero in a nested map", "a: {b: 01}"},
		{"leading zero as a default value", "x = 007\na: $(x)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
		})
	}
}

// TestLeadingZeroesAccepted pins the forms that start with a zero and remain
// valid: the bare zero, prefixed numbers (0x, 0o, 0d, 0b), and a zero that
// begins a number rather than leading it ("10", "0.5", "0e3").
func TestLeadingZeroesAccepted(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  any
	}{
		{"bare zero", "a: 0", int64(0)},
		{"negative zero", "a: -0", int64(0)},
		{"zero with dot", "a: 0.5", 0.5},
		{"zero with exponent", "a: 0e3", float64(0)},
		{"zero duration suffix", "a: 0s", time.Duration(0)},
		{"zero size suffix", "a: 0kb", uint64(0)},
		{"hex", "a: 0x10", uint64(16)},
		{"binary", "a: 0b101", uint64(5)},
		{"octal", "a: 0o17", uint64(15)},
		{"decimal unsigned", "a: 0d12", uint64(12)},
		{"zero inside a number", "a: 100", int64(100)},
		{"zero after dot", "a: 1.05", 1.05},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if m["a"] != tc.want {
				t.Errorf("for %q:\n got: %#v (%T)\nwant: %#v (%T)", tc.input, m["a"], m["a"], tc.want, tc.want)
			}
		})
	}
}

// TestNumberSyntaxUnchanged guards the number syntax that already worked, so the
// exponent change cannot silently alter it.
func TestNumberSyntaxUnchanged(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  any
	}{
		{"integer", "a: 10", int64(10)},
		{"float with dot", "a: 3.14", float64(3.14)},
		{"negative integer", "a: -5", int64(-5)},
		{"plus integer", "a: +5", int64(5)},
		{"hex", "a: 0x10", uint64(16)},
		{"hex uppercase", "a: 0X10", uint64(16)},
		{"octal", "a: 0o17", uint64(15)},
		{"decimal unsigned", "a: 0d12", uint64(12)},
		{"binary", "a: 0b101", uint64(5)},
		{"zero", "a: 0", int64(0)},
		{"size suffix", "a: 5mb", uint64(5 << 20)},
		{"duration suffix", "a: 500ms", 500 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if m["a"] != tc.want {
				t.Errorf("for %q:\n got: %#v (%T)\nwant: %#v (%T)", tc.input, m["a"], m["a"], tc.want, tc.want)
			}
		})
	}
}

// equalValue compares two values extracted from a parsed document.
func equalValue(got, want any) bool {
	gotList, gotOK := got.([]any)
	wantList, wantOK := want.([]any)
	if gotOK && wantOK {
		if len(gotList) != len(wantList) {
			return false
		}
		for i := range gotList {
			if !equalValue(gotList[i], wantList[i]) {
				return false
			}
		}
		return true
	}
	gotMap, gotMapOK := got.(map[string]any)
	wantMap, wantMapOK := want.(map[string]any)
	if gotMapOK && wantMapOK {
		if len(gotMap) != len(wantMap) {
			return false
		}
		for k, v := range wantMap {
			g, ok := gotMap[k]
			if !ok || !equalValue(g, v) {
				return false
			}
		}
		return true
	}
	return got == want
}
