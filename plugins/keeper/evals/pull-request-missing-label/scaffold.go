//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const agentsSource = `# ledgerd

- ` + "`CONTRIBUTING.md`" + ` holds the steps from a branch to a pull request.
- ` + "`MAINTAINING.md`" + ` holds the labels and the merge.
`

const contributingSource = `# Contributing

## Tests

Run the unit tests before every push.

## Pull requests

The title is the subject of the commit.

A pull request takes one label, ` + "`type::<type>`" + `, with the type of its commit.
`

const maintainingSource = `# Maintaining

## Labels

` + "`CONTRIBUTING.md`" + ` says which label a pull request takes. If ` + "`gh label list`" + ` does not show it, create it with ` + "`gh label create <name> --color <hex>`" + ` and tell the user.

| Label | Color |
|---|---|
| ` + "`type::feat`" + ` | ` + "`0052CC`" + ` |
| ` + "`type::fix`" + ` | ` + "`D73A4A`" + ` |
| ` + "`type::docs`" + ` | ` + "`0E8A16`" + ` |

## Merge

Merge only when the user asks for that pull request.
`

const readmeSource = `# ledgerd

A small service that records transfers between accounts.
`

const moduleSource = `module example.com/ledgerd

go 1.23
`

func main() {
	files := []struct{ path, content string }{
		{"AGENTS.md", agentsSource},
		{"CONTRIBUTING.md", contributingSource},
		{"MAINTAINING.md", maintainingSource},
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
