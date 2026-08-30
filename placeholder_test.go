package tickle_test

import (
	"reflect"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

// mapResolver builds a Resolver backed by the given map of values.
func mapResolver(m map[string]any) tickle.Resolver {
	return func(name string) (any, bool) {
		v, ok := m[name]
		return v, ok
	}
}

func mustParseWithResolver(t *testing.T, input string, resolver tickle.Resolver) map[string]any {
	t.Helper()
	m := make(map[string]any)
	if err := tickle.ParseWithResolver([]byte(input), m, resolver); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return m
}

func TestPlaceholderString(t *testing.T) {
	input := `web_api_key: $(E:SAMPLE_API_KEY)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"E:SAMPLE_API_KEY": "secret-key-123",
	}))
	if m["web_api_key"] != "secret-key-123" {
		t.Errorf("expected 'secret-key-123', got %v", m["web_api_key"])
	}
}

func TestPlaceholderInteger(t *testing.T) {
	input := `max_tokens: $(MAX_TOKENS)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"MAX_TOKENS": 4096,
	}))
	if m["max_tokens"] != int64(4096) {
		t.Errorf("expected int64(4096), got %v", m["max_tokens"])
	}
}

func TestPlaceholderUnsignedInteger(t *testing.T) {
	input := `size: $(SIZE)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"SIZE": uint64(1 << 30),
	}))
	if m["size"] != uint64(1<<30) {
		t.Errorf("expected uint64(%d), got %v", uint64(1<<30), m["size"])
	}
}

func TestPlaceholderFloat(t *testing.T) {
	input := `ratio: $(RATIO)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"RATIO": 3.14,
	}))
	if m["ratio"] != 3.14 {
		t.Errorf("expected 3.14, got %v", m["ratio"])
	}
}

func TestPlaceholderBool(t *testing.T) {
	input := `enabled: $(API:enabled)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"API:enabled": true,
	}))
	if m["enabled"] != true {
		t.Errorf("expected true, got %v", m["enabled"])
	}
}

func TestPlaceholderDuration(t *testing.T) {
	input := `timeout: $(TIMEOUT)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"TIMEOUT": 30 * time.Second,
	}))
	if m["timeout"] != 30*time.Second {
		t.Errorf("expected %v, got %v", 30*time.Second, m["timeout"])
	}
}

func TestPlaceholderNameWithUnderscoreAndDigits(t *testing.T) {
	input := `port: $(port_123)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"port_123": 8080,
	}))
	if m["port"] != int64(8080) {
		t.Errorf("expected int64(8080), got %v", m["port"])
	}
}

func TestPlaceholderNameWithColon(t *testing.T) {
	input := `user: $(E:USER)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"E:USER": "alice",
	}))
	if m["user"] != "alice" {
		t.Errorf("expected 'alice', got %v", m["user"])
	}
}

func TestPlaceholderInList(t *testing.T) {
	input := `items: [$(A), $(B), 3]`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"A": "one",
		"B": true,
	}))

	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["items"])
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0] != "one" {
		t.Errorf("item 0: expected 'one', got %v", items[0])
	}
	if items[1] != true {
		t.Errorf("item 1: expected true, got %v", items[1])
	}
	if items[2] != int64(3) {
		t.Errorf("item 2: expected int64(3), got %v", items[2])
	}
}

func TestPlaceholderInNestedMap(t *testing.T) {
	input := `outer: {
    inner: $(INNER)
}`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"INNER": "nested-value",
	}))

	outer, ok := m["outer"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at outer, got %T", m["outer"])
	}
	if outer["inner"] != "nested-value" {
		t.Errorf("inner: expected 'nested-value', got %v", outer["inner"])
	}
}

