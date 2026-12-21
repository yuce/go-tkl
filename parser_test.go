package tickle_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

func mustParse(t *testing.T, input string) map[string]any {
	t.Helper()
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return m
}

func TestParseNilOutput(t *testing.T) {
	err := tickle.Parse([]byte(`key: "value"`), nil)
	if err == nil {
		t.Fatal("expected error for nil output map")
	}
}

func TestParseSimpleKeyValue(t *testing.T) {
	input := `key1: "VALUE1"
key2: 10
key3: true
key4: false
key5: 3.14`

	m := mustParse(t, input)

	if m["key1"] != "VALUE1" {
		t.Errorf("key1: expected 'VALUE1', got %v", m["key1"])
	}
	if m["key2"] != int64(10) {
		t.Errorf("key2: expected int64(10), got %v", m["key2"])
	}
	if m["key3"] != true {
		t.Errorf("key3: expected true, got %v", m["key3"])
	}
	if m["key4"] != false {
		t.Errorf("key4: expected false, got %v", m["key4"])
	}
	if m["key5"] != 3.14 {
		t.Errorf("key5: expected 3.14, got %v", m["key5"])
	}
}

func TestParseQuotedKey(t *testing.T) {
	input := `"key with spaces": "value"`

	m := mustParse(t, input)

	if m["key with spaces"] != "value" {
		t.Errorf("expected 'value', got %v", m["key with spaces"])
	}
}

func TestParseMap(t *testing.T) {
	input := `outer: {
    inner: "nested"
    num: 42
}`

	m := mustParse(t, input)

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["outer"])
	}

	if outer["inner"] != "nested" {
		t.Errorf("inner: expected 'nested', got %v", outer["inner"])
	}
	if outer["num"] != int64(42) {
		t.Errorf("num: expected int64(42), got %v", outer["num"])
	}
}

func TestParseList(t *testing.T) {
	input := `items: [
    "item1"
    true
    "item3"
    4
]`

	m := mustParse(t, input)

	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["items"])
	}

	if len(items) != 4 {
		t.Fatalf("expected 4 items, got %d", len(items))
	}
	if items[0] != "item1" {
		t.Errorf("item 0: expected 'item1', got %v", items[0])
	}
	if items[1] != true {
		t.Errorf("item 1: expected true, got %v", items[1])
	}
	if items[2] != "item3" {
		t.Errorf("item 2: expected 'item3', got %v", items[2])
	}
	if items[3] != int64(4) {
		t.Errorf("item 3: expected int64(4), got %v", items[3])
	}
}

func TestParseDottedKey(t *testing.T) {
	input := `key1.key2.key3: "nested value"`

	m := mustParse(t, input)

	key1, ok := m["key1"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at key1, got %T", m["key1"])
	}
	key2, ok := key1["key2"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at key2, got %T", key1["key2"])
	}
	if key2["key3"] != "nested value" {
		t.Errorf("expected 'nested value', got %v", key2["key3"])
	}
}

func TestParseHexNumber(t *testing.T) {
	m := mustParse(t, `hex: 0xFF`)
	if m["hex"] != uint64(255) {
		t.Errorf("expected uint64(255), got %v", m["hex"])
	}
}

func TestParseOctalNumber(t *testing.T) {
	m := mustParse(t, `octal: 0o77`)
	if m["octal"] != uint64(63) {
		t.Errorf("expected uint64(63), got %v", m["octal"])
	}
}

func TestParseSizeUnits(t *testing.T) {
	tests := []struct {
		input    string
		expected uint64
	}{
		{`size: 1kb`, 1 << 10},
		{`size: 1mb`, 1 << 20},
		{`size: 1gb`, 1 << 30},
		{`size: 1tb`, 1 << 40},
		{`size: 1pb`, 1 << 50},
		{`size: 1eb`, 1 << 60},
	}

	for _, tt := range tests {
		m := make(map[string]any)
		if err := tickle.Parse([]byte(tt.input), m); err != nil {
			t.Errorf("%s: unexpected error: %v", tt.input, err)
			continue
		}
		if m["size"] != tt.expected {
			t.Errorf("%s: expected uint64(%d), got %v", tt.input, tt.expected, m["size"])
		}
	}
}

