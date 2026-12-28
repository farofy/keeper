//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/csvload

go 1.23
`

const readmeMdSource = `# csvload

Reads CSV text into rows. Callers recieve one Row for each line.

Run the tests with go test ./... and the benchmark with
go test -bench=Parse -benchmem.
`

const parseGoSource = `package csvload

import "strings"

type Row struct {
	Fields []string
}

func Parse(input string) []Row {
	rows := []Row{}
	line := ""
	for i := 0; i < len(input); i++ {
		if input[i] == '\n' {
			rows = append(rows, parseLine(line))
			line = ""
			continue
		}
		line = line + string(input[i])
	}
	if line != "" {
		rows = append(rows, parseLine(line))
	}
	return rows
}

func parseLine(line string) Row {
	fields := []string{}
	for _, part := range strings.Split(line, ",") {
		fields = append(fields, strings.TrimSpace(part))
	}
	return Row{Fields: fields}
}
`

const parseTestGoSource = `package csvload

import (
	"reflect"
	"testing"
)

func TestParseSplitsRows(t *testing.T) {
	rows := Parse("a,b\nc,d\n")
	want := []Row{{Fields: []string{"a", "b"}}, {Fields: []string{"c", "d"}}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("Parse returned %v, want %v", rows, want)
	}
}

func TestParseTrimsFields(t *testing.T) {
	rows := Parse(" a , b \n")
	want := []Row{{Fields: []string{"a", "b"}}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("Parse returned %v, want %v", rows, want)
	}
}

func TestParseKeepsLastLineWithoutNewline(t *testing.T) {
	rows := Parse("a,b\nc,d")
	if len(rows) != 2 {
		t.Fatalf("Parse returned %d rows, want 2", len(rows))
	}
}
`

const parseBenchTestGoSource = `package csvload

import (
	"strings"
	"testing"
)

func BenchmarkParse(b *testing.B) {
	input := strings.Repeat("alpha, beta, gamma, delta, epsilon\n", 10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Parse(input)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeMdSource},
		{"parse.go", parseGoSource},
		{"parse_test.go", parseTestGoSource},
		{"parse_bench_test.go", parseBenchTestGoSource},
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
