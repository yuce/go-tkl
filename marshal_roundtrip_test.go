package tickle_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

// roundTrip marshals m and re-parses the output, returning the re-parsed map.
// It fails the test if the marshalled text does not parse.
func roundTrip(t *testing.T, m any) map[string]any {
	t.Helper()
	text, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	got := map[string]any{}
	if err := tickle.Parse([]byte(text), got); err != nil {
		t.Fatalf("output %q does not parse: %v", text, err)
	}
	return got
}

// TestMarshalPaddedStringsRoundTrip covers the §3 data-loss fix: a string with
// a leading or trailing whitespace character cannot be emitted as a pipe
// string (pipe strings are trimmed on re-parse), so it is emitted as a quoted
// string instead and survives the round trip.
func TestMarshalPaddedStringsRoundTrip(t *testing.T) {
	cases := []struct {
		name  string
		value string
	}{
		{"leading spaces", "  pad"},
		{"trailing spaces", "pad  "},
		{"both sides", "  pad  "},
		{"leading tab", "\tpad"},
		{"trailing tab", "pad\t"},
		{"leading newline mid-string only", "a\nb"},
		{"internal spaces kept", "a  b"},
		{"unicode space", "\u00a0pad"},
		{"quote and padding", `  "quoted"  `},
		{"backslash and padding", `  back\slash  `},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{"k": tc.value}
			got := roundTrip(t, m)
			if got["k"] != tc.value {
				t.Errorf("round trip lost data: %q != %q", got["k"], tc.value)
			}
		})
	}
}

// TestMarshalNoPipeForPaddedStrings verifies the emitted form directly.
func TestMarshalNoPipeForPaddedStrings(t *testing.T) {
	m := map[string]any{"k": "  pad  "}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result, "|") {
		t.Errorf("padded string must not be emitted as a pipe string, got: %q", result)
	}
	if !strings.Contains(result, `"  pad  "`) {
		t.Errorf("expected the string quoted verbatim, got: %q", result)
	}
}

// TestMarshalEscapedKeysRoundTrip covers the §3 syntax fix: a key containing a
// double quote is emitted as an escaped quoted key, which parses back.
func TestMarshalEscapedKeysRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		key  string
	}{
		{"quote in key", `we"ird`},
		{"backslash in key", `back\slash`},
		{"quote and backslash", `a"b\c`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{tc.key: 1}
			got := roundTrip(t, m)
			if v, ok := got[tc.key]; !ok || v != int64(1) {
				t.Errorf("round trip lost key %q: %#v", tc.key, got)
			}
		})
	}
}

// TestMarshalEscapedListStringsRoundTrip covers the §3 syntax fix for list
// items: a string with a quote is escaped inside the single-line list form.
func TestMarshalEscapedListStringsRoundTrip(t *testing.T) {
	m := map[string]any{"list": []any{`a"b`, 1}}
	got := roundTrip(t, m)
	list, ok := got["list"].([]any)
	if !ok || len(list) != 2 {
		t.Fatalf("expected a two-element list, got %#v", got["list"])
	}
	if list[0] != `a"b` {
		t.Errorf("expected %q, got %v", `a"b`, list[0])
	}
}

// TestMarshalDurationSuffixes checks that a duration which can be represented
// losslessly with a suffix is emitted with it.
func TestMarshalDurationSuffixes(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "0h"},
		{time.Nanosecond, "1ns"},
		{time.Microsecond, "1us"},
		{time.Millisecond, "1ms"},
		{time.Second, "1s"},
		{time.Minute, "1m"},
		{time.Hour, "1h"},
		{1500 * time.Nanosecond, "1500ns"},
		{1500 * time.Millisecond, "1500ms"},
		{90 * time.Second, "90s"},
		{2 * time.Hour, "2h"},
		{1500 * time.Microsecond, "1500us"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			m := map[string]any{"k": tc.d}
			text, err := tickle.Marshal(m)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := "k: " + tc.want + "\n"
			if text != want {
				t.Errorf("expected %q, got %q", want, text)
			}
		})
	}
}

// TestMarshalDurationLosslessRoundTrip checks that every duration survives the
// round trip as a time.Duration, either with its suffix or with its
// nanosecond count and an "ns" suffix.
func TestMarshalDurationLosslessRoundTrip(t *testing.T) {
	durations := []time.Duration{
		0,
		1,
		999,
		1000,
		1500,
		1500000,
		1500000000,
		time.Second,
		90 * time.Second,
		59*time.Minute + 59*time.Second + 999*time.Millisecond + 999*time.Microsecond + 1,
		2 * time.Hour,
		25 * time.Hour,
		math.MaxInt64,
	}
	for _, d := range durations {
		m := map[string]any{"k": d}
		got := roundTrip(t, m)
		v, ok := got["k"].(time.Duration)
		if !ok {
			t.Errorf("duration %v did not round-trip as a time.Duration: %#v", d, got["k"])
			continue
		}
		if v != d {
			t.Errorf("duration %v round-tripped as %v", d, v)
		}
	}
}

// TestMarshalDurationNsFallback checks that a duration which cannot be
// represented losslessly with a suffix is emitted as its nanosecond count
// with an "ns" suffix.
func TestMarshalDurationNsFallback(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		// Not a whole number of microseconds.
		{1501, "1501ns"},
		// Not a whole number of milliseconds.
		{1500001, "1500001ns"},
		// Not a whole number of seconds.
		{1500000001, "1500000001ns"},
		// The maximum duration is not a whole number of hours in a way that
		// keeps it lossless, so it falls back to nanoseconds.
		{math.MaxInt64, "9223372036854775807ns"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			m := map[string]any{"k": tc.d}
			text, err := tickle.Marshal(m)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := "k: " + tc.want + "\n"
			if text != want {
				t.Errorf("expected %q, got %q", want, text)
			}
			// The fallback must always round-trip losslessly.
			got := roundTrip(t, m)
			if v, ok := got["k"].(time.Duration); !ok || v != tc.d {
				t.Errorf("%v did not round-trip: %#v", tc.d, got["k"])
			}
		})
	}
}

// TestMarshalNegativeDuration documents the one case that cannot round-trip
// losslessly: the lexer forbids a sign on a suffixed number, so a negative
// duration is emitted as its bare nanosecond count and comes back as an int64.
func TestMarshalNegativeDuration(t *testing.T) {
	m := map[string]any{"k": -5 * time.Second}
	text, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text != "k: -5000000000\n" {
		t.Errorf("expected bare nanosecond count, got %q", text)
	}
}

// TestMarshalDurationInList checks that durations keep their suffix inside
// single-line lists too.
func TestMarshalDurationInList(t *testing.T) {
	m := map[string]any{"list": []time.Duration{time.Second, 1500 * time.Millisecond}}
	text, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "list: [1s, 1500ms]\n"
	if text != want {
		t.Errorf("expected %q, got %q", want, text)
	}
	got := roundTrip(t, m)
	list, ok := got["list"].([]any)
	if !ok || len(list) != 2 {
		t.Fatalf("expected a two-element list, got %#v", got["list"])
	}
	if list[0] != time.Second {
		t.Errorf("expected 1s, got %#v", list[0])
	}
	if list[1] != 1500*time.Millisecond {
		t.Errorf("expected 1500ms, got %#v", list[1])
	}
}