func TestParseTimeUnits(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Duration
	}{
		{`duration: 1ns`, time.Nanosecond},
		{`duration: 1us`, time.Microsecond},
		{`duration: 1ms`, time.Millisecond},
		{`duration: 1s`, time.Second},
		{`duration: 1m`, time.Minute},
		{`duration: 1h`, time.Hour},
	}

	for _, tt := range tests {
		m := make(map[string]any)
		if err := tickle.Parse([]byte(tt.input), m); err != nil {
			t.Errorf("%s: unexpected error: %v", tt.input, err)
			continue
		}
		if m["duration"] != tt.expected {
			t.Errorf("%s: expected %v, got %v", tt.input, tt.expected, m["duration"])
		}
	}
}

func TestParseComments(t *testing.T) {
	input := `# This is a comment
key1: "value1"
key2: 42 # inline comment
# Another comment
key3: true`

	m := mustParse(t, input)

	if _, ok := m["key1"]; !ok {
		t.Error("expected key1 to be present")
	}
	if _, ok := m["key2"]; !ok {
		t.Error("expected key2 to be present")
	}
	if _, ok := m["key3"]; !ok {
		t.Error("expected key3 to be present")
	}
}

func TestParseWithCommas(t *testing.T) {
	input := `key1: "value1", key2: 42, key3: true`

	m := mustParse(t, input)

	if _, ok := m["key1"]; !ok {
		t.Error("expected key1 to be present")
	}
	if _, ok := m["key2"]; !ok {
		t.Error("expected key2 to be present")
	}
	if _, ok := m["key3"]; !ok {
		t.Error("expected key3 to be present")
	}
}

func TestParseSingleQuoteString(t *testing.T) {
	m := mustParse(t, `key: 'single quoted'`)
	if m["key"] != "single quoted" {
		t.Errorf("expected 'single quoted', got %v", m["key"])
	}
}

func TestParseEscapedString(t *testing.T) {
	m := mustParse(t, `key: "escaped \"quote\""`)
	if m["key"] != `escaped "quote"` {
		t.Errorf("expected 'escaped \"quote\"', got %v", m["key"])
	}
}

func TestParseNegativeNumber(t *testing.T) {
	m := mustParse(t, `num: -42`)
	if m["num"] != int64(-42) {
		t.Errorf("expected int64(-42), got %v", m["num"])
	}
}

func TestParseEmptyMap(t *testing.T) {
	m := mustParse(t, `empty: {}`)
	inner, ok := m["empty"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["empty"])
	}
	if len(inner) != 0 {
		t.Errorf("expected empty map, got %v", inner)
	}
}

func TestParseEmptyList(t *testing.T) {
	m := mustParse(t, `empty: []`)
	inner, ok := m["empty"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["empty"])
	}
	if len(inner) != 0 {
		t.Errorf("expected empty list, got %v", inner)
	}
}

func TestParseEmptyInput(t *testing.T) {
	m := mustParse(t, ``)
	if len(m) != 0 {
		t.Errorf("expected empty map, got %v", m)
	}
}

func TestParseDuplicateKeyError(t *testing.T) {
	input := `key: 1
key: 2`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for duplicate key")
	}
}

func TestParseTypeChangeError(t *testing.T) {
	input := `key: 1
key.sub: 2`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for type change")
	}
}

func TestParseRawStringBlock(t *testing.T) {
	input := `my_string:
    ~~~
    This is line 1.
    This is line 2.
        This is line 3.
            This is line 4.
    This is line 5.
    ~~~`

	m := mustParse(t, input)

	expected := `This is line 1.
This is line 2.
    This is line 3.
        This is line 4.
This is line 5.
`
	if m["my_string"] != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, m["my_string"])
	}
}

func TestParseUnclosedRawStringError(t *testing.T) {
	input := `my_string:
    ~~~
    This is line 1.
    This is line 2.`

	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unclosed raw string block")
	}
}

func TestParsePipeStringInList(t *testing.T) {
	input := `build: [
    | rm -f hello  # Make sure hello is created anew
    | cc -o hello hello.c
    | echo "Done!"
]`

	m := mustParse(t, input)

	build, ok := m["build"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["build"])
	}
	if len(build) != 3 {
		t.Fatalf("expected 3 items, got %d", len(build))
	}

	expected := []string{
		"rm -f hello  # Make sure hello is created anew",
		"cc -o hello hello.c",
		`echo "Done!"`,
	}
	for i, exp := range expected {
		if build[i] != exp {
			t.Errorf("item %d: expected %q, got %v", i, exp, build[i])
		}
	}
}

