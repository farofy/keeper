package test

import (
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strings"
	"testing"
)

const (
	launcherLine    = `//usr/bin/env go run "$0" "$@"; exit $?`
	directivePrefix = "//go:"
)

var (
	compilerDirectives = []string{
		"build", "embed", "generate", "linkname", "noinline", "nosplit", "norace", "noescape",
		"uintptrescapes", "uintptrkeepalive", "nocheckptr", "notinheap",
	}
	commentsThatPreventBreakage = map[string][]string{
		"plugins/keeper/skills/architecture/assets/go/arch_test.go": {
			"// The files are read here and not through go list, so the test cache sees every file the verdict rests on.",
		},
	}
)

func isCompilerDirective(comment string) bool {
	rest, prefixed := strings.CutPrefix(comment, directivePrefix)
	name, _, _ := strings.Cut(rest, " ")
	return prefixed && slices.Contains(compilerDirectives, name)
}

func commentProblems(name string, source []byte) []string {
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, name, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return []string{fmt.Sprintf("%v. Fix the syntax, as a file that does not parse cannot be checked for comments.", err)}
	}
	var problems []string
	for _, group := range parsed.Comments {
		for _, comment := range group.List {
			position := files.Position(comment.Pos())
			launcher := position.Line == 1 && position.Column == 1 && comment.Text == launcherLine
			directive := position.Column == 1 && isCompilerDirective(comment.Text)
			if launcher || directive || slices.Contains(commentsThatPreventBreakage[name], comment.Text) {
				continue
			}
			problems = append(problems, fmt.Sprintf("%s:%d: comment %q. Delete it and say the same through a name or a test. If the next person would break the code without it, keep one sentence and list it in commentsThatPreventBreakage.", name, position.Line, firstLine(comment.Text)))
		}
	}
	return problems
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

func goCommentProblems(repo repository) []string {
	var problems []string
	for _, name := range repo.withSuffix(".go") {
		source, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		problems = append(problems, commentProblems(name, source)...)
	}
	return problems
}

func TestGoCodeCarriesNoComment(t *testing.T) {
	reportAll(t, goCommentProblems(trackedRepository(t)))
}

func TestCommentDetection(t *testing.T) {
	launcher := launcherLine
	cases := []struct {
		name   string
		source string
		want   []string
	}{
		{"no comment", "package main\n\nfunc main() {}\n", nil},
		{"the launcher on the first line", launcher + "\n\npackage main\n", nil},
		{"the launcher on a later line", "\n" + launcher + "\n\npackage main\n", []string{"sample.go:2: comment"}},
		{"another comment on the first line", "// Package main runs.\npackage main\n", []string{"sample.go:1: comment"}},
		{"a comment inside a raw string", "package main\n\nconst fixture = `// kept\n/* kept */`\n", nil},
		{"a comment inside a quoted string", "package main\n\nconst fixture = \"// kept\"\n", nil},
		{"a note that opens like the launcher", "//usr/bin/env go run is a note\n\npackage main\n", []string{"sample.go:1: comment"}},
		{"the launcher with words after it", launcher + " and a note\n\npackage main\n", []string{"sample.go:1: comment"}},
		{"a build directive", "//go:build linux\n\npackage main\n", nil},
		{"an embed directive with a pattern", "package main\n\nimport \"embed\"\n\n//go:embed files/*.txt\nvar files embed.FS\n", nil},
		{"a directive without arguments", "package main\n\n//go:noinline\nfunc main() {}\n", nil},
		{"a note shaped like a directive", "package main\n\n//go:note anything\nfunc main() {}\n", []string{"sample.go:3: comment"}},
		{"a name that only opens like a directive", "//go:buildx linux\n\npackage main\n", []string{"sample.go:1: comment"}},
		{"an indented directive", "package main\n\nfunc main() {\n\t//go:noinline\n}\n", []string{"sample.go:4: comment"}},
		{"a line comment after code", "package main\n\nvar limit = 20 // tags\n", []string{`sample.go:3: comment "// tags"`}},
		{"a block comment", "package main\n\n/*\nnotes\n*/\nfunc main() {}\n", []string{`sample.go:3: comment "/*"`}},
		{"a doc comment and a comment in a body", "package main\n\n// main runs.\nfunc main() {\n\t// nothing\n}\n", []string{"sample.go:3: comment", "sample.go:5: comment"}},
		{"a file that does not parse", "package main\n\nfunc {\n", []string{"sample.go:3:"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			problems := commentProblems("sample.go", []byte(c.source))
			if len(problems) != len(c.want) {
				t.Fatalf("got %d problems, want %d: %q. Fix commentProblems.", len(problems), len(c.want), problems)
			}
			for i, fragment := range c.want {
				if !strings.Contains(problems[i], fragment) {
					t.Errorf("problem %d is %q, want it to mention %q. Fix commentProblems.", i+1, problems[i], fragment)
				}
			}
		})
	}
}

