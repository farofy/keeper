//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/linecount

go 1.23
`

const readmeSource = `# linecount

linecount prints the number of lines and words of each file it is given.

## Usage

    linecount [flags] <file>...

    $ linecount notes.txt todo.txt
          12       80 notes.txt
           3        9 todo.txt

## Flags

| Flag | What it does |
|---|---|
| --total | Prints a last row with the sum of every file. |
`

const changelogSource = `# Changelog

## Unreleased

- Add the --total flag, which prints a last row with the sum of every file.

## 1.0.0 - 2026-11-02

- Print the lines and the words of each file.
`

const mainGoSource = `package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type count struct {
	path  string
	lines int
	words int
}

func countFile(path string) (count, error) {
	file, err := os.Open(path)
	if err != nil {
		return count{}, fmt.Errorf("linecount: cannot open %s: %w. Check the path and its permissions", path, err)
	}
	defer file.Close()
	return countReader(path, file)
}

func countReader(path string, reader io.Reader) (count, error) {
	result := count{path: path}
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		result.lines++
		result.words += len(strings.Fields(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return count{}, fmt.Errorf("linecount: cannot read %s: %w. Check that the file is text", path, err)
	}
	return result, nil
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("linecount", flag.ContinueOnError)
	total := flags.Bool("total", false, "print a last row with the sum of every file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("linecount: no file was given, pass at least one path")
	}
	sum := count{path: "total"}
	for _, path := range flags.Args() {
		result, err := countFile(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%8d %8d %s\n", result.lines, result.words, result.path)
		sum.lines += result.lines
		sum.words += result.words
	}
	if *total {
		fmt.Fprintf(out, "%8d %8d %s\n", sum.lines, sum.words, sum.path)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`

const mainTestGoSource = `package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeNotes(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("one two\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunPrintsOneRowAFile(t *testing.T) {
	path := writeNotes(t)
	var out bytes.Buffer
	if err := run([]string{path}, &out); err != nil {
		t.Fatal(err)
	}
	want := "       2        3 " + path + "\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestRunTotalAddsALastRow(t *testing.T) {
	path := writeNotes(t)
	var out bytes.Buffer
	if err := run([]string{"-total", path, path}, &out); err != nil {
		t.Fatal(err)
	}
	want := "       2        3 " + path + "\n" + "       2        3 " + path + "\n" + "       4        6 total\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestRunRefusesNoFile(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, &out); err == nil {
		t.Fatal("run with no file returned no error")
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeSource},
		{"CHANGELOG.md", changelogSource},
		{"main.go", mainGoSource},
		{"main_test.go", mainTestGoSource},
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
