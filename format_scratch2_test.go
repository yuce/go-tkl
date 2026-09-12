package tickle_test

import (
	"testing"

	"codeberg.org/yuce/go-tickle"
)

func TestScratchMin(t *testing.T) {
	inputs := []string{
		`a: f"x $(name)"`,
		"a: f'x $(name)'",
		"a: f| x $(name)",
		"a: f~~~\nx $(name)\n~~~",
	}
	for _, in := range inputs {
		m := map[string]any{}
		err := tickle.ParseWithResolver([]byte(in), m, func(n string) (any, bool) {
			return "N", true
		})
		t.Logf("input=%q err=%v out=%#v", in, err, m)
	}
}
