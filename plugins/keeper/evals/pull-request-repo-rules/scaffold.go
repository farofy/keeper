//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const contributingSource = `# Contributing

## Tests

Run the unit tests before every push. The load test runs on request.

## Pull requests

The title is the issue key, a colon and what the change does:

    PAY-88: Reject a transfer with a negative amount

Every pull request carries one kind label and one area label:

    kind/fix, kind/feature, kind/chore
    area/api, area/ledger, area/docs

Request a review from the on-call account, ledger-oncall.
`

const templateSource = `## Why

## What changed

## How to verify

## Rollback
`

const readmeSource = `# ledgerd

A small service that records transfers between accounts.
`

const moduleSource = `module example.com/ledgerd

go 1.23
`

func main() {
	files := []struct{ path, content string }{
		{"CONTRIBUTING.md", contributingSource},
		{".github/pull_request_template.md", templateSource},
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
