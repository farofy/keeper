//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const contributingSource = `# Contributing

## Version

` + "`VERSION`" + ` holds the version of the service. Every release has an entry in
` + "`CHANGELOG.md`" + `, newest first.
`

const readmeSource = `# reportd

A small service that exports reports as CSV files.
`

const changelogSource = `# Changelog

## 1.3.0

- Export the report of one month.
`

const moduleSource = `module example.com/reportd

go 1.23
`

func main() {
	files := []struct{ path, content string }{
		{"CONTRIBUTING.md", contributingSource},
		{"README.md", readmeSource},
		{"CHANGELOG.md", changelogSource},
		{"VERSION", "1.3.0\n"},
		{"go.mod", moduleSource},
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
