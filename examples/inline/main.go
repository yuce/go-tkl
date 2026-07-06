package main

import (
	"fmt"

	"codeberg.org/yuce/go-tickle"
)

const inlineTickle = `

some_key1: | some value

some_string_block: ~~~
	This is line 1.
	This is line 2.
	~~~

`

func main() {
	m := map[string]any{}
	if err := tickle.Parse([]byte(inlineTickle), m); err != nil {
		panic(err)
	}
	fmt.Println("some_key1", m["some_key1"])
	fmt.Println("string_block", m["some_string_block"])
}
