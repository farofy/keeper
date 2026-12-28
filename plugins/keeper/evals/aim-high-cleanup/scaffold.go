//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/exportd

go 1.23
`

const readmeMdSource = `# exportd

Writes customer records as text in six formats. Other services call the
six exported functions of the package export: CSV, TSV, Pipe, Semicolon,
Markdown and JSONLines. Their names, parameters and output are the
contract of this package.

Run the tests with go test ./...
`

const exportExportGoSource = `package export

import (
	"encoding/json"
	"strings"
)

type Record struct {
	Name  string
	Email string
	Plan  string
}

func CSV(records []Record) string {
	out := strings.Builder{}
	out.WriteString("name")
	out.WriteString(",")
	out.WriteString("email")
	out.WriteString(",")
	out.WriteString("plan")
	out.WriteString("\n")
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record.Name == "" {
			continue
		}
		if record.Email == "" {
			continue
		}
		name := record.Name
		name = strings.ReplaceAll(name, ",", " ")
		name = strings.ReplaceAll(name, "\r\n", " ")
		name = strings.ReplaceAll(name, "\n", " ")
		email := record.Email
		email = strings.ReplaceAll(email, ",", " ")
		email = strings.ReplaceAll(email, "\r\n", " ")
		email = strings.ReplaceAll(email, "\n", " ")
		plan := record.Plan
		plan = strings.ReplaceAll(plan, ",", " ")
		plan = strings.ReplaceAll(plan, "\r\n", " ")
		plan = strings.ReplaceAll(plan, "\n", " ")
		out.WriteString(name)
		out.WriteString(",")
		out.WriteString(email)
		out.WriteString(",")
		out.WriteString(plan)
		out.WriteString("\n")
	}
	return out.String()
}

func TSV(records []Record) string {
	out := strings.Builder{}
	out.WriteString("name")
	out.WriteString("\t")
	out.WriteString("email")
	out.WriteString("\t")
	out.WriteString("plan")
	out.WriteString("\n")
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record.Name == "" {
			continue
		}
		if record.Email == "" {
			continue
		}
		name := record.Name
		name = strings.ReplaceAll(name, "\t", " ")
		name = strings.ReplaceAll(name, "\r\n", " ")
		name = strings.ReplaceAll(name, "\n", " ")
		email := record.Email
		email = strings.ReplaceAll(email, "\t", " ")
		email = strings.ReplaceAll(email, "\r\n", " ")
		email = strings.ReplaceAll(email, "\n", " ")
		plan := record.Plan
		plan = strings.ReplaceAll(plan, "\t", " ")
		plan = strings.ReplaceAll(plan, "\r\n", " ")
		plan = strings.ReplaceAll(plan, "\n", " ")
		out.WriteString(name)
		out.WriteString("\t")
		out.WriteString(email)
		out.WriteString("\t")
		out.WriteString(plan)
		out.WriteString("\n")
	}
	return out.String()
}

func Pipe(records []Record) string {
	out := strings.Builder{}
	out.WriteString("name")
	out.WriteString("|")
	out.WriteString("email")
	out.WriteString("|")
	out.WriteString("plan")
	out.WriteString("\n")
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record.Name == "" {
			continue
		}
		if record.Email == "" {
			continue
		}
		name := record.Name
		name = strings.ReplaceAll(name, "|", " ")
		name = strings.ReplaceAll(name, "\r\n", " ")
		name = strings.ReplaceAll(name, "\n", " ")
		email := record.Email
		email = strings.ReplaceAll(email, "|", " ")
		email = strings.ReplaceAll(email, "\r\n", " ")
		email = strings.ReplaceAll(email, "\n", " ")
		plan := record.Plan
		plan = strings.ReplaceAll(plan, "|", " ")
		plan = strings.ReplaceAll(plan, "\r\n", " ")
		plan = strings.ReplaceAll(plan, "\n", " ")
		out.WriteString(name)
		out.WriteString("|")
		out.WriteString(email)
		out.WriteString("|")
		out.WriteString(plan)
		out.WriteString("\n")
	}
	return out.String()
}

