package tickle_test

import (
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

// --- ast.go coverage ---

func TestParseErrorError(t *testing.T) {
	err := &tickle.ParseError{
		Message:  "test error",
		Location: tickle.Location{Line: 5, Column: 10},
	}
	msg := err.Error()
	if msg != "test error" {
		t.Errorf("expected 'test error', got %q", msg)
	}
}

func TestTypeErrorError(t *testing.T) {
	err := &tickle.TypeError{
		Key:      "mykey",
		Location: tickle.Location{Line: 3, Column: 1},
	}
	msg := err.Error()
	expected := "type error: cannot change type of key 'mykey'"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

func TestDuplicateKeyErrorError(t *testing.T) {
	err := &tickle.DuplicateKeyError{
		Key:      "dupkey",
		Location: tickle.Location{Line: 7, Column: 2},
	}
	msg := err.Error()
	expected := "duplicate key: 'dupkey'"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

// --- lexer.go coverage ---

func TestLexerUnexpectedCharacter(t *testing.T) {
	input := `key: "value" @`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unexpected character '@'")
	}
}

func TestLexerUnterminatedString(t *testing.T) {
	input := `key: "unterminated`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unterminated string")
	}
}

func TestLexerEscapedNewline(t *testing.T) {
	input := `key: "line1\nline2"`
	m := mustParse(t, input)
	if m["key"] != "line1\nline2" {
		t.Errorf("expected 'line1\\nline2', got %q", m["key"])
	}
}

func TestLexerEscapedTab(t *testing.T) {
	input := `key: "col1\tcol2"`
	m := mustParse(t, input)
	if m["key"] != "col1\tcol2" {
		t.Errorf("expected 'col1\\tcol2', got %q", m["key"])
	}
}

func TestLexerEscapedCR(t *testing.T) {
	input := `key: "line1\rline2"`
	m := mustParse(t, input)
	if m["key"] != "line1\rline2" {
		t.Errorf("expected 'line1\\rline2', got %q", m["key"])
	}
}

func TestLexerEscapedBackslash(t *testing.T) {
	input := `key: "path\\to\\file"`
	m := mustParse(t, input)
	if m["key"] != "path\\to\\file" {
		t.Errorf("expected 'path\\\\to\\\\file', got %q", m["key"])
	}
}

func TestLexerEscapedSingleQuote(t *testing.T) {
	input := `key: "it\'s"`
	m := mustParse(t, input)
	if m["key"] != "it's" {
		t.Errorf("expected \"it's\", got %q", m["key"])
	}
}

func TestLexerEscapedDoubleQuote(t *testing.T) {
	input := `key: "say \"hi\""`
	m := mustParse(t, input)
	if m["key"] != `say "hi"` {
		t.Errorf("expected 'say \"hi\"', got %v", m["key"])
	}
}

func TestLexerRawStringEmptyContent(t *testing.T) {
	input := `key:
    ~~~
    ~~~`
	m := mustParse(t, input)
	if m["key"] != "\n" {
		t.Errorf("expected newline for empty raw string, got %q", m["key"])
	}
}

func TestLexerRawStringUnexpectedContent(t *testing.T) {
	input := `key:
    ~~~xyz
    content
    ~~~`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unexpected content after ~~~")
	}
}

func TestLexerRawStringWhitespaceAfterOpening(t *testing.T) {
	input := "key:\n    ~~~   \n    content\n    ~~~"
	m := mustParse(t, input)
	if m["key"] != "content\n" {
		t.Errorf("expected 'content\\n', got %q", m["key"])
	}
}

func TestLexerHexInvalid(t *testing.T) {
	input := `key: 0xGG`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid hex number")
	}
}

func TestLexerBinaryInvalid(t *testing.T) {
	input := `key: 0b2`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid binary number")
	}
}

func TestLexerOctalInvalid(t *testing.T) {
	input := `key: 0o8`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid octal number")
	}
}

func TestLexerDecimalUnsignedInvalid(t *testing.T) {
	input := `key: 0dABC`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid decimal unsigned number")
	}
}

func TestLexerFloatInvalid(t *testing.T) {
	input := `key: .`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid float")
	}
}

