package tkl_test

import (
	"strings"
	"testing"

	tkl "github.com/yuce/go-tkl"
)

// parseOrError parses input and returns the parsed map together with any error.
func parseOrError(t *testing.T, input string) (map[string]any, error) {
	t.Helper()
	m := make(map[string]any)
	return m, tkl.Parse([]byte(input), m)
}

// TestUnicodeBareKeyIsAnError checks that a bare (unquoted) key is restricted to
// the ASCII character set, as the specification defines it: a bare key consists
// of "only the lower-and-upper case letters, digits, and underscore".
func TestUnicodeBareKeyIsAnError(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantIn string
	}{
		{name: "turkish key", input: "Türkçe: 1", wantIn: "unexpected character"},
		{name: "latin1 key", input: "café: 1", wantIn: "unexpected character"},
		{name: "cyrillic key", input: "дом: 1", wantIn: "unexpected character"},
		{name: "greek key", input: "βήτα: 1", wantIn: "unexpected character"},
		{name: "cjk key", input: "日本語: 1", wantIn: "unexpected character"},
		// A bare key may not even *contain* a non-ASCII character behind an
		// ASCII one: the ASCII prefix is a complete key and the rest is
		// trailing garbage, which is still an error.
		{name: "ascii prefix then unicode", input: "ağaç: 1", wantIn: "unexpected character"},
		{name: "unicode in a dotted key", input: "a.bü: 1", wantIn: "unexpected character"},
		{name: "unicode key in an inline map", input: "k: {ü: 1}", wantIn: "unexpected character"},
		{name: "unicode default placeholder name", input: "ü = 1\n", wantIn: "unexpected character"},
		{name: "unicode key on a later line", input: "a: 1\nbü: 2\n", wantIn: "unexpected character"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOrError(t, tt.input)
			if err == nil {
				t.Fatalf("input %q: expected an error, got none", tt.input)
			}
			if !strings.Contains(err.Error(), tt.wantIn) {
				t.Errorf("input %q: expected error containing %q, got %q", tt.input, tt.wantIn, err.Error())
			}
		})
	}
}

// TestUnicodeQuotedKeyIsAccepted checks that the very same keys parse fine when
// quoted, which is the documented way to write a character outside the bare key
// set. Quoting the key changes nothing else about the entry.
func TestUnicodeQuotedKeyIsAccepted(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]any
	}{
		{name: "turkish", input: "\"Türkçe\": 1", expected: map[string]any{"Türkçe": int64(1)}},
		{name: "cyrillic dotted", input: "a.\"дом\": 1", expected: map[string]any{"a": map[string]any{"дом": int64(1)}}},
		{name: "inline map", input: "k: {\"ü\": 1}", expected: map[string]any{"k": map[string]any{"ü": int64(1)}}},
		{name: "quoted true", input: "\"true\": 1", expected: map[string]any{"true": int64(1)}},
		{name: "value is unaffected", input: "\"a\": \"Türkiye\"", expected: map[string]any{"a": "Türkiye"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := parseOrError(t, tt.input)
			if err != nil {
				t.Fatalf("input %q: unexpected error: %v", tt.input, err)
			}
			if !Equal(tt.expected, m) {
				t.Errorf("input %q: expected %#v, got %#v", tt.input, tt.expected, m)
			}
		})
	}
}

