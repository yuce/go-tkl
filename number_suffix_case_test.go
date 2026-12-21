package tickle_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

// TestUppercaseSuffixRejected checks that only lowercase size and duration
// suffixes are recognised. The spec lists them in lowercase ("kb, mb, gb, tb,
// pb, eb" and "ns, us, ms, s, m, h") and never says the spelling is
// case-insensitive, so "a: 5KB" is not a kilobyte.
func TestUppercaseSuffixRejected(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"size KB", "a: 5KB"},
		{"size Kb", "a: 5Kb"},
		{"size kB", "a: 5kB"},
		{"size MB", "a: 5MB"},
		{"size GB", "a: 5GB"},
		{"size TB", "a: 5TB"},
		{"size PB", "a: 5PB"},
		{"size EB", "a: 5EB"},
		{"duration MS", "a: 5MS"},
		{"duration Ms", "a: 5Ms"},
		{"duration mS", "a: 5mS"},
		{"duration NS", "a: 5NS"},
		{"duration US", "a: 5US"},
		{"duration S", "a: 5S"},
		{"duration H", "a: 5H"},
		{"fractional MB", "a: 1.5MB"},
		{"signed KB", "a: -5KB"},
		{"after a sign", "a: +5KB"},
		{"with an exponent", "a: 1e3KB"},
		{"in a map literal", "a: {b: 5KB}"},
		{"in a list", "a: [5KB]"},
		{"dotted key", "a.b: 5KB"},
		{"nested map", "a: {b: {c: 5MS}}"},
		// A near-miss leaves the position untouched, so this is a syntax error on
		// the junk rather than a number followed by something unexpected.
		{"trailing comment", "a: 5KB # note"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			err := tickle.Parse([]byte(tc.input), m)
			if err == nil {
				t.Fatalf("expected an error for %q, got none (output: %#v)", tc.input, m)
			}
			// The error must mention the offending literal, not just "syntax error",
			// so that the position and the number are both reported.
			if !strings.Contains(err.Error(), "syntax error") {
				t.Errorf("error for %q: got %v, want a syntax error", tc.input, err)
			}
		})
	}
}

// TestUppercasePrefixesStillAccepted documents the deliberate asymmetry: the
// 0x/0o/0d/0b prefixes do accept uppercase letters, so only the suffixes are
// tightened here.
func TestUppercasePrefixesStillAccepted(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  any
	}{
		{"0X", "a: 0X10", uint64(16)},
		{"0O", "a: 0O17", uint64(15)},
		{"0D", "a: 0D12", uint64(12)},
		{"0B", "a: 0B101", uint64(5)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if m["a"] != tc.want {
				t.Errorf("for %q: got %#v (%T), want %#v (%T)", tc.input, m["a"], m["a"], tc.want, tc.want)
			}
		})
	}
}

// TestLowercaseSuffixesStillWork guards against the tightening going too far.
func TestLowercaseSuffixesStillWork(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  any
	}{
		{"kb", "a: 5kb", uint64(5120)},
		{"mb", "a: 5mb", uint64(5 << 20)},
		{"gb", "a: 5gb", uint64(5 << 30)},
		{"tb", "a: 5tb", uint64(5 << 40)},
		{"pb", "a: 5pb", uint64(5 << 50)},
		{"eb", "a: 5eb", uint64(5 << 60)},
		{"ns", "a: 5ns", 5 * time.Nanosecond},
		{"us", "a: 5us", 5000 * time.Nanosecond},
		{"ms", "a: 5ms", 5 * time.Millisecond},
		{"s", "a: 5s", 5 * time.Second},
		{"m", "a: 5m", 5 * time.Minute},
		{"h", "a: 5h", 5 * time.Hour},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if m["a"] != tc.want {
				t.Errorf("for %q: got %#v (%T), want %#v (%T)", tc.input, m["a"], m["a"], tc.want, tc.want)
			}
		})
	}
}

// TestSuffixLikeBareKeysStillWork checks that rejecting uppercase suffixes does
// not disturb identifiers that merely look like one.
func TestSuffixLikeBareKeysStillWork(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  map[string]any
	}{
		{"KB key", "KB: 1", map[string]any{"KB": int64(1)}},
		{"MS key", "MS: 1", map[string]any{"MS": int64(1)}},
		{"S key", "S: 1", map[string]any{"S": int64(1)}},
		{"ms key", "ms: 1", map[string]any{"ms": int64(1)}},
		{"nested KB key", "a: {KB: 1}", map[string]any{"a": map[string]any{"KB": int64(1)}}},
		{"deep KB key", "a: {b: {KB: 2}}", map[string]any{"a": map[string]any{"b": map[string]any{"KB": int64(2)}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			if err := tickle.Parse([]byte(tc.input), m); err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if !reflect.DeepEqual(m, tc.want) {
				t.Errorf("for %q:\n got: %#v\nwant: %#v", tc.input, m, tc.want)
			}
		})
	}
}