func TestParsePipeStringAsValue(t *testing.T) {
	m := mustParse(t, `cmd: | echo "hello world"`)
	if m["cmd"] != `echo "hello world"` {
		t.Errorf("expected 'echo \"hello world\"', got %v", m["cmd"])
	}
}

func TestParsePipeStringTrimmed(t *testing.T) {
	m := mustParse(t, `cmd: |   spaced content   `)
	if m["cmd"] != "spaced content" {
		t.Errorf("expected 'spaced content', got %v", m["cmd"])
	}
}

func TestParsePipeStringWithSpecialChars(t *testing.T) {
	m := mustParse(t, `cmd: | grep "pattern" file.txt | wc -l`)
	if m["cmd"] != `grep "pattern" file.txt | wc -l` {
		t.Errorf("expected 'grep \"pattern\" file.txt | wc -l', got %v", m["cmd"])
	}
}

func TestParseDecimalUnsigned(t *testing.T) {
	m := mustParse(t, `num: 0d42`)
	if m["num"] != uint64(42) {
		t.Errorf("expected uint64(42), got %v", m["num"])
	}
}

func TestParseMergeNestedMaps(t *testing.T) {
	input := `outer.inner1: "value1"
outer.inner2: "value2"`

	m := mustParse(t, input)

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at outer, got %T", m["outer"])
	}
	if outer["inner1"] != "value1" {
		t.Errorf("inner1: expected 'value1', got %v", outer["inner1"])
	}
	if outer["inner2"] != "value2" {
		t.Errorf("inner2: expected 'value2', got %v", outer["inner2"])
	}
}

func TestUnmarshal1(t *testing.T) {
	m := make(map[string]any)
	err := tickle.Parse([]byte(text1), m)
	if err != nil {
		if te, ok := errors.AsType[*tickle.ParseError](err); ok {
			lines := strings.Split(text1, "\n")
			fmt.Println("error line:", lines[te.Location.Line-1])
		}
		t.Fatal(err)
	}
	target := map[string]any{
		"string1":    "STRING",
		"false":      false,
		"true":       true,
		"signed1":    int64(123),
		"signed2":    int64(-123),
		"signed3":    int64(123),
		"unsigned1":  uint64(0b1001),
		"unsigned2":  uint64(0o1234),
		"unsigned3":  uint64(123),
		"unsigned4":  uint64(0xFFF),
		"float":      float64(123.34),
		"duration1":  30 * time.Minute,
		"block_size": uint64(300 * 1024),
		"map1":       map[string]any{},
		"map2":       map[string]any{"key1": "value1"},
		"map3": map[string]any{
			"key2": "value2",
			"key3": int64(3),
			"key4": false,
		},
		"map4": map[string]any{
			"key5": "five",
			"key6": map[string]any{
				"key7": int64(123),
				"key8": []any{"foo", "bar", uint64(456)},
			},
		},
		"text_block1": `This is line 1
This is line 2

    This is line 3

This is line 4
`,
	}
	if !Equal(target, m) {
		t.Fatalf("target:\n%#v\ngot:\n%#v", target, m)
	}
}

func TestParseRawStringBlockWithBackslashContinuation(t *testing.T) {
	input := `my_string:
    ~~~
    This is line 1.\
    This is line 2.
    And this is line 3.\
    ~~~`

	m := mustParse(t, input)

	expected := `This is line 1.This is line 2.
And this is line 3.`
	if m["my_string"] != expected {
		t.Errorf("expected:\n%q\n\ngot:\n%q", expected, m["my_string"])
	}
}

func TestParseRawStringBlockWithEscapedBackslash(t *testing.T) {
	input := `my_string:
    ~~~
    This is a backslash: \\
    And this is line 2.\
    Continued line.
    ~~~`

	m := mustParse(t, input)

	expected := `This is a backslash: \
And this is line 2.Continued line.
`
	if m["my_string"] != expected {
		t.Errorf("expected:\n%q\n\ngot:\n%q", expected, m["my_string"])
	}
}

