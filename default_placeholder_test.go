package tickle_test

import (
	"strings"
	"testing"
	"time"

	"codeberg.org/yuce/go-tickle"
)

func TestDefaultPlaceholderString(t *testing.T) {
	input := `source = "www"
component: {
    data_source: $(source)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	component, ok := m["component"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at component, got %T", m["component"])
	}
	if component["data_source"] != "www" {
		t.Errorf("expected 'www', got %v", component["data_source"])
	}
}

func TestDefaultPlaceholderInteger(t *testing.T) {
	input := `port = 8080
server: {
    port: $(port)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	server, ok := m["server"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at server, got %T", m["server"])
	}
	if server["port"] != int64(8080) {
		t.Errorf("expected int64(8080), got %v", server["port"])
	}
}

func TestDefaultPlaceholderBool(t *testing.T) {
	input := `debug = true
app: {
    debug: $(debug)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	app, ok := m["app"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at app, got %T", m["app"])
	}
	if app["debug"] != true {
		t.Errorf("expected true, got %v", app["debug"])
	}
}

func TestDefaultPlaceholderFloat(t *testing.T) {
	input := `ratio = 3.14
config: {
    ratio: $(ratio)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	config, ok := m["config"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at config, got %T", m["config"])
	}
	if config["ratio"] != 3.14 {
		t.Errorf("expected 3.14, got %v", config["ratio"])
	}
}

func TestDefaultPlaceholderDuration(t *testing.T) {
	input := `timeout = 30s
server: {
    timeout: $(timeout)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	server, ok := m["server"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at server, got %T", m["server"])
	}
	if server["timeout"] != 30*time.Second {
		t.Errorf("expected 30s, got %v", server["timeout"])
	}
}

func TestDefaultPlaceholderInList(t *testing.T) {
	input := `item = "hello"
items: [$(item), 42]`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	items, ok := m["items"].([]any)
	if !ok {
		t.Fatalf("expected list, got %T", m["items"])
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0] != "hello" {
		t.Errorf("item 0: expected 'hello', got %v", items[0])
	}
	if items[1] != int64(42) {
		t.Errorf("item 1: expected int64(42), got %v", items[1])
	}
}

func TestDefaultPlaceholderWithResolverOverride(t *testing.T) {
	input := `name = "default-name"
user: {
    name: $(name)
}`
	m := make(map[string]any)
	resolver := func(n string) (any, bool) {
		if n == "name" {
			return "external-name", true
		}
		return nil, false
	}
	if err := tickle.ParseWithResolver([]byte(input), m, resolver); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	user, ok := m["user"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at user, got %T", m["user"])
	}
	if user["name"] != "external-name" {
		t.Errorf("expected 'external-name', got %v", user["name"])
	}
}

func TestDefaultPlaceholderWithResolverFallback(t *testing.T) {
	input := `name = "default-name"
user: {
    name: $(name)
}`
	m := make(map[string]any)
	resolver := func(n string) (any, bool) {
		return nil, false // resolver doesn't provide a value
	}
	if err := tickle.ParseWithResolver([]byte(input), m, resolver); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	user, ok := m["user"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at user, got %T", m["user"])
	}
	if user["name"] != "default-name" {
		t.Errorf("expected 'default-name', got %v", user["name"])
	}
}

func TestDefaultPlaceholderNilResolver(t *testing.T) {
	input := `greeting = "hello world"
msg: $(greeting)`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["msg"] != "hello world" {
		t.Errorf("expected 'hello world', got %v", m["msg"])
	}
}

func TestDefaultPlaceholderMultiple(t *testing.T) {
	input := `host = "localhost"
port = 8080
debug = false
server: {
    host: $(host)
    port: $(port)
    debug: $(debug)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	server, ok := m["server"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at server, got %T", m["server"])
	}
	if server["host"] != "localhost" {
		t.Errorf("host: expected 'localhost', got %v", server["host"])
	}
	if server["port"] != int64(8080) {
		t.Errorf("port: expected int64(8080), got %v", server["port"])
	}
	if server["debug"] != false {
		t.Errorf("debug: expected false, got %v", server["debug"])
	}
}

func TestDefaultPlaceholderReused(t *testing.T) {
	input := `base = "prefix"
a: $(base)
b: $(base)`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["a"] != "prefix" {
		t.Errorf("a: expected 'prefix', got %v", m["a"])
	}
	if m["b"] != "prefix" {
		t.Errorf("b: expected 'prefix', got %v", m["b"])
	}
}

func TestDefaultPlaceholderDuplicateError(t *testing.T) {
	input := `name = "first"
name = "second"`
	m := make(map[string]any)
	err := tickle.Parse([]byte(input), m)
	if err == nil {
		t.Fatal("expected error for duplicate placeholder definition")
	}
}

func TestDefaultPlaceholderWithMapValue(t *testing.T) {
	input := `opts = {key: "val", num: 42}
config: {
    opts: $(opts)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	config, ok := m["config"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at config, got %T", m["config"])
	}
	opts, ok := config["opts"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at opts, got %T", config["opts"])
	}
	if opts["key"] != "val" {
		t.Errorf("key: expected 'val', got %v", opts["key"])
	}
	if opts["num"] != int64(42) {
		t.Errorf("num: expected int64(42), got %v", opts["num"])
	}
}

func TestDefaultPlaceholderWithListValue(t *testing.T) {
	input := `items = ["a", "b", "c"]
config: {
    items: $(items)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	config, ok := m["config"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at config, got %T", m["config"])
	}
	items, ok := config["items"].([]any)
	if !ok {
		t.Fatalf("expected list at items, got %T", config["items"])
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	if items[0] != "a" || items[1] != "b" || items[2] != "c" {
		t.Errorf("unexpected items: %v", items)
	}
}

func TestDefaultPlaceholderWithPipeString(t *testing.T) {
	input := `cmd = | echo "hello"
config: {
    cmd: $(cmd)
}`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	config, ok := m["config"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at config, got %T", m["config"])
	}
	if config["cmd"] != `echo "hello"` {
		t.Errorf("expected 'echo \"hello\"', got %v", config["cmd"])
	}
}

func TestDefaultPlaceholderNotInOutput(t *testing.T) {
	input := `name = "default"
key: $(name)`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The default definition itself should not appear in the output
	if _, exists := m["name"]; exists {
		t.Error("placeholder default 'name' should not appear in output")
	}
	if m["key"] != "default" {
		t.Errorf("key: expected 'default', got %v", m["key"])
	}
}

func TestDefaultPlaceholderMixedWithRegularKeys(t *testing.T) {
	input := `host = "localhost"
port = 9090
server: {
    host: $(host)
    port: $(port)
}
other: "value"`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	server, ok := m["server"].(map[string]any)
	if !ok {
		t.Fatalf("expected map at server, got %T", m["server"])
	}
	if server["host"] != "localhost" {
		t.Errorf("host: expected 'localhost', got %v", server["host"])
	}
	if server["port"] != int64(9090) {
		t.Errorf("port: expected int64(9090), got %v", server["port"])
	}
	if m["other"] != "value" {
		t.Errorf("other: expected 'value', got %v", m["other"])
	}
}

func TestDefaultPlaceholderWithComma(t *testing.T) {
	input := `a = "x", b = "y"
key1: $(a)
key2: $(b)`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["key1"] != "x" {
		t.Errorf("key1: expected 'x', got %v", m["key1"])
	}
	if m["key2"] != "y" {
		t.Errorf("key2: expected 'y', got %v", m["key2"])
	}
}

func TestDefaultPlaceholderUnderscoreAndDigits(t *testing.T) {
	input := `my_var_1 = 42
result: $(my_var_1)`
	m := make(map[string]any)
	if err := tickle.Parse([]byte(input), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["result"] != int64(42) {
		t.Errorf("expected int64(42), got %v", m["result"])
	}
}

// TestDefaultPlaceholderFormatStringRejected verifies that a format string is
// not accepted as a placeholder default value. Such a value used to be stored
// unresolved and panicked during rendering once it was referenced by another
// format string; it is now rejected at parse time.
func TestDefaultPlaceholderFormatStringRejected(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"referenced by a format string", "name = \"John\"\nx = f\"hi $(name)\"\na: f\"$(x)!\""},
		{"referenced by a plain placeholder", "name = \"John\"\nx = f\"hi $(name)\"\na: $(x)"},
		{"never referenced", "name = \"John\"\nx = f\"hi $(name)\"\ny = 1"},
		{"pipe string", "cmd = f| echo $(greeting)\ngreeting = \"hi\""},
		{"raw block", "msg = f~~~\n    Dear $(name)\n~~~\nname = \"John\""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := make(map[string]any)
			err := tickle.Parse([]byte(tc.input), m)
			if err == nil {
				t.Fatalf("expected an error, got none (output: %#v)", m)
			}
			if !strings.Contains(err.Error(), "cannot be a format string") {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestDefaultPlaceholderFormatStringRejectedWithResolver checks that the
// rejection also applies when a resolver is configured, since it depends on the
// file rather than on the values supplied at run time.
func TestDefaultPlaceholderFormatStringRejectedWithResolver(t *testing.T) {
	input := "name = \"John\"\nx = f\"hi $(name)\"\na: f\"$(x)!\""
	m := make(map[string]any)
	resolver := func(name string) (any, bool) { return "Jane", name == "name" }
	err := tickle.ParseWithResolver([]byte(input), m, resolver)
	if err == nil {
		t.Fatalf("expected an error, got none (output: %#v)", m)
	}
	if !strings.Contains(err.Error(), "cannot be a format string") {
		t.Errorf("unexpected error: %v", err)
	}
}
