// Example: Tickle format strings.
//
// A format string mixes literal text with placeholders and is rendered to its
// final form only after every placeholder has been resolved. It is written by
// prepending "f" to a string, in any of the four supported forms:
//
//   - Double-quoted:  f"Greetings $(name)"
//   - Single-quoted:  f'Total Price is $(price) TL'
//   - Pipe-style:     f| api_$(key)
//   - Multiline:      a raw string block opened with "f~~~" instead of "~~~".
package main

import (
	"fmt"

	"codeberg.org/yuce/go-tickle"
)

const formatTickle = `
greeting: f"Greetings $(name)"
price_message: f'Total Price is $(price) TL'
api_header: f| api_$(key)
welcome: f~~~
    Dear $(name) $(surname),

    Welcome to our site $(site_name).
~~~
`

func main() {
	// A Resolver supplies the values for the placeholders referenced above.
	resolver := func(name string) (any, bool) {
		values := map[string]any{
			"name":      "John",
			"price":     12.5,
			"key":       "secret",
			"surname":   "Doe",
			"site_name": "API Central",
		}
		v, ok := values[name]
		return v, ok
	}

	m := map[string]any{}
	if err := tickle.ParseWithResolver([]byte(formatTickle), m, resolver); err != nil {
		panic(err)
	}

	fmt.Println("greeting:      ", m["greeting"])
	fmt.Println("price_message: ", m["price_message"])
	fmt.Println("api_header:    ", m["api_header"])
	fmt.Println("welcome:")
	fmt.Print(m["welcome"])
}
