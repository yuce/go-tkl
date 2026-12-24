package tkl_test

import (
	"testing"

	"github.com/yuce/go-tkl"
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
		err := tkl.Parse([]byte(in), m, tkl.WithResolver(func(n string) (any, bool) {
			return "N", true
		}))
		t.Logf("input=%q err=%v out=%#v", in, err, m)
	}
}
