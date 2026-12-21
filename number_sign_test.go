package tickle_test

import (
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

// TestSignedPrefixedNumberRejected verifies that a sign in front of a prefixed
// number (0x, 0o, 0d, 0b) is an error. The spec says such numbers "are unsigned
// integers", yet the lexer used to consume the sign and then discard it, so
// `-0x10` silently produced 16.
func TestSignedPrefixedNumberRejected(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"hex minus", "a: -0x10", `sign is not allowed on prefixed number "-0x10"`},
		{"hex plus", "a: +0xFF", `sign is not allowed on prefixed number "+0xFF"`},
		{"hex uppercase prefix", "a: -0X10", `sign is not allowed on prefixed number "-0X10"`},
		{"octal minus", "a: -0o17", `sign is not allowed on prefixed number "-0o17"`},
		{"octal plus", "a: +0O17", `sign is not allowed on prefixed number "+0O17"`},
		{"decimal minus", "a: -0d5", `sign is not allowed on prefixed number "-0d5"`},
		{"decimal plus", "a: +0D5", `sign is not allowed on prefixed number "+0D5"`},
		{"binary minus", "a: -0b1010", `sign is not allowed on prefixed number "-0b1010"`},
		{"binary uppercase", "a: -0B1010", `sign is not allowed on prefixed number "-0B1010"`},
		// The reported literal is the whole number, not just the sign, and the
		// message points at the start of the number.
		{"nested in a map", "a: {\n  b: -0x10\n}", `sign is not allowed on prefixed number "-0x10"`},
		{"in a list", "a: [\n  -0x10\n]", `sign is not allowed on prefixed number "-0x10"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

// TestSignedSuffixedNumberRejected verifies that a sign in front of a suffixed
// number (size or duration) is an error. Suffixed numbers are unsigned, but the
// lexer used to parse the digits unsigned and drop the sign, so `-5kb` produced
// 5120 and `-1ms` produced a positive duration.
func TestSignedSuffixedNumberRejected(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		// size suffixes
		{"kb minus", "a: -5kb", `sign is not allowed on suffixed number "-5kb"`},
		{"mb plus", "a: +3mb", `sign is not allowed on suffixed number "+3mb"`},
		{"gb minus", "a: -1gb", `sign is not allowed on suffixed number "-1gb"`},
		{"tb minus", "a: -1tb", `sign is not allowed on suffixed number "-1tb"`},
		{"pb minus", "a: -1pb", `sign is not allowed on suffixed number "-1pb"`},
		{"eb minus", "a: -1eb", `sign is not allowed on suffixed number "-1eb"`},
		// duration suffixes
		{"ms minus", "a: -1ms", `sign is not allowed on suffixed number "-1ms"`},
		{"s plus", "a: +5s", `sign is not allowed on suffixed number "+5s"`},
		{"m minus", "a: -2m", `sign is not allowed on suffixed number "-2m"`},
		{"h minus", "a: -3h", `sign is not allowed on suffixed number "-3h"`},
		{"ns minus", "a: -100ns", `sign is not allowed on suffixed number "-100ns"`},
		{"us plus", "a: +100us", `sign is not allowed on suffixed number "+100us"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

// TestSuffixedNumberMustBeInteger verifies that a suffixed number cannot be a
// floating point number: the value is multiplied by the suffix multiplier and
// kept as an unsigned integer (or a duration), so there is nowhere to put the
// fraction. The lexer used to parse the digits, notice the "dot", and return a
// plain float, silently discarding the suffix.
func TestSuffixedNumberMustBeInteger(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		// size suffixes
		{"kb", "a: 1.5kb", `floating point number "1.5kb" cannot have a "kb" suffix`},
		{"mb", "a: 3.5mb", `floating point number "3.5mb" cannot have a "mb" suffix`},
		{"gb", "a: 0.5gb", `floating point number "0.5gb" cannot have a "gb" suffix`},
		// duration suffixes
		{"ms", "a: 1.5ms", `floating point number "1.5ms" cannot have a "ms" suffix`},
		{"s", "a: 2.5s", `floating point number "2.5s" cannot have a "s" suffix`},
		{"m", "a: 1.5m", `floating point number "1.5m" cannot have a "m" suffix`},
		{"h", "a: 1.5h", `floating point number "1.5h" cannot have a "h" suffix`},
		{"ns", "a: 0.5ns", `floating point number "0.5ns" cannot have a "ns" suffix`},
		{"us", "a: 0.5us", `floating point number "0.5us" cannot have a "us" suffix`},
		// "1.5MB" is absent: an uppercase suffix is not a suffix at all, so it is a
		// syntax error rather than a fractional-suffix error (TestUppercaseSuffixRejected).
		// a signed fractional suffixed number reports the fractional problem,
		// which is the more fundamental of the two
		{"signed and fractional", "a: -1.5h", `floating point number "-1.5h" cannot have a "h" suffix`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

// TestUnsignedNumbersStillParse checks that the new restrictions did not break
// the valid number forms.
func TestUnsignedNumbersStillParse(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  any
	}{
		{"plain int", "a: 5", int64(5)},
		{"plain int minus", "a: -5", int64(-5)},
		{"plain int plus", "a: +5", int64(5)},
		{"float", "a: 1.5", 1.5},
		{"float minus", "a: -1.5", -1.5},
		{"float plus", "a: +1.5", 1.5},
		{"hex", "a: 0x10", uint64(16)},
		{"octal", "a: 0o17", uint64(15)},
		{"decimal unsigned", "a: 0d5", uint64(5)},
		{"binary", "a: 0b1010", uint64(10)},
		{"kb", "a: 5kb", uint64(5 << 10)},
		{"mb", "a: 3mb", uint64(3 << 20)},
		{"ms", "a: 500ms", 500 * time.Millisecond},
		{"s", "a: 5s", 5 * time.Second},
		{"m", "a: 2m", 2 * time.Minute},
		{"h", "a: 2h", 2 * time.Hour},
		{"ns", "a: 100ns", 100 * time.Nanosecond},
		{"us", "a: 100us", 100 * time.Microsecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := parseWith(t, tc.input, nil)
			got := m["a"]
			if got != tc.want {
				t.Errorf("for %q: got %#v (%T), want %#v (%T)", tc.input, got, got, tc.want, tc.want)
			}
		})
	}
}

// TestSignOnlyStillRejected checks that a bare sign is still rejected (it was
// rejected before, by falling through to "expected number").
func TestSignOnlyStillRejected(t *testing.T) {
	for _, input := range []string{"a: -", "a: +", "a: -\n", "a: + # comment\n"} {
		t.Run(input, func(t *testing.T) {
			m := make(map[string]any)
			err := tickle.Parse([]byte(input), m)
			if err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", input, m)
			}
			if !strings.Contains(err.Error(), "expected number") {
				t.Errorf("unexpected error for %q: %v", input, err)
			}
		})
	}
}