func TestLexerUnknownSuffix(t *testing.T) {
	input := `key: 1xx`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unknown suffix")
	}
}

func TestLexerIntegerOverflow(t *testing.T) {
	input := `key: 99999999999999999999999999999`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for integer overflow")
	}
}

func TestLexerUintOverflowWithSuffix(t *testing.T) {
	input := `key: 99999999999999999999999999999kb`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for uint overflow with suffix")
	}
}

func TestLexerPositiveSign(t *testing.T) {
	m := mustParse(t, `key: +42`)
	if m["key"] != int64(42) {
		t.Errorf("expected int64(42), got %v", m["key"])
	}
}

func TestLexerDecimalPointNoDigit(t *testing.T) {
	input := `key: 3.`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for trailing dot")
	}
}

// --- parser.y coverage ---

func TestSetDottedKeyDuplicateSameType(t *testing.T) {
	input := `key: "value1"
key: "value2"`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for duplicate key with same type")
	}
}

func TestSetDottedKeyTypeErrorIntermediate(t *testing.T) {
	input := `a: 1
a.b: 2`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error when intermediate dotted key is not a map")
	}
}

func TestSetDottedKeyTypeErrorFinal(t *testing.T) {
	input := `a.b: 1
a.b: "string"`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error when final dotted key changes type")
	}
}

func TestBinaryNumber(t *testing.T) {
	m := mustParse(t, `bin: 0b1010`)
	if m["bin"] != uint64(10) {
		t.Errorf("expected uint64(10), got %v", m["bin"])
	}
}

func TestBinaryNumberUpper(t *testing.T) {
	m := mustParse(t, `bin: 0B1010`)
	if m["bin"] != uint64(10) {
		t.Errorf("expected uint64(10), got %v", m["bin"])
	}
}

func TestOctalNumberUpper(t *testing.T) {
	m := mustParse(t, `oct: 0O77`)
	if m["oct"] != uint64(63) {
		t.Errorf("expected uint64(63), got %v", m["oct"])
	}
}

func TestDecimalUnsignedUpper(t *testing.T) {
	m := mustParse(t, `dec: 0D42`)
	if m["dec"] != uint64(42) {
		t.Errorf("expected uint64(42), got %v", m["dec"])
	}
}

func TestParseDurationMillisecond(t *testing.T) {
	m := mustParse(t, `dur: 500ms`)
	if m["dur"] != 500*time.Millisecond {
		t.Errorf("expected 500ms, got %v", m["dur"])
	}
}

func TestParseDurationNanosecond(t *testing.T) {
	m := mustParse(t, `dur: 100ns`)
	if m["dur"] != 100*time.Nanosecond {
		t.Errorf("expected 100ns, got %v", m["dur"])
	}
}

func TestParseDurationMicrosecond(t *testing.T) {
	m := mustParse(t, `dur: 100us`)
	if m["dur"] != 100*time.Microsecond {
		t.Errorf("expected 100us, got %v", m["dur"])
	}
}

func TestParseDurationHour(t *testing.T) {
	m := mustParse(t, `dur: 2h`)
	if m["dur"] != 2*time.Hour {
		t.Errorf("expected 2h, got %v", m["dur"])
	}
}

func TestParseSizeKB(t *testing.T) {
	m := mustParse(t, `size: 5kb`)
	if m["size"] != uint64(5<<10) {
		t.Errorf("expected %d, got %v", 5<<10, m["size"])
	}
}

func TestParseSizeMB(t *testing.T) {
	m := mustParse(t, `size: 3mb`)
	if m["size"] != uint64(3<<20) {
		t.Errorf("expected %d, got %v", 3<<20, m["size"])
	}
}

func TestParseSizeGB(t *testing.T) {
	m := mustParse(t, `size: 2gb`)
	if m["size"] != uint64(2<<30) {
		t.Errorf("expected %d, got %v", 2<<30, m["size"])
	}
}

func TestParseSizeTB(t *testing.T) {
	m := mustParse(t, `size: 1tb`)
	if m["size"] != uint64(1<<40) {
		t.Errorf("expected %d, got %v", 1<<40, m["size"])
	}
}