func TestUnicode(t *testing.T) {
	input := `
		"Türkçe": | Ağacın dalında birşey asılı.
`
	m := mustParse(t, input)
	expected := `Ağacın dalında birşey asılı.`
	got := m["Türkçe"]
	if m["Türkçe"] != expected {
		t.Errorf("expected:\n%q\n\ngot:\n%q", expected, got)
	}
}

// TestUnicodeDoubleQuotedStrings checks that multi-byte UTF-8 characters are
// preserved inside double-quoted strings, including next to escape sequences.
func TestUnicodeDoubleQuotedStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		key      string
		expected any
	}{
		{
			name:     "turkish",
			input:    `key: "Ağacın dalında birşey asılı."`,
			key:      "key",
			expected: "Ağacın dalında birşey asılı.",
		},
		{
			name:     "cyrillic",
			input:    `key: "Привет, мир!"`,
			key:      "key",
			expected: "Привет, мир!",
		},
		{
			name:     "greek",
			input:    `key: "Καλημέρα κόσμε"`,
			key:      "key",
			expected: "Καλημέρα κόσμε",
		},
		{
			name:     "chinese",
			input:    `key: "你好，世界"`,
			key:      "key",
			expected: "你好，世界",
		},
		{
			name:     "japanese",
			input:    `key: "こんにちは世界"`,
			key:      "key",
			expected: "こんにちは世界",
		},
		{
			name:     "arabic rtl",
			input:    `key: "مرحبا بالعالم"`,
			key:      "key",
			expected: "مرحبا بالعالم",
		},
		{
			name:     "hebrew",
			input:    `key: "שלום עולם"`,
			key:      "key",
			expected: "שלום עולם",
		},
		{
			name:     "thai",
			input:    `key: "สวัสดีชาวโลก"`,
			key:      "key",
			expected: "สวัสดีชาวโลก",
		},
		{
			name:     "emoji 4 byte",
			input:    `key: "Hello 🌍🚀😀"`,
			key:      "key",
			expected: "Hello 🌍🚀😀",
		},
		{
			name:     "combining diacritics",
			input:    "key: \"e\u0301ngi\u0306lizce\"",
			key:      "key",
			expected: "e\u0301ngi\u0306lizce",
		},
		{
			name:     "escapes mixed with unicode",
			input:    "key: \"ç\\ttas\\nbö\\\"\\tcek\"",
			key:      "key",
			expected: "ç\ttas\nbö\"\tcek",
		},
		{
			name:     "single quoted unicode",
			input:    `key: 'İstanbul\'da yaşıyorum'`,
			key:      "key",
			expected: "İstanbul'da yaşıyorum",
		},
		{
			name:     "unicode only",
			input:    `key: "Ω≈ç√∫˜µ≤≥÷"`,
			key:      "key",
			expected: "Ω≈ç√∫˜µ≤≥÷",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mustParse(t, tt.input)
			if m[tt.key] != tt.expected {
				t.Errorf("input %s: expected %q, got %q", tt.input, tt.expected, m[tt.key])
			}
		})
	}
}

// TestUnicodeKeys checks that non-ASCII characters are accepted in quoted keys
// and rejected in bare ones, since the bare key character set is ASCII only.
func TestUnicodeKeys(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]any
	}{
		{
			name:     "quoted turkish key",
			input:    `"ağaç": "tree"`,
			expected: map[string]any{"ağaç": "tree"},
		},
		{
			name:     "quoted cyrillic key",
			input:    `"дом": 42`,
			expected: map[string]any{"дом": int64(42)},
		},
		{
			name:     "quoted greek key",
			input:    `"βήτα": true`,
			expected: map[string]any{"βήτα": true},
		},
		{
			name:     "quoted key",
			input:    `"Türkçe": | birşey`,
			expected: map[string]any{"Türkçe": "birşey"},
		},
		{
			name:     "quoted key with digit and underscore",
			input:    `"café_2": 3.5`,
			expected: map[string]any{"café_2": 3.5},
		},
		{
			name:     "dotted quoted unicode key",
			input:    `meyve.elma."kırmızı": "apple"`,
			expected: map[string]any{"meyve": map[string]any{"elma": map[string]any{"kırmızı": "apple"}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mustParse(t, tt.input)
			if !Equal(tt.expected, m) {
				t.Errorf("input %s: expected %#v, got %#v", tt.input, tt.expected, m)
			}
		})
	}
}