// TestBareKeyASCIIOnly checks the boundary of the bare key character set: the
// ASCII classes are accepted bare, nothing outside them is.
func TestBareKeyASCIIOnly(t *testing.T) {
	tests := []struct {
		name  string
		input string
		ok    bool
	}{
		{name: "lowercase", input: "abc: 1", ok: true},
		{name: "uppercase", input: "ABC: 1", ok: true},
		{name: "mixed case", input: "AbC: 1", ok: true},
		{name: "digits inside", input: "abc123: 1", ok: true},
		{name: "underscore", input: "a_b_c: 1", ok: true},
		{name: "leading underscore", input: "_a: 1", ok: true},
		{name: "single letter", input: "k: 1", ok: true},
		{name: "leading digit", input: "1a: 1", ok: false},
		{name: "empty dotted part", input: "a.: 1", ok: false},
		{name: "hyphen", input: "a-b: 1", ok: false},
		{name: "latin small letter ash", input: "æ: 1", ok: false},
		{name: "mathematical bold a", input: "\U0001d41a: 1", ok: false},
		{name: "combining acute accent", input: "a\u0301: 1", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOrError(t, tt.input)
			if tt.ok && err != nil {
				t.Errorf("input %q: expected success, got %v", tt.input, err)
			}
			if !tt.ok && err == nil {
				t.Errorf("input %q: expected an error, got none", tt.input)
			}
		})
	}
}

// TestBoolIsNotABareKey checks that "true" and "false" are the boolean values
// they are documented to be, wherever they appear, and so cannot be used as
// bare keys. They have to be quoted to be keys.
func TestBoolIsNotABareKey(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		ok       bool
		expected map[string]any
	}{
		{name: "true as key", input: "true: 1", ok: false},
		{name: "false as key", input: "false: 1", ok: false},
		{name: "true as a dotted key part", input: "a.true: 1", ok: false},
		{name: "true as an inline map key", input: "k: {true: 1}", ok: false},
		{name: "true as a default placeholder name", input: "true = 1\n", ok: false},
		{name: "quoted true as key", input: "\"true\": 1", ok: true, expected: map[string]any{"true": int64(1)}},
		{name: "quoted false as key", input: "\"false\": 2", ok: true, expected: map[string]any{"false": int64(2)}},
		{name: "quoted true in a dotted key", input: "a.\"true\": 1", ok: true, expected: map[string]any{"a": map[string]any{"true": int64(1)}}},
		// They are still values, and words that merely contain them are still
		// ordinary keys.
		{name: "true as value", input: "k: true", ok: true, expected: map[string]any{"k": true}},
		{name: "false as value", input: "k: false", ok: true, expected: map[string]any{"k": false}},
		{name: "TRUE as key", input: "TRUE: 1", ok: true, expected: map[string]any{"TRUE": int64(1)}},
		{name: "True as key", input: "True: 1", ok: true, expected: map[string]any{"True": int64(1)}},
		{name: "truely as key", input: "truely: 1", ok: true, expected: map[string]any{"truely": int64(1)}},
		{name: "true as a default name suffix", input: "retrue = 1\n", ok: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := parseOrError(t, tt.input)
			if !tt.ok {
				if err == nil {
					t.Fatalf("input %q: expected an error, got %v", tt.input, m)
				}
				return
			}
			if err != nil {
				t.Fatalf("input %q: unexpected error: %v", tt.input, err)
			}
			if tt.expected != nil && !Equal(tt.expected, m) {
				t.Errorf("input %q: expected %#v, got %#v", tt.input, tt.expected, m)
			}
		})
	}
}

