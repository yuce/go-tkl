package tickle_test

import (
	"testing"
)

func TestScratchFormat(t *testing.T) {
	input := `
greeting: f| Greetings $(name)
price_message: f'Total Price is $(price) TL'
api_header: f| api_$(key)
welcome: f~~~
    Dear $(name) $(surname),

    Welcome to our site $(site_name).
~~~
list2: [ f"a $(x) b", 1, f"c $(y) d" ]
dotted.a.b: f"| $(name) |"
nested: { a: 1, inner: f"$(name)-$(name)", "quoted": f"q $(name)" }
`
	m := mustParseWithResolver(t, input, mapResolver(map[string]any{
		"name":      "John",
		"price":     12.5,
		"key":       "secret",
		"surname":   "Doe",
		"site_name": "API Central",
		"x":         "X",
		"y":         "Y",
	}))
	if m["greeting"] != "Greetings John" {
		t.Errorf("greeting = %q", m["greeting"])
	}
	if m["price_message"] != "Total Price is 12.5 TL" {
		t.Errorf("price_message = %q", m["price_message"])
	}
	if m["api_header"] != "api_secret" {
		t.Errorf("api_header = %q", m["api_header"])
	}
	if m["welcome"] != "Dear John Doe,\n\nWelcome to our site API Central.\n" {
		t.Errorf("welcome = %q", m["welcome"])
	}
	if m["dotted"].(map[string]any)["a"].(map[string]any)["b"] != "| John |" {
		t.Errorf("dotted.a.b = %q", m["dotted"])
	}
}

func TestScratchDefaults(t *testing.T) {
	input := `
welcome_message: f| Dear $(name) $(surname), Welcome to our site $(site_name).
name = "John"
surname = "Doe"
site_name = | API Central
`
	m := mustParse(t, input)
	t.Logf("%#v", m)
	if m["welcome_message"] != "Dear John Doe, Welcome to our site API Central." {
		t.Errorf("got %q", m["welcome_message"])
	}
}
