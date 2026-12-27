//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const contributingSource = `# Contributing

## Branches

` + "`main`" + ` is production. QA tests on ` + "`uat`" + `, and ` + "`develop`" + ` is the shared Dev environment.

## Pull requests

The title names the target, the issue key and what the change does:

    [ACME] [<TARGET>] <issue key> <short description>

` + "`<TARGET>`" + ` is ` + "`DEV`" + ` for ` + "`develop`" + `, ` + "`UAT`" + ` for ` + "`uat`" + ` and ` + "`MAIN`" + ` for ` + "`main`" + `.
`

const readmeSource = `# fundd

A small service that manages recurring investments in funds.
`

const moduleSource = `module example.com/fundd

go 1.23
`

func main() {
	files := []struct{ path, content string }{
		{"CONTRIBUTING.md", contributingSource},
		{"README.md", readmeSource},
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