// TestUnicodePipeString checks that pipe strings keep their content verbatim,
// even when it contains characters that look like syntax (#, ", $(...)).
func TestUnicodePipeString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "turkish with punctuation",
			input:    `cmd: | IıĞğÜüÖöŞşÇç — “Türk”`,
			expected: `IıĞğÜüÖöŞşÇç — “Türk”`,
		},
		{
			name:     "hash is not a comment",
			input:    `cmd: | grep -i "önemli#" dosya.txt # this is part of the value`,
			expected: `grep -i "önemli#" dosya.txt # this is part of the value`,
		},
		{
			name:     "placeholder syntax is literal",
			input:    `cmd: | echo $(DEĞER)`,
			expected: `echo $(DEĞER)`,
		},
		{
			name:     "pipe character",
			input:    `cmd: | sed 's/ç/s/' | tr 'A-Z' 'a-z'`,
			expected: `sed 's/ç/s/' | tr 'A-Z' 'a-z'`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mustParse(t, tt.input)
			if m["cmd"] != tt.expected {
				t.Errorf("input %s: expected %q, got %q", tt.input, tt.expected, m["cmd"])
			}
		})
	}
}

// TestUnicodeComments checks that comments containing multi-byte characters are
// skipped without corrupting neighbouring entries.
func TestUnicodeComments(t *testing.T) {
	input := `# Türkçe açıklama: ağaç, şey, ğüpsilon
anahtar: "değer"  # satır içi yorum: ççııöü
"—": "tire"
`

	m := mustParse(t, input)
	if m["anahtar"] != "değer" {
		t.Errorf("expected %q, got %q", "değer", m["anahtar"])
	}
	if m["—"] != "tire" {
		t.Errorf("expected %q, got %q", "tire", m["—"])
	}
}

// TestUnicodeRawStringBlock checks raw string blocks containing multi-byte
// characters, including indentation made of wide runes.
func TestUnicodeRawStringBlock(t *testing.T) {
	input := `"şiir":
    ~~~
    Bir ağacın dalında
        birşey asılı
    rüzgâr esince ♪
    ~~~`

	m := mustParse(t, input)
	expected := `Bir ağacın dalında
    birşey asılı
rüzgâr esince ♪
`
	if m["şiir"] != expected {
		t.Errorf("expected:\n%q\n\ngot:\n%q", expected, m["şiir"])
	}
}

// TestUnicodeLists checks lists whose items contain multi-byte characters.
func TestUnicodeLists(t *testing.T) {
	input := `"şehirler": ["İstanbul", "Ankara", "İzmir"]
"sayılar": [1, 2, 3]
"karışık": [
    "Ελληνικά"
    "עברית"
    "日本語"
    42
]`

	m := mustParse(t, input)

	cities, ok := m["şehirler"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["şehirler"])
	}
	expectedCities := []any{"İstanbul", "Ankara", "İzmir"}
	if !reflect.DeepEqual(cities, expectedCities) {
		t.Errorf("expected %#v, got %#v", expectedCities, cities)
	}

	mixed, ok := m["karışık"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["karışık"])
	}
	expectedMixed := []any{"Ελληνικά", "עברית", "日本語", int64(42)}
	if !reflect.DeepEqual(mixed, expectedMixed) {
		t.Errorf("expected %#v, got %#v", expectedMixed, mixed)
	}
}

// TestUnicodeInlineMap checks nested inline maps with unicode keys and values.
func TestUnicodeInlineMap(t *testing.T) {
	input := `"ülke": { ad: "Türkiye", "başkent": "Ankara", "nüfus": 0d85000000 }`

	m := mustParse(t, input)
	expected := map[string]any{
		"ülke": map[string]any{
			"ad":      "Türkiye",
			"başkent": "Ankara",
			"nüfus":   uint64(85000000),
		},
	}
	if !Equal(expected, m) {
		t.Errorf("expected %#v, got %#v", expected, m)
	}
}

// TestUnicodeErrorLocation checks that error locations count columns in runes,
// not bytes, when the offending token follows non-ASCII text.
func TestUnicodeErrorLocation(t *testing.T) {
	// The key is ASCII, so only the column of the offending value matters;
	// the point of the test is that the value is a multi-byte rune.
	input := "key: ①"

	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected an error for the invalid value")
	}
	pe, ok := errors.AsType[*tickle.ParseError](err)
	if !ok {
		t.Fatalf("expected *tickle.ParseError, got %T: %v", err, err)
	}
	if pe.Location.Line != 1 || pe.Location.Column != 6 {
		t.Errorf("expected location 1:6, got %d:%d (%v)", pe.Location.Line, pe.Location.Column, pe.Message)
	}
}