// TestBoolKeyDuplicateAndMerge checks that the duplicate-key and merge rules of
// the specification still apply to quoted "true"/"false" keys, which now travel
// the ordinary key path instead of a special one.
func TestBoolKeyDuplicateAndMerge(t *testing.T) {
	t.Run("merge", func(t *testing.T) {
		m, err := parseOrError(t, "\"true\": {a: 1}\n\"true\": {b: 2}\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := map[string]any{"true": map[string]any{"a": int64(1), "b": int64(2)}}
		if !Equal(expected, m) {
			t.Errorf("expected %#v, got %#v", expected, m)
		}
	})

	t.Run("duplicate leaf is an error", func(t *testing.T) {
		_, err := parseOrError(t, "\"true\": {a: 1}\n\"true\": {a: 2}\n")
		if err == nil {
			t.Fatal("expected a duplicate key error, got none")
		}
		if !strings.Contains(err.Error(), "duplicate key") {
			t.Errorf("expected a duplicate key error, got %q", err.Error())
		}
	})
}

// TestSpecClaim verifies each new sentence added to SPEC_tickle.md for item 10
// against the real parser, so the spec cannot drift from the implementation.
func TestSpecClaim(t *testing.T) {
	tests := []struct {
		name  string
		input string
		ok    bool
	}{
		// "The bare key character set is ASCII only."
		{name: "ascii letters digits underscore", input: "Abc_1: 1", ok: true},
		// "so such a key has to be quoted: "Türkçe": 1 is valid"
		{name: "quoted turkish valid", input: "\"Türkçe\": 1", ok: true},
		// "whereas Türkçe: 1 is not"
		{name: "bare turkish invalid", input: "Türkçe: 1", ok: false},
		{name: "bare cyrillic invalid", input: "дом: 1", ok: false},
		{name: "bare greek invalid", input: "βήτα: 1", ok: false},
		{name: "bare cjk invalid", input: "日本語: 1", ok: false},
		// "`true: 1` is a syntax error"
		{name: "bare true invalid", input: "true: 1", ok: false},
		{name: "bare false invalid", input: "false: 1", ok: false},
		// "write "true": 1 to use the word as a key"
		{name: "quoted true valid", input: "\"true\": 1", ok: true},
		{name: "quoted false valid", input: "\"false\": 1", ok: true},
		// true/false remain boolean values
		{name: "true as value", input: "k: true", ok: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOrError(t, tt.input)
			if tt.ok && err != nil {
				t.Errorf("spec claims %q is valid, got %v", tt.input, err)
			}
			if !tt.ok && err == nil {
				t.Errorf("spec claims %q is an error, got none", tt.input)
			}
		})
	}
}

// TestSignInKeyPositionIsInvalidKey checks that a sign where a key is expected
// - or trailing a completed key-value pair - is reported as an invalid key
// rather than as the misleading "expected number". The lexer used to read the
// sign as the start of a number, so `max-context: 1000` lexed as the identifier
// `max` and then failed on `-context` with "expected number".
func TestSignInKeyPositionIsInvalidKey(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "hyphenated key", input: "max-context: 1000"},
		{name: "hyphenated key second part", input: "a-b: 1"},
		{name: "leading hyphen", input: "-abc: 1"},
		{name: "plus sign in key position", input: "+abc: 1"},
		{name: "hyphen in a dotted key", input: "a.-b: 1"},
		{name: "hyphen in an inline map key", input: "k: {a-b: 1}"},
		{name: "trailing hyphen", input: "a: 1 -"},
		{name: "trailing sign with junk", input: "a: 1 - 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOrError(t, tt.input)
			if err == nil {
				t.Fatalf("input %q: expected an error, got none", tt.input)
			}
			if !strings.Contains(err.Error(), "invalid key") {
				t.Errorf("input %q: expected error containing %q, got %q", tt.input, "invalid key", err.Error())
			}
		})
	}
}

// TestSignInValuePositionStillWorks checks that the fix did not break signs in
// front of numbers, which are valid wherever a value is expected.
func TestSignInValuePositionStillWorks(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]any
	}{
		{name: "negative value", input: "a: -5", expected: map[string]any{"a": int64(-5)}},
		{name: "positive value", input: "a: +5", expected: map[string]any{"a": int64(5)}},
		{name: "negative in a list", input: "a: [1, -2]", expected: map[string]any{"a": []any{int64(1), int64(-2)}}},
		{name: "negative in a map", input: "k: {a: -1}", expected: map[string]any{"k": map[string]any{"a": int64(-1)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := parseOrError(t, tt.input)
			if err != nil {
				t.Fatalf("input %q: unexpected error: %v", tt.input, err)
			}
			if !Equal(tt.expected, m) {
				t.Errorf("input %q: expected %#v, got %#v", tt.input, tt.expected, m)
			}
		})
	}
}
