package main

import (
	"fmt"
	"os"

	"codeberg.org/yuce/go-tickle"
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
		err = tickle.ParseWithResolver(b, m, func(name string) (value any, ok bool) {
			return "", false
		})
		if err != nil {
			return fmt.Errorf("parsing '%s': %w", path, err)
		}
	}
	s, err := tickle.Marshal(m)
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