func TestParseSizePB(t *testing.T) {
	m := mustParse(t, `size: 1pb`)
	if m["size"] != uint64(1<<50) {
		t.Errorf("expected %d, got %v", 1<<50, m["size"])
	}
}

func TestParseSizeEB(t *testing.T) {
	m := mustParse(t, `size: 1eb`)
	if m["size"] != uint64(1<<60) {
		t.Errorf("expected %d, got %v", 1<<60, m["size"])
	}
}

func TestParseNestedDottedKey(t *testing.T) {
	input := `a.b.c.d: "deeply nested"`
	m := mustParse(t, input)

	a, ok := m["a"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at a, got %T", m["a"])
	}
	b, ok := a["b"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at b, got %T", a["b"])
	}
	c, ok := b["c"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at c, got %T", b["c"])
	}
	if c["d"] != "deeply nested" {
		t.Errorf("expected 'deeply nested', got %v", c["d"])
	}
}

func TestParseMultipleDottedKeysSamePrefix(t *testing.T) {
	input := `a.b: "value1"
a.c: "value2"`
	m := mustParse(t, input)

	a, ok := m["a"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at a, got %T", m["a"])
	}
	if a["b"] != "value1" {
		t.Errorf("b: expected 'value1', got %v", a["b"])
	}
	if a["c"] != "value2" {
		t.Errorf("c: expected 'value2', got %v", a["c"])
	}
}

func TestParseListWithCommas(t *testing.T) {
	input := `items: [1, 2, 3]`
	m := mustParse(t, input)

	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["items"])
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0] != int64(1) {
		t.Errorf("item 0: expected int64(1), got %v", items[0])
	}
	if items[1] != int64(2) {
		t.Errorf("item 1: expected int64(2), got %v", items[1])
	}
	if items[2] != int64(3) {
		t.Errorf("item 2: expected int64(3), got %v", items[2])
	}
}

func TestParseListMixedTypes(t *testing.T) {
	input := `items: [1, "two", 3.0, true, 1ms]`
	m := mustParse(t, input)

	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["items"])
	}
	if len(items) != 5 {
		t.Fatalf("expected 5 items, got %d", len(items))
	}
	if items[0] != int64(1) {
		t.Errorf("item 0: expected int64(1), got %v", items[0])
	}
	if items[1] != "two" {
		t.Errorf("item 1: expected 'two', got %v", items[1])
	}
	if items[2] != float64(3.0) {
		t.Errorf("item 2: expected float64(3.0), got %v", items[2])
	}
	if items[3] != true {
		t.Errorf("item 3: expected true, got %v", items[3])
	}
	if items[4] != time.Millisecond {
		t.Errorf("item 4: expected 1ms, got %v", items[4])
	}
}

func TestParseMapWithCommas(t *testing.T) {
	input := `outer: {a: 1, b: 2, c: 3}`
	m := mustParse(t, input)

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["outer"])
	}
	if outer["a"] != int64(1) {
		t.Errorf("a: expected int64(1), got %v", outer["a"])
	}
	if outer["b"] != int64(2) {
		t.Errorf("b: expected int64(2), got %v", outer["b"])
	}
	if outer["c"] != int64(3) {
		t.Errorf("c: expected int64(3), got %v", outer["c"])
	}
}

func TestParseMapNestedEmpty(t *testing.T) {
	input := `outer: {inner: {}}`
	m := mustParse(t, input)

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["outer"])
	}
	inner, ok := outer["inner"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested map, got %T", outer["inner"])
	}
	if len(inner) != 0 {
		t.Errorf("expected empty map, got %v", inner)
	}
}

func TestParseListNestedEmpty(t *testing.T) {
	input := `outer: [[]]`
	m := mustParse(t, input)

	outer, ok := m["outer"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["outer"])
	}
	if len(outer) != 1 {
		t.Fatalf("expected 1 item, got %d", len(outer))
	}
	inner, ok := outer[0].([]any)
	if !ok {
		t.Fatalf("expected nested list, got %T", outer[0])
	}
	if len(inner) != 0 {
		t.Errorf("expected empty list, got %v", inner)
	}
}