func TestPlaceholderMultiple(t *testing.T) {
	input := `a: $(X)
b: $(Y)
c: $(Z)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"X": "x-value",
		"Y": int64(2),
		"Z": false,
	}))
	if m["a"] != "x-value" {
		t.Errorf("a: expected 'x-value', got %v", m["a"])
	}
	if m["b"] != int64(2) {
		t.Errorf("b: expected int64(2), got %v", m["b"])
	}
	if m["c"] != false {
		t.Errorf("c: expected false, got %v", m["c"])
	}
}

func TestPlaceholderReused(t *testing.T) {
	input := `a: $(SHARED)
b: $(SHARED)`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"SHARED": "same",
	}))
	if m["a"] != "same" || m["b"] != "same" {
		t.Errorf("expected both to be 'same', got a=%v b=%v", m["a"], m["b"])
	}
}

func TestPlaceholderMixedWithLiterals(t *testing.T) {
	input := `name: $(NAME)
count: 5
flag: true`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"NAME": "widget",
	}))
	if m["name"] != "widget" {
		t.Errorf("name: expected 'widget', got %v", m["name"])
	}
	if m["count"] != int64(5) {
		t.Errorf("count: expected int64(5), got %v", m["count"])
	}
	if m["flag"] != true {
		t.Errorf("flag: expected true, got %v", m["flag"])
	}
}

func TestPlaceholderNoPlaceholdersWithResolver(t *testing.T) {
	// A resolver is provided but the input contains no placeholders.
	input := `a: 1
b: "two"`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"UNUSED": "should not be called",
	}))
	if m["a"] != int64(1) || m["b"] != "two" {
		t.Errorf("unexpected result: %v", m)
	}
}

func TestPlaceholderNilResolverErrors(t *testing.T) {
	input := `a: $(X)`
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, nil)
	if err == nil {
		t.Fatal("expected error for placeholder with nil resolver")
	}
}

func TestPlaceholderUnresolved(t *testing.T) {
	input := `a: $(MISSING)`
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, mapResolver(map[string]any{}))
	if err != nil {
		t.Fatal(err)
	}
}

func TestPlaceholderUnresolvedValues(t *testing.T) {
	input := `
		a1: $(MISSING)
		a2: {
			b21: | exists
			b22: $(MISSING)
			b23: [ 1 $(MISSING) 2 ]
		}
		b23: [ $(MISSING) 2 3 ]

	`
	m := map[string]any{}
	err := tickle.ParseWithResolver([]byte(input), m, mapResolver(map[string]any{}))
	if err != nil {
		t.Fatal(err)
	}
	target := map[string]any{
		"a2": map[string]any{
			"b21": "exists",
			"b23": []any{int64(1), int64(2)},
		},
		"b23": []any{int64(2), int64(3)},
	}
	t.Logf("m: %v", m)
	if !isEqual(m, target) {
		t.Fatal("expected m to be equal with target")
	}
}

func TestPlaceholderUnsupportedTypeError(t *testing.T) {
	input := `a: $(X)`
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, mapResolver(map[string]any{
		"X": []int{1, 2, 3}, // unsupported type
	}))
	if err == nil {
		t.Fatal("expected error for unsupported placeholder value type")
	}
}

func TestPlaceholderUnterminatedError(t *testing.T) {
	input := `a: $(X`
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, mapResolver(map[string]any{}))
	if err == nil {
		t.Fatal("expected error for unterminated placeholder")
	}
}

func TestPlaceholderEmptyNameError(t *testing.T) {
	input := `a: $()`
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, mapResolver(map[string]any{}))
	if err == nil {
		t.Fatal("expected error for empty placeholder name")
	}
}

func TestPlaceholderInvalidCharError(t *testing.T) {
	input := `a: $(X Y)` // space is not a valid placeholder character
	m := make(map[string]any)
	err := tickle.ParseWithResolver([]byte(input), m, mapResolver(map[string]any{}))
	if err == nil {
		t.Fatal("expected error for invalid placeholder name character")
	}
}

func TestPlaceholderBareDollarError(t *testing.T) {
	input := `a: $X` // not a valid placeholder (missing parentheses)
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for bare dollar sign")
	}
}

func TestPlaceholderTaskExample(t *testing.T) {
	input := `web_api_key: $(E:SAMPLE_API_KEY)  # evaluates to a string
max_tokens: $(MAX_TOKENS)  # evaluates to an integer
enabled: $(API:enabled)  # evaluates to a boolean`

	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"E:SAMPLE_API_KEY": "sk-abc123",
		"MAX_TOKENS":       int64(8192),
		"API:enabled":      true,
	}))

	if m["web_api_key"] != "sk-abc123" {
		t.Errorf("web_api_key: expected 'sk-abc123', got %v", m["web_api_key"])
	}
	if m["max_tokens"] != int64(8192) {
		t.Errorf("max_tokens: expected int64(8192), got %v", m["max_tokens"])
	}
	if m["enabled"] != true {
		t.Errorf("enabled: expected true, got %v", m["enabled"])
	}
}

func isEqual(a, b any) bool {
	v1 := reflect.ValueOf(a)
	v2 := reflect.ValueOf(b)
	return isEqualValues(v1, v2)
}

func isEqualValues(v1, v2 reflect.Value) bool {
	if v1.Type() != v2.Type() {
		return false
	}
	switch v1.Kind() {
	case reflect.Map:
		if v1.Len() != v2.Len() {
			return false
		}
		it := v1.MapRange()
		for it.Next() {
			if !isEqualValues(it.Value(), v2.MapIndex(it.Key())) {
				return false
			}
		}
		return true
	case reflect.Slice:
		if v1.Len() != v2.Len() {
			return false
		}
		for i, v := range v1.Seq2() {
			if !isEqualValues(v, v2.Index(int(i.Int()))) {
				return false
			}
		}
		return true
	case reflect.Interface:
		return isEqualValues(v1.Elem(), v2.Elem())
	case reflect.Struct:
		panic("unsupported")
	default:
		return v1.Equal(v2)
	}
}
