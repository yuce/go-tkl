package tkl_test

import (
	"reflect"
	"testing"

	"github.com/yuce/go-tkl"
)

func TestParseBlockFormatEscapedDollar(t *testing.T) {
	text := `# foo
dist_dir = | dist

DIST_PATH: f~~~
  $(dist_dir)/oda_cli-\$(BIN_SUFFIX).tar.gz
~~~
`
	m := map[string]any{}
	if err := tkl.Parse([]byte(text), m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[string]any{
		"DIST_PATH": "dist/oda_cli-$(BIN_SUFFIX).tar.gz\n",
	}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("got %#v, want %#v", m, want)
	}
}