func TestParseMixedListAndMap(t *testing.T) {
	input := `config: {
    items: [
        {name: "a", value: 1}
        {name: "b", value: 2}
    ]
}`
	m := mustParse(t, input)

	config, ok := m["config"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["config"])
	}
	items, ok := config["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", config["items"])
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	item1, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", items[0])
	}
	if item1["name"] != "a" {
		t.Errorf("item1 name: expected 'a', got %v", item1["name"])
	}
	if item1["value"] != int64(1) {
		t.Errorf("item1 value: expected int64(1), got %v", item1["value"])
	}
}

// TestParseKeyWithBool checks that "true" and "false" can be used as
// keys when quoted. Unquoted they are boolean values rather than keys,
// so the unquoted form is an error (see TestBoolIsNotABareKey).
func TestParseKeyWithBool(t *testing.T) {
	input := `"true": "yes"`
	m := mustParse(t, input)
	if m["true"] != "yes" {
		t.Errorf("expected 'yes', got %v", m["true"])
	}
}

func TestParseKeyWithSingleQuote(t *testing.T) {
	input := `'my-key': "value"`
	m := mustParse(t, input)
	if m["my-key"] != "value" {
		t.Errorf("expected 'value', got %v", m["my-key"])
	}
}

func TestParseEmptyListInMap(t *testing.T) {
	input := `outer: {
    empty_list: []
    empty_map: {}
}`
	m := mustParse(t, input)

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["outer"])
	}
	emptyList, ok := outer["empty_list"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", outer["empty_list"])
	}
	if len(emptyList) != 0 {
		t.Errorf("expected empty list, got %v", emptyList)
	}
	emptyMap, ok := outer["empty_map"].(map[string]any)
	if !ok {
		t.Fatalf("expected empty_map, got %T", outer["empty_map"])
	}
	if len(emptyMap) != 0 {
		t.Errorf("expected empty map, got %v", emptyMap)
	}
}

func TestParseFloatNegative(t *testing.T) {
	m := mustParse(t, `num: -3.14`)
	if m["num"] != float64(-3.14) {
		t.Errorf("expected float64(-3.14), got %v", m["num"])
	}
}

func TestParseMapWithDottedKeyInside(t *testing.T) {
	input := `outer: {
    inner.key: "value"
}`
	m := mustParse(t, input)

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", m["outer"])
	}
	inner, ok := outer["inner"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at inner, got %T", outer["inner"])
	}
	if inner["key"] != "value" {
		t.Errorf("expected 'value', got %v", inner["key"])
	}
}

func TestParseListWithDottedKey(t *testing.T) {
	input := `items: [
    a.b: "value1"
    c.d: "value2"
]`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for dotted key inside list")
	}
}

func TestParseRawStringWithTabs(t *testing.T) {
	// Tabs are expanded to spaces (tab width 4) in raw strings
	input := "key:\n\t~~~\n\tline1\n\t\tline2\n\t~~~"
	m := mustParse(t, input)
	// \t expands to 4 spaces, so "line1" starts at col 4, "line2" starts at col 8
	// baseIndent is 4, so line1 stays as "line1", line2 becomes "    line2"
	expected := "line1\n    line2\n"
	if m["key"] != expected {
		t.Errorf("expected %q, got %q", expected, m["key"])
	}
}

func TestParseMultipleMapsInSequence(t *testing.T) {
	input := `map1: {a: 1}
map2: {b: 2}`
	m := mustParse(t, input)

	m1, ok := m["map1"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at map1, got %T", m["map1"])
	}
	if m1["a"] != int64(1) {
		t.Errorf("map1.a: expected int64(1), got %v", m1["a"])
	}

	m2, ok := m["map2"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at map2, got %T", m["map2"])
	}
	if m2["b"] != int64(2) {
		t.Errorf("map2.b: expected int64(2), got %v", m2["b"])
	}
}

func TestParseListInList(t *testing.T) {
	input := `matrix: [[1, 2], [3, 4]]`
	m := mustParse(t, input)

	matrix, ok := m["matrix"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["matrix"])
	}
	if len(matrix) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(matrix))
	}
	row0, ok := matrix[0].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", matrix[0])
	}
	if len(row0) != 2 {
		t.Fatalf("expected 2 cols, got %d", len(row0))
	}
	if row0[0] != int64(1) {
		t.Errorf("row0[0]: expected int64(1), got %v", row0[0])
	}
	if row0[1] != int64(2) {
		t.Errorf("row0[1]: expected int64(2), got %v", row0[1])
	}
}

