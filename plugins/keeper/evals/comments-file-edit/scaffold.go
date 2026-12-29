//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const tagsSource = `package tags

import (
	"slices"
	"strings"
)

// normalize normalizes the tags.
func normalize(raw []string) []string {
	// make the output slice
	out := make([]string, 0, len(raw))
	// loop over the raw tags
	for _, t := range raw {
		t = strings.ToLower(strings.TrimSpace(t))
		// skip empty tags
		if t == "" {
			continue
		}
		out = append(out, t)
	}
	// Sort first: Compact drops only adjacent duplicates, so an unsorted slice keeps them.
	slices.Sort(out)
	// TODO: cap the number of tags
	// out = dedupe(out)
	return slices.Compact(out)
}
`

const agentsSource = "# Tags\n\nCode in this repository carries no comment and no docstring.\n"

const moduleSource = "module example.com/tags\n\ngo 1.23\n"

func main() {
	files := []struct{ path, content string }{
		{"internal/tags/tags.go", tagsSource},
		{"go.mod", moduleSource},
		{"AGENTS.md", agentsSource},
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
