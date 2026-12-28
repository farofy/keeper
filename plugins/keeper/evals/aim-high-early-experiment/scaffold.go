//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/catalogd

go 1.23
`

const readmeMdSource = `# catalogd

Looks up catalog items by id. Each lookup calls a slow upstream.
`

const lookupGoSource = `package catalog

import "time"

type Item struct {
	ID   string
	Name string
}

func Lookup(id string) (Item, error) {
	time.Sleep(40 * time.Millisecond)
	return Item{ID: id, Name: "item " + id}, nil
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeMdSource},
		{"lookup.go", lookupGoSource},
	}
	for _, file := range files {
		if err := write(file.path, file.content); err != nil {
			fmt.Fprintf(os.Stderr, "scaffold: cannot write %s: %v. Run the eval from a directory you can write to.\n", file.path, err)
			os.Exit(1)
		}
	}
}

func write(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