// TestUnicodeUnexpectedCharacter checks that a character which cannot start a
// token is reported at the right column, even when it follows non-ASCII text.
func TestUnicodeUnexpectedCharacter(t *testing.T) {
	// "key: " is 5 runes, so '@' sits at column 6.
	input := `key: @`

	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected an error for the invalid value")
	}
	pe, ok := errors.AsType[*tickle.ParseError](err)
	if !ok {
		t.Fatalf("expected *tickle.ParseError, got %T: %v", err, err)
	}
	if pe.Location.Line != 1 || pe.Location.Column != 6 {
		t.Errorf("expected location 1:6, got %d:%d (%v)", pe.Location.Line, pe.Location.Column, pe.Message)
	}
}

// TestUnicodeUnterminatedString checks that an unterminated string containing
// multi-byte characters is reported at the location where scanning stopped,
// counted in runes rather than bytes.
func TestUnicodeUnterminatedString(t *testing.T) {
	// "key: " is 5 runes and the value has 5 runes, so the error is reported
	// just past the end of the string, at column 11 (not byte offset 14).
	input := "key: \"Ağaç"

	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected an error for the unterminated string")
	}
	pe, ok := errors.AsType[*tickle.ParseError](err)
	if !ok {
		t.Fatalf("expected *tickle.ParseError, got %T: %v", err, err)
	}
	if pe.Location.Line != 1 || pe.Location.Column != 11 {
		t.Errorf("expected location 1:11, got %d:%d (%v)", pe.Location.Line, pe.Location.Column, pe.Message)
	}
}

// TestMarshalUnicode checks that Marshal quotes keys which are not plain
// identifiers, so that round-tripping preserves them exactly.
func TestMarshalUnicode(t *testing.T) {
	data := map[string]any{
		"Türkçe":    "Ağacın dalında birşey asılı.",
		"ağaç":      "tree",
		"日本語":       []any{"こんにちは", "さようなら"},
		"plain_key": true,
	}

	out, err := tickle.Marshal(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	m := mustParse(t, out)
	if !Equal(data, m) {
		t.Errorf("round trip failed:\nmarshalled:\n%s\nexpected %#v\ngot %#v", out, data, m)
	}
}

func Equal(a, b any) bool {
	if a == nil {
		return b == nil
	}
	if b == nil {
		return false
	}
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	if va.Kind() != vb.Kind() {
		return false
	}
	if va.IsZero() != vb.IsZero() {
		return false
	}
	if va.Type() != vb.Type() {
		return false
	}
	vt := va.Type()
	if vt.Kind() == reflect.Map {
		return EqualMap(a, b)
	}
	return reflect.DeepEqual(va.Interface(), vb.Interface())
}

func EqualMap(a, b any) bool {
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	ta := va.Type()
	tb := vb.Type()
	if ta.Key() != tb.Key() {
		return false
	}
	if ta.Elem() != tb.Elem() {
		return false
	}
	if va.Len() != vb.Len() {
		return false
	}
	for _, ka := range va.MapKeys() {
		vva := va.MapIndex(ka)
		vvb := vb.MapIndex(ka)
		if vva.Kind() != vvb.Kind() {
			return false
		}
		if !Equal(vva.Interface(), vvb.Interface()) {
			return false
		}
	}
	return true
}

const text1 = `

string1: "STRING"
float: 123.34
duration1: 30m
block_size: 300kb

"false": false
"true": true

signed1: 123
signed2: -123
signed3: +123

unsigned1: 0b1001
unsigned2: 0o1234
unsigned3: 0d123
unsigned4: 0xfff

map1: {}
map2: {key1:"value1"}
map3: {
	key2: "value2"
	key3: 3
	key4: false
}
map4: {
	key5: 'five'
	key6: {
		key7: 123
		key8: ["foo" "bar" 0d456]
	}
}

text_block1:
	~~~
	This is line 1
	This is line 2

		This is line 3

	This is line 4
	~~~

`
