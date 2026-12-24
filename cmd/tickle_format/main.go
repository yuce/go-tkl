package main

import (
	"fmt"
	"os"

	"github.com/yuce/go-tkl"
)

func printErr(text string) {
	_, _ = fmt.Fprintf(os.Stderr, "ERR: %s\n", text)
	os.Exit(1)
}

func run() error {
	if len(os.Args) < 2 {
		printErr(fmt.Sprintf("usage: tickle_format file1.tkl [file2.tkl ...]"))
	}
	m := map[string]any{}
	for _, path := range os.Args[1:] {
		b, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading: %w", err)
		}
		err = tkl.Parse(b, m, tkl.WithResolver(func(name string) (value any, ok bool) {
			return "", false
		}))
		if err != nil {
			return fmt.Errorf("parsing %q: %w", path, err)
		}
	}
	s, err := tkl.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshalling: %w", err)
	}
	fmt.Println(s)
	return nil
}

func main() {
	if err := run(); err != nil {
		printErr(err.Error())
	}
}