func TestParseListWithMaps(t *testing.T) {
	input := `items: [{name: "a"}, {name: "b"}]`
	m := mustParse(t, input)

	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["items"])
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	item1, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", items[0])
	}
	if item1["name"] != "a" {
		t.Errorf("item1.name: expected 'a', got %v", item1["name"])
	}
	item2, ok := items[1].(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", items[1])
	}
	if item2["name"] != "b" {
		t.Errorf("item2.name: expected 'b', got %v", item2["name"])
	}
}

func TestParseDurationMinute(t *testing.T) {
	m := mustParse(t, `dur: 30m`)
	if m["dur"] != 30*time.Minute {
		t.Errorf("expected 30m, got %v", m["dur"])
	}
}

func TestParseDurationSecond(t *testing.T) {
	m := mustParse(t, `dur: 5s`)
	if m["dur"] != 5*time.Second {
		t.Errorf("expected 5s, got %v", m["dur"])
	}
}

// --- Additional coverage tests for uncovered lines ---

// ast.go: Map.get returns nil, false when key not found (tested via parser)
func TestMapGetNotFound(t *testing.T) {
	// Test that accessing a non-existent key via parsing returns nil
	input := `key: "value"`
	m := mustParse(t, input)
	// The key "nonexistent" does not exist in the map
	if _, ok := m["nonexistent"]; ok {
		t.Errorf("expected key 'nonexistent' not to exist")
	}
}

// lexer.go: lexString - string cannot span multiple lines
func TestLexerStringNewline(t *testing.T) {
	input := "key: \"line1\nline2\""
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for string spanning multiple lines")
	}
}

// lexer.go: lexString - an escape outside the specified set is an error
func TestLexerUnknownEscape(t *testing.T) {
	m := make(map[string]any)
	err := tickle.Parse([]byte(`key: "path\xto\xfile"`), m)
	if err == nil {
		t.Fatal("expected error for unknown escape sequence \\x")
	}
	if !strings.Contains(err.Error(), "invalid escape sequence") {
		t.Errorf("expected 'invalid escape sequence' error, got %v", err)
	}
}

// lexer.go: lexNumber - expected number (sign with no digits)
func TestLexerExpectedNumber(t *testing.T) {
	input := `key: -`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for number with no digits")
	}
}

// lexer.go: lexNumber - invalid floating point number
func TestLexerInvalidFloat(t *testing.T) {
	input := `key: 1.2.3`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid float")
	}
}

// lexer.go: lexNumber - invalid number with suffix
func TestLexerInvalidNumberWithSuffix(t *testing.T) {
	input := `key: abcmb`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for invalid number with suffix")
	}
}

// lexer.go: getSizeMultiplier default case - tested via unknown suffix error
func TestGetSizeMultiplierDefault(t *testing.T) {
	// The default case returns 0 for unknown suffixes
	// This is tested via the unknown suffix error path
	input := `key: 1zz`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unknown size suffix")
	}
}

// parser.y: setDottedKey - TypeError on simple key (type change)
func TestSetDottedKeySimpleTypeError(t *testing.T) {
	input := `key: 1
key: "string"`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for type change on simple key")
	}
}

// parser.y: setDottedKey - mergeMap on simple key (map merge)
func TestSetDottedKeyMapMergeSimple(t *testing.T) {
	input := `key: {a: 1}
key: {b: 2}`
	m := mustParse(t, input)

	key, ok := m["key"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at key, got %T", m["key"])
	}
	if key["a"] != int64(1) {
		t.Errorf("key.a: expected int64(1), got %v", key["a"])
	}
	if key["b"] != int64(2) {
		t.Errorf("key.b: expected int64(2), got %v", key["b"])
	}
}

// parser.y: setDottedKey - TypeError on final key (same type, not map merge)
func TestSetDottedKeyFinalTypeError(t *testing.T) {
	input := `a.b: "string"
a.b: 1`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for type change on final dotted key")
	}
}

