package tickle_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

func TestMarshalSimpleMap(t *testing.T) {
	m := map[string]any{
		"key1": "value1",
		"key2": 42,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `key1: | value1
key2: 42
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalStringKeyWithSpecialChars(t *testing.T) {
	m := map[string]any{
		"key with spaces": "value",
		"key-with-dash":   "value",
		"key*star":        "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check that all keys are quoted
	if !strings.Contains(result, `"key with spaces"`) {
		t.Errorf("expected quoted key 'key with spaces', got:\n%s", result)
	}
	if !strings.Contains(result, `"key-with-dash"`) {
		t.Errorf("expected quoted key 'key-with-dash', got:\n%s", result)
	}
	if !strings.Contains(result, `"key*star"`) {
		t.Errorf("expected quoted key 'key*star', got:\n%s", result)
	}
}

func TestMarshalStringKeyValid(t *testing.T) {
	m := map[string]any{
		"valid_key":   "value",
		"ValidKey123": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check that valid keys are NOT quoted
	if strings.Contains(result, `"valid_key"`) {
		t.Errorf("expected unquoted key 'valid_key', got:\n%s", result)
	}
	if strings.Contains(result, `"ValidKey123"`) {
		t.Errorf("expected unquoted key 'ValidKey123', got:\n%s", result)
	}
}

func TestMarshalPipeString(t *testing.T) {
	m := map[string]any{
		"key": "some string",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "| some string") {
		t.Errorf("expected pipe string, got:\n%s", result)
	}
}

func TestMarshalPipeStringTrimmed(t *testing.T) {
	m := map[string]any{
		"key": "  some string  ",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Pipe strings are trimmed when parsed back, so a string with leading or
	// trailing whitespace is emitted as a quoted string to avoid data loss.
	expected := "key: \"  some string  \"\n"
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalMultilineString(t *testing.T) {
	m := map[string]any{
		"key": "line 1\nline2\nline3",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `key: ~~~
    line 1
    line2
    line3\
    ~~~
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalMultilineStringWithTrailingNewline(t *testing.T) {
	m := map[string]any{
		"key": "line 1\nline2\nline3\n",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `key: ~~~
    line 1
    line2
    line3
    ~~~
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalIntList(t *testing.T) {
	m := map[string]any{
		"a_list": []int{1, 2, 3},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `a_list: [1, 2, 3]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalStringListLong(t *testing.T) {
	m := map[string]any{
		"another_list": []string{"some long string 1", "some long string 2"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `another_list: [
    | some long string 1
    | some long string 2
]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalNestedMap(t *testing.T) {
	m := map[string]any{
		"a-map": map[string]any{
			"k1": "v1",
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `"a-map": {
    k1: | v1
}
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalBool(t *testing.T) {
	m := map[string]any{
		"flag": true,
		"off":  false,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "flag: true") {
		t.Errorf("expected 'flag: true', got:\n%s", result)
	}
	if !strings.Contains(result, "off: false") {
		t.Errorf("expected 'off: false', got:\n%s", result)
	}
}

func TestMarshalFloat(t *testing.T) {
	m := map[string]any{
		"pi": 3.14,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "pi: 3.14") {
		t.Errorf("expected 'pi: 3.14', got:\n%s", result)
	}
}

func TestMarshalNilOmitted(t *testing.T) {
	m := map[string]any{
		"key1": "value1",
		"key2": nil,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result, "key2") {
		t.Errorf("nil values should be omitted, got:\n%s", result)
	}
	if !strings.Contains(result, "key1") {
		t.Errorf("expected 'key1' to be present, got:\n%s", result)
	}
}

func TestMarshalDuration(t *testing.T) {
	m := map[string]any{
		"duration": 5 * time.Second,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "duration: 5s") {
		t.Errorf("expected 'duration: 5s', got:\n%s", result)
	}
}

func TestMarshalUnsupportedType(t *testing.T) {
	_, err := tickle.Marshal(42)
	if err == nil {
		t.Fatal("expected error for unsupported type int")
	}
	if _, ok := err.(*tickle.MarshalError); !ok {
		t.Errorf("expected tickle.MarshalError, got %T", err)
	}
}

func TestMarshalNilInput(t *testing.T) {
	_, err := tickle.Marshal(nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}
	if _, ok := err.(*tickle.MarshalError); !ok {
		t.Errorf("expected tickle.MarshalError, got %T", err)
	}
}

func TestMarshalCompleteExample(t *testing.T) {
	m := map[string]any{
		"key1":         "some string",
		"2nd*key":      "line 1\nline2\nline3\n",
		"a_list":       []int{1, 2, 3},
		"another_list": []string{"some long string 1", "some long string 2"},
		"a-map": map[string]any{
			"k1": "v1",
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `"2nd*key": ~~~
    line 1
    line2
    line3
    ~~~

"a-map": {
    k1: | v1
}

a_list: [1, 2, 3]
another_list: [
    | some long string 1
    | some long string 2
]

key1: | some string
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalSingleLineListShortStrings(t *testing.T) {
	m := map[string]any{
		"short_strings": []string{"hi", "hey", "yo"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `short_strings: ["hi", "hey", "yo"]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalSingleLineListMixed(t *testing.T) {
	m := map[string]any{
		"mixed": []any{1, true, "hi"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `mixed: [1, true, "hi"]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalNestedLists(t *testing.T) {
	m := map[string]any{
		"nested": []any{
			[]int{1, 2, 3},
			[]string{"long string"},
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `nested: [
    [1, 2, 3]
    [
        | long string
    ]
]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalEmptyMap(t *testing.T) {
	m := map[string]any{}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := ``
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalEmptyList(t *testing.T) {
	m := map[string]any{
		"empty": []int{},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `empty: []
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalUint(t *testing.T) {
	m := map[string]any{
		"uint_val": uint(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "uint_val: 42") {
		t.Errorf("expected 'uint_val: 42', got:\n%s", result)
	}
}

func TestMarshalInt64(t *testing.T) {
	m := map[string]any{
		"val": int64(9223372036854775807),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "val: 9223372036854775807") {
		t.Errorf("expected 'val: 9223372036854775807', got:\n%s", result)
	}
}

func TestMarshalFloat64(t *testing.T) {
	m := map[string]any{
		"val": float64(1.0),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "val: 1") {
		t.Errorf("expected 'val: 1' (Go %%g format), got:\n%s", result)
	}
}

func TestMarshalNegativeInt(t *testing.T) {
	m := map[string]any{
		"neg": -42,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "neg: -42") {
		t.Errorf("expected 'neg: -42', got:\n%s", result)
	}
}

func TestMarshalTypedMap(t *testing.T) {
	m := map[string]int{
		"a": 1,
		"b": 2,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "a: 1") {
		t.Errorf("expected 'a: 1', got:\n%s", result)
	}
	if !strings.Contains(result, "b: 2") {
		t.Errorf("expected 'b: 2', got:\n%s", result)
	}
}

func TestMarshalTypedMapString(t *testing.T) {
	m := map[string]string{
		"a": "hello",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "a: | hello") {
		t.Errorf("expected 'a: | hello', got:\n%s", result)
	}
}

func TestMarshalTypedMapBool(t *testing.T) {
	m := map[string]bool{
		"flag": true,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "flag: true") {
		t.Errorf("expected 'flag: true', got:\n%s", result)
	}
}

func TestMarshalStruct(t *testing.T) {
	type Config struct {
		Name  string
		Value int
	}
	c := Config{Name: "test", Value: 42}
	result, err := tickle.Marshal(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `Name: | test
Value: 42
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalStructWithTickleTag(t *testing.T) {
	type Config struct {
		Name  string `ms:"name"`
		Value int    `ms:"value"`
	}
	c := Config{Name: "test", Value: 42}
	result, err := tickle.Marshal(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `name: | test
value: 42
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalStructWithOmitEmpty(t *testing.T) {
	type Config struct {
		Name  string `ms:"name,omitempty"`
		Value int    `ms:"value,omitempty"`
	}
	c := Config{Name: "test", Value: 0}
	result, err := tickle.Marshal(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "name: | test\n"
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalStructWithIgnoredField(t *testing.T) {
	type Config struct {
		Name string `ms:"name"`
		Skip int    `ms:"-"`
	}
	c := Config{Name: "test", Skip: 99}
	result, err := tickle.Marshal(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result, "Skip") || strings.Contains(result, "skip") {
		t.Errorf("ignored field should not appear, got:\n%s", result)
	}
	if !strings.Contains(result, "name: | test") {
		t.Errorf("expected 'name: | test', got:\n%s", result)
	}
}

func TestMarshalNestedStruct(t *testing.T) {
	type Inner struct {
		K1 string
	}
	type Outer struct {
		Inner Inner
	}
	o := Outer{Inner: Inner{K1: "v1"}}
	result, err := tickle.Marshal(o)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `Inner: {
    K1: | v1
}
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalCycleInMap(t *testing.T) {
	m := map[string]any{
		"key": "value",
	}
	m["self"] = m

	_, err := tickle.Marshal(m)
	if err == nil {
		t.Fatal("expected error for cycle in map")
	}
	if _, ok := err.(*tickle.MarshalError); !ok {
		t.Errorf("expected tickle.MarshalError, got %T", err)
	}
}

func TestMarshalCycleInSlice(t *testing.T) {
	s := []any{"value"}
	s = append(s, s)

	_, err := tickle.Marshal(s)
	if err == nil {
		t.Fatal("expected error for cycle in slice")
	}
	if _, ok := err.(*tickle.MarshalError); !ok {
		t.Errorf("expected tickle.MarshalError, got %T", err)
	}
}

func TestMarshalUnsupportedMapKeyType(t *testing.T) {
	m := map[int]string{1: "a"}
	_, err := tickle.Marshal(m)
	if err == nil {
		t.Fatal("expected error for non-string map key")
	}
	if _, ok := err.(*tickle.MarshalError); !ok {
		t.Errorf("expected tickle.MarshalError, got %T", err)
	}
}

func TestMarshalUnsupportedListElement(t *testing.T) {
	type unsupported struct{}
	s := []any{unsupported{}}
	_, err := tickle.Marshal(s)
	if err == nil {
		t.Fatal("expected error for unsupported list element")
	}
	if _, ok := err.(*tickle.MarshalError); !ok {
		t.Errorf("expected tickle.MarshalError, got %T", err)
	}
}

func TestMarshalFloatTrailingZeros(t *testing.T) {
	m := map[string]any{
		"val": 1.20,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Go %%g format removes trailing zeros
	if !strings.Contains(result, "val: 1.2") {
		t.Errorf("expected 'val: 1.2' (Go %%g format), got:\n%s", result)
	}
}

func TestMarshalFloatInf(t *testing.T) {
	m := map[string]any{
		"val": math.Inf(1),
	}
	_, err := tickle.Marshal(m)
	if err == nil {
		t.Fatal("expected error for inf float")
	}
}

func TestMarshalFloatNaN(t *testing.T) {
	m := map[string]any{
		"val": math.NaN(),
	}
	_, err := tickle.Marshal(m)
	if err == nil {
		t.Fatal("expected error for NaN float")
	}
}

func TestMarshalSliceOfAny(t *testing.T) {
	m := map[string]any{
		"slice": []any{1, "short", true, 3.14},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `slice: [1, "short", true, 3.14]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalSliceOfInt(t *testing.T) {
	m := map[string]any{
		"slice": []int{1, 2, 3},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `slice: [1, 2, 3]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalSliceOfString(t *testing.T) {
	m := map[string]any{
		"slice": []string{"hi", "yo"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `slice: ["hi", "yo"]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalSliceOfBool(t *testing.T) {
	m := map[string]any{
		"slice": []bool{true, false},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `slice: [true, false]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalSliceMixedSimple(t *testing.T) {
	m := map[string]any{
		"slice": []any{1, true, "hi"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `slice: [1, true, "hi"]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalMapWithOnlyNilValues(t *testing.T) {
	m := map[string]any{
		"key1": nil,
		"key2": nil,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := ``
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalMultilineStringInList(t *testing.T) {
	m := map[string]any{
		"list": []any{"line 1\nline 2"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [
    ~~~
    line 1
    line 2\
    ~~~
]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalNestedMapInList(t *testing.T) {
	m := map[string]any{
		"list": []any{map[string]any{"k": "v"}},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `list: [
    {
        k: | v
    }
]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalNestedListInList(t *testing.T) {
	m := map[string]any{
		"list": []any{[]int{1, 2, 3}},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: [
    [1, 2, 3]
]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalUint64(t *testing.T) {
	m := map[string]any{
		"val": uint64(18446744073709551615),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 18446744073709551615") {
		t.Errorf("expected 'val: 18446744073709551615', got:\n%s", result)
	}
}

func TestMarshalFloat32(t *testing.T) {
	m := map[string]any{
		"val": float32(3.14),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 3.14") {
		t.Errorf("expected 'val: 3.14', got:\n%s", result)
	}
}

func TestMarshalInt8(t *testing.T) {
	m := map[string]any{
		"val": int8(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 42") {
		t.Errorf("expected 'val: 42', got:\n%s", result)
	}
}

func TestMarshalInt16(t *testing.T) {
	m := map[string]any{
		"val": int16(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 42") {
		t.Errorf("expected 'val: 42', got:\n%s", result)
	}
}

func TestMarshalInt32(t *testing.T) {
	m := map[string]any{
		"val": int32(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 42") {
		t.Errorf("expected 'val: 42', got:\n%s", result)
	}
}

func TestMarshalUint8(t *testing.T) {
	m := map[string]any{
		"val": uint8(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 42") {
		t.Errorf("expected 'val: 42', got:\n%s", result)
	}
}

func TestMarshalUint16(t *testing.T) {
	m := map[string]any{
		"val": uint16(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 42") {
		t.Errorf("expected 'val: 42', got:\n%s", result)
	}
}

func TestMarshalUint32(t *testing.T) {
	m := map[string]any{
		"val": uint32(42),
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "val: 42") {
		t.Errorf("expected 'val: 42', got:\n%s", result)
	}
}

func TestMarshalDurationTyped(t *testing.T) {
	m := map[string]time.Duration{
		"dur": 5 * time.Second,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "dur: 5s") {
		t.Errorf("expected 'dur: 5s', got:\n%s", result)
	}
}

func TestMarshalMapStringAny(t *testing.T) {
	m := map[string]map[string]any{
		"outer": {
			"inner": "value",
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
	if !strings.Contains(result, "inner: | value") {
		t.Errorf("expected 'inner: | value', got:\n%s", result)
	}
}

func TestMarshalMapStringInt(t *testing.T) {
	m := map[string]int{
		"a": 1,
		"b": 2,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "a: 1") {
		t.Errorf("expected 'a: 1', got:\n%s", result)
	}
	if !strings.Contains(result, "b: 2") {
		t.Errorf("expected 'b: 2', got:\n%s", result)
	}
}

func TestMarshalMapStringFloat64(t *testing.T) {
	m := map[string]float64{
		"pi": 3.14159,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "pi: 3.14159") {
		t.Errorf("expected 'pi: 3.14159', got:\n%s", result)
	}
}

func TestMarshalMapStringBool(t *testing.T) {
	m := map[string]bool{
		"flag": true,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "flag: true") {
		t.Errorf("expected 'flag: true', got:\n%s", result)
	}
}

func TestMarshalMapStringString(t *testing.T) {
	m := map[string]string{
		"key": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "key: | value") {
		t.Errorf("expected 'key: | value', got:\n%s", result)
	}
}

func TestMarshalMapStringDuration(t *testing.T) {
	m := map[string]time.Duration{
		"dur": 1 * time.Second,
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "dur: 1s") {
		t.Errorf("expected 'dur: 1s', got:\n%s", result)
	}
}

func TestMarshalKeyStartingWithNumber(t *testing.T) {
	m := map[string]any{
		"123key": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 123key matches ^[a-zA-Z0-9_]+$ so it should NOT be quoted
	if strings.Contains(result, `"123key"`) {
		t.Errorf("expected unquoted '123key', got:\n%s", result)
	}
}

func TestMarshalKeyWithUnderscore(t *testing.T) {
	m := map[string]any{
		"key_name": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result, `"key_name"`) {
		t.Errorf("expected unquoted 'key_name', got:\n%s", result)
	}
}

func TestMarshalKeyWithSpace(t *testing.T) {
	m := map[string]any{
		"key name": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, `"key name"`) {
		t.Errorf("expected quoted 'key name', got:\n%s", result)
	}
}

func TestMarshalKeyWithHyphen(t *testing.T) {
	m := map[string]any{
		"key-name": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, `"key-name"`) {
		t.Errorf("expected quoted 'key-name', got:\n%s", result)
	}
}

func TestMarshalKeyWithAsterisk(t *testing.T) {
	m := map[string]any{
		"key*name": "value",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, `"key*name"`) {
		t.Errorf("expected quoted 'key*name', got:\n%s", result)
	}
}

func TestMarshalSliceOfMaps(t *testing.T) {
	m := map[string]any{
		"slices": []any{
			map[string]any{"a": 1},
			map[string]any{"b": 2},
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "slices: [") {
		t.Errorf("expected 'slices: [', got:\n%s", result)
	}
}

func TestMarshalMapWithMapStringIntValue(t *testing.T) {
	m := map[string]any{
		"outer": map[string]int{
			"a": 1,
			"b": 2,
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
}

func TestMarshalMapWithSliceStringValue(t *testing.T) {
	m := map[string]any{
		"outer": []string{"short", "hi"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: [") {
		t.Errorf("expected 'outer: [', got:\n%s", result)
	}
}

func TestMarshalMapWithSliceIntValue(t *testing.T) {
	m := map[string]any{
		"outer": []int{1, 2, 3},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: [1, 2, 3]") {
		t.Errorf("expected 'outer: [1, 2, 3]', got:\n%s", result)
	}
}

func TestMarshalMapWithSliceBoolValue(t *testing.T) {
	m := map[string]any{
		"outer": []bool{true, false},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "outer: [true, false]") {
		t.Errorf("expected 'outer: [true, false]', got:\n%s", result)
	}
}

func TestMarshalSliceOfStringExact6Chars(t *testing.T) {
	// String of exactly 6 characters should be multi-line
	m := map[string]any{
		"list": []string{"123456"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 6 chars is NOT less than 6, so should be multi-line
	if strings.Contains(result, `[`) && strings.Contains(result, `]`) && !strings.Contains(result, "\n") {
		t.Errorf("expected multi-line list for 6-char string, got:\n%s", result)
	}
}

func TestMarshalSliceOfString5Chars(t *testing.T) {
	// String of exactly 5 characters should be single-line
	m := map[string]any{
		"list": []string{"12345"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `list: ["12345"]
`
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalMapStringMapStringAny(t *testing.T) {
	m := map[string]map[string]any{
		"outer": {
			"inner": map[string]any{
				"deep": "value",
			},
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
	if !strings.Contains(result, "inner: {") {
		t.Errorf("expected 'inner: {', got:\n%s", result)
	}
	if !strings.Contains(result, "deep: | value") {
		t.Errorf("expected 'deep: | value', got:\n%s", result)
	}
}

func TestMarshalMapStringSliceInt(t *testing.T) {
	m := map[string][]int{
		"outer": {1, 2, 3},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "outer: [1, 2, 3]") {
		t.Errorf("expected 'outer: [1, 2, 3]', got:\n%s", result)
	}
}

func TestMarshalMapStringSliceString(t *testing.T) {
	m := map[string][]string{
		"outer": {"short", "hi"},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, `outer: ["short", "hi"]`) {
		t.Errorf("expected 'outer: [\"short\", \"hi\"]', got:\n%s", result)
	}
}

func TestMarshalMapStringSliceBool(t *testing.T) {
	m := map[string][]bool{
		"outer": {true, false},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: [true, false]") {
		t.Errorf("expected 'outer: [true, false]', got:\n%s", result)
	}
}

func TestMarshalMapStringSliceInt64(t *testing.T) {
	m := map[string][]int64{
		"outer": {1, 2, 3},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: [1, 2, 3]") {
		t.Errorf("expected 'outer: [1, 2, 3]', got:\n%s", result)
	}
}

func TestMarshalMapStringSliceUint64(t *testing.T) {
	m := map[string][]uint64{
		"outer": {1, 2, 3},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: [1, 2, 3]") {
		t.Errorf("expected 'outer: [1, 2, 3]', got:\n%s", result)
	}
}

func TestMarshalMapStringSliceFloat64(t *testing.T) {
	m := map[string][]float64{
		"outer": {1.0, 2.0, 3.0},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: [1, 2, 3]") {
		t.Errorf("expected 'outer: [1, 2, 3]', got:\n%s", result)
	}
}

func TestMarshalEmptyString(t *testing.T) {
	m := map[string]any{
		"key": "",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, `| `) {
		t.Errorf("expected empty pipe string, got:\n%s", result)
	}
}

func TestMarshalStringWithOnlyWhitespace(t *testing.T) {
	m := map[string]any{
		"key": "   ",
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// A whitespace-only string is whitespace-sensitive, so it cannot use a
	// pipe string (which would trim to nothing) and is emitted quoted.
	expected := "key: \"   \"\n"
	if result != expected {
		t.Errorf("expected:\n%s\n\ngot:\n%s", expected, result)
	}
}

func TestMarshalComplexNested(t *testing.T) {
	m := map[string]any{
		"config": map[string]any{
			"database": map[string]any{
				"host":     "localhost",
				"port":     5432,
				"enabled":  true,
				"metadata": nil,
			},
			"features": []string{"auth", "12345"},
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "config: {") {
		t.Errorf("expected 'config: {', got:\n%s", result)
	}
	if !strings.Contains(result, "database: {") {
		t.Errorf("expected 'database: {', got:\n%s", result)
	}
	if !strings.Contains(result, "host: | localhost") {
		t.Errorf("expected 'host: | localhost', got:\n%s", result)
	}
	if !strings.Contains(result, "port: 5432") {
		t.Errorf("expected 'port: 5432', got:\n%s", result)
	}
	if !strings.Contains(result, "enabled: true") {
		t.Errorf("expected 'enabled: true', got:\n%s", result)
	}
	if strings.Contains(result, "metadata") {
		t.Errorf("nil value 'metadata' should be omitted, got:\n%s", result)
	}
	// "auth" and "logging" are short strings (< 6 chars), so they should be in single-line list
	if !strings.Contains(result, `features: ["auth", "12345"]`) {
		t.Errorf("expected 'features: [\"auth\", \"12345\"]', got:\n%s", result)
	}
}

func TestMarshalDeeplyNested(t *testing.T) {
	m := map[string]any{
		"level1": map[string]any{
			"level2": map[string]any{
				"level3": map[string]any{
					"level4": "deep",
				},
			},
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "level1: {") {
		t.Errorf("expected 'level1: {', got:\n%s", result)
	}
	if !strings.Contains(result, "level2: {") {
		t.Errorf("expected 'level2: {', got:\n%s", result)
	}
	if !strings.Contains(result, "level3: {") {
		t.Errorf("expected 'level3: {', got:\n%s", result)
	}
	if !strings.Contains(result, "level4: | deep") {
		t.Errorf("expected 'level4: | deep', got:\n%s", result)
	}
}

func TestMarshalMapStringMapStringInt(t *testing.T) {
	m := map[string]map[string]int{
		"outer": {
			"a": 1,
			"b": 2,
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
}

func TestMarshalMapStringMapStringBool(t *testing.T) {
	m := map[string]map[string]bool{
		"outer": {
			"flag": true,
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
}

func TestMarshalMapStringMapStringString(t *testing.T) {
	m := map[string]map[string]string{
		"outer": {
			"key": "value",
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
}

func TestMarshalMapStringMapStringDuration(t *testing.T) {
	m := map[string]map[string]time.Duration{
		"outer": {
			"dur": 1 * time.Second,
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
}

func TestMarshalMapStringMapStringFloat64(t *testing.T) {
	m := map[string]map[string]float64{
		"outer": {
			"pi": 3.14,
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
}

func TestMarshalMapStringMapStringMapStringAny(t *testing.T) {
	m := map[string]map[string]map[string]any{
		"outer": {
			"inner": {
				"deep": "value",
			},
		},
	}
	result, err := tickle.Marshal(m)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "outer: {") {
		t.Errorf("expected 'outer: {', got:\n%s", result)
	}
	if !strings.Contains(result, "inner: {") {
		t.Errorf("expected 'inner: {', got:\n%s", result)
	}
	if !strings.Contains(result, "deep: | value") {
		t.Errorf("expected 'deep: | value', got:\n%s", result)
	}
}

type StructA struct {
	FieldA string
	FieldB int
}

func TestMarshalMapOfSliceOfStruct(t *testing.T) {
	m := map[string]any{
		"As": []StructA{
			{
				FieldA: "textA",
				FieldB: 1,
			},
		},
	}
	s, err := tickle.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("marshalled: %s", s)
	target := `As: [
    {
        FieldA: | textA
        FieldB: 1
    }
]
`
	if target != s {
		t.Fatalf("expected:\n%s\n\ngot:\n%s\n", target, s)
	}
}

func TestMarshalMapOfMapOfStruct(t *testing.T) {
	m := map[string]any{
		"As": map[string]StructA{
			"Bs": {
				FieldA: "textA",
				FieldB: 1,
			},
		},
	}
	s, err := tickle.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("marshalled: %s", s)
	target := `As: {
    Bs: {
        FieldA: | textA
        FieldB: 1
    }
}
`
	if target != s {
		t.Fatalf("expected:\n%s\n\ngot:\n%s\n", target, s)
	}
}