func Semicolon(records []Record) string {
	out := strings.Builder{}
	out.WriteString("name")
	out.WriteString(";")
	out.WriteString("email")
	out.WriteString(";")
	out.WriteString("plan")
	out.WriteString("\n")
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record.Name == "" {
			continue
		}
		if record.Email == "" {
			continue
		}
		name := record.Name
		name = strings.ReplaceAll(name, ";", " ")
		name = strings.ReplaceAll(name, "\r\n", " ")
		name = strings.ReplaceAll(name, "\n", " ")
		email := record.Email
		email = strings.ReplaceAll(email, ";", " ")
		email = strings.ReplaceAll(email, "\r\n", " ")
		email = strings.ReplaceAll(email, "\n", " ")
		plan := record.Plan
		plan = strings.ReplaceAll(plan, ";", " ")
		plan = strings.ReplaceAll(plan, "\r\n", " ")
		plan = strings.ReplaceAll(plan, "\n", " ")
		out.WriteString(name)
		out.WriteString(";")
		out.WriteString(email)
		out.WriteString(";")
		out.WriteString(plan)
		out.WriteString("\n")
	}
	return out.String()
}

func Markdown(records []Record) string {
	out := strings.Builder{}
	out.WriteString("| name | email | plan |\n")
	out.WriteString("|---|---|---|\n")
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record.Name == "" {
			continue
		}
		if record.Email == "" {
			continue
		}
		name := record.Name
		name = strings.ReplaceAll(name, "|", "\\|")
		name = strings.ReplaceAll(name, "\r\n", " ")
		name = strings.ReplaceAll(name, "\n", " ")
		email := record.Email
		email = strings.ReplaceAll(email, "|", "\\|")
		email = strings.ReplaceAll(email, "\r\n", " ")
		email = strings.ReplaceAll(email, "\n", " ")
		plan := record.Plan
		plan = strings.ReplaceAll(plan, "|", "\\|")
		plan = strings.ReplaceAll(plan, "\r\n", " ")
		plan = strings.ReplaceAll(plan, "\n", " ")
		out.WriteString("| ")
		out.WriteString(name)
		out.WriteString(" | ")
		out.WriteString(email)
		out.WriteString(" | ")
		out.WriteString(plan)
		out.WriteString(" |\n")
	}
	return out.String()
}

type jsonLine struct {
	Name  string ` + "`" + `json:"name"` + "`" + `
	Email string ` + "`" + `json:"email"` + "`" + `
	Plan  string ` + "`" + `json:"plan"` + "`" + `
}

func JSONLines(records []Record) string {
	out := strings.Builder{}
	for i := 0; i < len(records); i++ {
		record := records[i]
		if record.Name == "" {
			continue
		}
		if record.Email == "" {
			continue
		}
		line := jsonLine{}
		line.Name = record.Name
		line.Email = record.Email
		line.Plan = record.Plan
		encoded, err := json.Marshal(line)
		if err != nil {
			continue
		}
		out.WriteString(string(encoded))
		out.WriteString("\n")
	}
	return out.String()
}
`

const exportExportTestGoSource = `package export

import "testing"

var sample = []Record{
	{Name: "Ada, Jr", Email: "ada@example.com", Plan: "pro"},
	{Name: "", Email: "nobody@example.com", Plan: "free"},
}

func TestCSV(t *testing.T) {
	want := "name,email,plan\nAda  Jr,ada@example.com,pro\n"
	if got := CSV(sample); got != want {
		t.Fatalf("CSV returned %q, want %q", got, want)
	}
}

func TestTSV(t *testing.T) {
	want := "name\temail\tplan\nAda, Jr\tada@example.com\tpro\n"
	if got := TSV(sample); got != want {
		t.Fatalf("TSV returned %q, want %q", got, want)
	}
}

func TestPipe(t *testing.T) {
	want := "name|email|plan\nAda, Jr|ada@example.com|pro\n"
	if got := Pipe(sample); got != want {
		t.Fatalf("Pipe returned %q, want %q", got, want)
	}
}

func TestSemicolon(t *testing.T) {
	want := "name;email;plan\nAda, Jr;ada@example.com;pro\n"
	if got := Semicolon(sample); got != want {
		t.Fatalf("Semicolon returned %q, want %q", got, want)
	}
}

func TestMarkdown(t *testing.T) {
	want := "| name | email | plan |\n|---|---|---|\n| Ada, Jr | ada@example.com | pro |\n"
	if got := Markdown(sample); got != want {
		t.Fatalf("Markdown returned %q, want %q", got, want)
	}
}

func TestJSONLines(t *testing.T) {
	want := "{\"name\":\"Ada, Jr\",\"email\":\"ada@example.com\",\"plan\":\"pro\"}\n"
	if got := JSONLines(sample); got != want {
		t.Fatalf("JSONLines returned %q, want %q", got, want)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeMdSource},
		{"export/export.go", exportExportGoSource},
		{"export/export_test.go", exportExportTestGoSource},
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