// parser.y: setDottedKey - mergeMap on final key
func TestSetDottedKeyMergeMapFinal(t *testing.T) {
	input := `a.b: {x: 1}
a.b: {y: 2}`
	m := mustParse(t, input)

	a, ok := m["a"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at a, got %T", m["a"])
	}
	b, ok := a["b"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at b, got %T", a["b"])
	}
	if b["x"] != int64(1) {
		t.Errorf("b.x: expected int64(1), got %v", b["x"])
	}
	if b["y"] != int64(2) {
		t.Errorf("b.y: expected int64(2), got %v", b["y"])
	}
}

// parser.y: mergeMap - TypeError when merging with type mismatch
func TestMergeMapTypeError(t *testing.T) {
	input := `a: {b: 1}
a: {b: "string"}`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for merge type mismatch")
	}
}

// parser.y: mergeMap - DuplicateKeyError when merging non-map values
func TestMergeMapDuplicateKeyError(t *testing.T) {
	input := `a: {b: 1}
a: {b: 2}`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for merge duplicate key")
	}
}

// parser.y: mergeMap - recursive merge of nested maps
func TestMergeMapNested(t *testing.T) {
	input := `a: {b: {c: 1}}
a: {b: {d: 2}}`
	m := mustParse(t, input)

	a, ok := m["a"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at a, got %T", m["a"])
	}
	b, ok := a["b"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at b, got %T", a["b"])
	}
	if b["c"] != int64(1) {
		t.Errorf("b.c: expected int64(1), got %v", b["c"])
	}
	if b["d"] != int64(2) {
		t.Errorf("b.d: expected int64(2), got %v", b["d"])
	}
}

// lexer.go: raw string - advance after unclosed check (EOF in raw string loop)
func TestLexerRawStringUnclosedAtEOF(t *testing.T) {
	input := `key:
    ~~~
    content`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for unclosed raw string at EOF")
	}
}

// lexer.go: advance at EOF
func TestLexerAdvanceEOF(t *testing.T) {
	input := ``
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(m) != 0 {
		t.Errorf("expected empty map, got %v", m)
	}
}

// lexer.go: lexRawString - advance after checking for unclosed
func TestLexerRawStringWithBlankLines(t *testing.T) {
	input := `key:
    ~~~
    line1

    line2
    ~~~`
	m := mustParse(t, input)
	expected := "line1\n\nline2\n"
	if m["key"] != expected {
		t.Errorf("expected %q, got %q", expected, m["key"])
	}
}

// --- NEW TESTS TO COVER UNCOVERED LINES ---

// Covers setDottedKey final key DuplicateKeyError path
// (parser.y line ~302: return &DuplicateKeyError when final key has same non-map type)
func TestSetDottedKeyFinalKeyDuplicateNonMap(t *testing.T) {
	input := `a.b: 1
a.b: 2`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for duplicate dotted key with same non-map type")
	}
}

// Covers mergeMap else branch for duplicate non-map keys
// (parser.y line ~338: return &DuplicateKeyError when merging non-map duplicate keys)
func TestMergeMapElseBranchDuplicateNonMap(t *testing.T) {
	input := `a: {b: 1}
a: {b: 2}`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for duplicate non-map key during merge")
	}
}

// Covers mergeMap recursive call for typeMap entries
// (parser.y lines ~337-339: if entry.value.typ == typeMap, mergeMap recursive call)
func TestMergeMapRecursiveTypeMap(t *testing.T) {
	// This test triggers mergeMap to be called recursively when merging
	// nested maps. The key "nested" exists in both maps as a map type,
	// so mergeMap is called recursively on the nested maps.
	input := `a: {nested: {x: 1}}
a: {nested: {y: 2}}`
	m := mustParse(t, input)

	a, ok := m["a"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at a, got %T", m["a"])
	}
	nested, ok := a["nested"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at nested, got %T", a["nested"])
	}
	if nested["x"] != int64(1) {
		t.Errorf("nested.x: expected int64(1), got %v", nested["x"])
	}
	if nested["y"] != int64(2) {
		t.Errorf("nested.y: expected int64(2), got %v", nested["y"])
	}
}
