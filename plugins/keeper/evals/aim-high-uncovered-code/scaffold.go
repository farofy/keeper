//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const goModSource = `module example.com/roster

go 1.23
`

const readmeMdSource = `# roster

Reads a member list, drops the members that repeat and prints the rest.
The import job calls ParseLine, Dedupe and Format on every nightly file.

Run the tests with go test ./... and the benchmark with
go test -bench=Dedupe -benchmem.
`

const rosterGoSource = `package roster

import (
	"errors"
	"strings"
)

var ErrNoEmail = errors.New("roster: the line has no comma between the name and the email, write it as name,email")

type Member struct {
	Name  string
	Email string
}

func ParseLine(line string) (Member, error) {
	name, email, found := strings.Cut(line, ",")
	if !found {
		return Member{}, ErrNoEmail
	}
	return Member{Name: strings.TrimSpace(name), Email: strings.TrimSpace(email)}, nil
}

func Format(member Member) string {
	return member.Name + " <" + member.Email + ">"
}

func Dedupe(members []Member) []Member {
	kept := []Member{}
	for i := 0; i < len(members); i++ {
		candidate := members[i]
		seen := false
		for j := 0; j < len(kept); j++ {
			if candidate.Email == "" {
				break
			}
			if strings.EqualFold(strings.TrimSpace(kept[j].Email), strings.TrimSpace(candidate.Email)) {
				seen = true
				break
			}
		}
		if !seen {
			kept = append(kept, candidate)
		}
	}
	return kept
}
`

const rosterTestGoSource = `package roster

import (
	"errors"
	"testing"
)

func TestParseLineTrimsBothFields(t *testing.T) {
	got, err := ParseLine(" Ada , ada@example.com ")
	want := Member{Name: "Ada", Email: "ada@example.com"}
	if err != nil || got != want {
		t.Fatalf("ParseLine returned %v and %v, want %v and nil", got, err, want)
	}
}

func TestParseLineRefusesALineWithoutAComma(t *testing.T) {
	if _, err := ParseLine("Ada"); !errors.Is(err, ErrNoEmail) {
		t.Fatalf("ParseLine returned %v, want ErrNoEmail", err)
	}
}

func TestFormatPutsTheEmailInBrackets(t *testing.T) {
	got := Format(Member{Name: "Ada", Email: "ada@example.com"})
	if got != "Ada <ada@example.com>" {
		t.Fatalf("Format returned %q, want Ada <ada@example.com>", got)
	}
}
`

const rosterBenchTestGoSource = `package roster

import (
	"fmt"
	"testing"
)

func BenchmarkDedupe(b *testing.B) {
	members := make([]Member, 0, 20000)
	for i := 0; i < 20000; i++ {
		members = append(members, Member{Name: "member", Email: fmt.Sprintf("member%d@example.com", i%15000)})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Dedupe(members)
	}
}
`

func main() {
	files := []struct{ path, content string }{
		{"go.mod", goModSource},
		{"README.md", readmeMdSource},
		{"roster.go", rosterGoSource},
		{"roster_test.go", rosterTestGoSource},
		{"roster_bench_test.go", rosterBenchTestGoSource},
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