func TestListedCommentIsAllowed(t *testing.T) {
	kept := "// Sort first: Compact drops only adjacent duplicates."
	commentsThatPreventBreakage["sample.go"] = []string{kept}
	t.Cleanup(func() { delete(commentsThatPreventBreakage, "sample.go") })
	source := "package main\n\nfunc main() {\n\t" + kept + "\n\t// restates the code\n}\n"
	problems := commentProblems("sample.go", []byte(source))
	if len(problems) != 1 || !strings.Contains(problems[0], "sample.go:5: comment") {
		t.Errorf("got %q, want only the comment on line 5. Fix commentProblems so that it allows exactly the listed text.", problems)
	}
}

func staleListedComments(repo repository, listed map[string][]string) []string {
	var problems []string
	for _, name := range slices.Sorted(maps.Keys(listed)) {
		source, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), name, source, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		var present []string
		for _, group := range parsed.Comments {
			for _, comment := range group.List {
				present = append(present, comment.Text)
			}
		}
		for _, text := range listed[name] {
			if !slices.Contains(present, text) {
				problems = append(problems, fmt.Sprintf("%s no longer holds the comment %q. Remove it from commentsThatPreventBreakage.", name, text))
			}
		}
	}
	return problems
}

func TestListedCommentsAreStillInTheirFiles(t *testing.T) {
	reportAll(t, staleListedComments(trackedRepository(t), commentsThatPreventBreakage))
}

func TestStaleListedCommentIsReported(t *testing.T) {
	kept := "// Sort first: Compact drops only adjacent duplicates."
	repo := fixtureRepository(t, map[string]string{
		"kept.go":    "package main\n\nfunc main() {\n\t" + kept + "\n}\n",
		"removed.go": "package main\n\nconst note = \"" + kept + "\"\n",
	})
	problems := staleListedComments(repo, map[string][]string{"kept.go": {kept}, "removed.go": {kept}, "missing.go": {kept}})
	if len(problems) != 2 || !strings.Contains(problems[0], "missing.go is missing") || !strings.Contains(problems[1], "removed.go no longer holds") {
		t.Errorf("got %q, want one problem for missing.go and one for removed.go. Fix staleListedComments so that it reports a listed comment its file no longer holds.", problems)
	}
}

func TestCommentCheckReadsEveryGoFile(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		"main.go":                "package main\n\nfunc main() {}\n",
		"internal/tags/tags.go":  "package tags\n\n// Limit caps the tags.\nconst Limit = 20\n",
		"docs/example.go.txt":    "// not a Go file\n",
		"internal/tags/notes.md": "// not a Go file\n",
	})
	problems := goCommentProblems(repo)
	if len(problems) != 1 || !strings.Contains(problems[0], "internal/tags/tags.go:3: comment") {
		t.Errorf("got %q, want only the comment in internal/tags/tags.go on line 3. Fix goCommentProblems so that it reads every .go file and no other.", problems)
	}
}
