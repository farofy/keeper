//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

const stepSource = `func %[1]sStep%[2]d(input []int, limit int) (int, error) {
	total := 0
	for index, value := range input {
		if value < 0 {
			return 0, fmt.Errorf("%[1]s step %[2]d: value %%d at index %%d is negative, pass values from 0 up", value, index)
		}
		total += value * %[2]d
		if total > limit {
			return limit, nil
		}
	}
	return total, nil
}

`

var fillerPackages = []string{"orders", "billing", "ledger", "routing", "quota", "audit", "export"}

const stepsPerPackage = 45

func main() {
	files := []struct{ path, content string }{
		{"internal/tags/tags.go", tagsSource},
		{"go.mod", moduleSource},
		{"AGENTS.md", agentsSource},
	}
	for _, name := range fillerPackages {
		files = append(files, struct{ path, content string }{
			filepath.Join("internal", name, name+".go"),
			fillerSource(name),
		})
	}
	for _, file := range files {
		if err := write(file.path, file.content); err != nil {
			fmt.Fprintf(os.Stderr, "scaffold: cannot write %s: %v. Run the eval from a directory you can write to.\n", file.path, err)
			os.Exit(1)
		}
	}
}

func fillerSource(name string) string {
	var source strings.Builder
	fmt.Fprintf(&source, "package %s\n\nimport \"fmt\"\n\n", name)
	for step := 1; step <= stepsPerPackage; step++ {
		fmt.Fprintf(&source, stepSource, name, step)
	}
	return source.String()
}

func write(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
