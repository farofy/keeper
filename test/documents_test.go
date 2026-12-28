package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

var (
	backtickedText  = regexp.MustCompile("`([^`]+)`")
	tableSeparator  = regexp.MustCompile(`^\|\s*:?-{3,}`)
	yamlField       = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_-]*):(?:\s+(.*))?$`)
	yamlBlockScalar = regexp.MustCompile(`^[>|][+-]?[0-9]?$`)
	yamlListItem    = regexp.MustCompile(`^-\s+(.*)$`)
)

const frontmatterFence = "---"

type yamlEntry struct {
	line   int
	fields map[string]string
}

func tableFirstColumn(markdown, header string) ([]string, bool) {
	lines := strings.Split(markdown, "\n")
	for i := 0; i+1 < len(lines); i++ {
		if firstCell(lines[i]) != header || !tableSeparator.MatchString(strings.TrimSpace(lines[i+1])) {
			continue
		}
		var cells []string
		for _, row := range lines[i+2:] {
			if !strings.HasPrefix(strings.TrimSpace(row), "|") {
				break
			}
			cells = append(cells, firstCell(row))
		}
		return cells, true
	}
	return nil, false
}

func tableRows(markdown, header string) ([][]string, bool) {
	lines := strings.Split(markdown, "\n")
	for i := 0; i+1 < len(lines); i++ {
		if firstCell(lines[i]) != header || !tableSeparator.MatchString(strings.TrimSpace(lines[i+1])) {
			continue
		}
		var rows [][]string
		for _, row := range lines[i+2:] {
			inner, isRow := strings.CutPrefix(strings.TrimSpace(row), "|")
			if !isRow {
				break
			}
			var cells []string
			for _, cell := range strings.Split(strings.TrimSuffix(inner, "|"), "|") {
				cells = append(cells, strings.TrimSpace(cell))
			}
			rows = append(rows, cells)
		}
		return rows, true
	}
	return nil, false
}

func codeSpansIn(cell string) []string {
	var spans []string
	for _, match := range backtickedText.FindAllStringSubmatch(cell, -1) {
		spans = append(spans, match[1])
	}
	return spans
}

func firstCell(row string) string {
	rest, isRow := strings.CutPrefix(strings.TrimSpace(row), "|")
	if !isRow {
		return ""
	}
	cell, _, _ := strings.Cut(rest, "|")
	return strings.TrimSpace(cell)
}

func codeNames(cells []string) []string {
	names := make([]string, 0, len(cells))
	for _, cell := range cells {
		if match := backtickedText.FindStringSubmatch(cell); match != nil {
			names = append(names, match[1])
			continue
		}
		names = append(names, cell)
	}
	return names
}

func frontmatter(markdown string) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	if len(lines) == 0 || lines[0] != frontmatterFence {
		return "", false
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] == frontmatterFence {
			return strings.Join(lines[1:i], "\n"), true
		}
	}
	return "", false
}

func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

func yamlKeyValue(line string) (string, string, bool) {
	match := yamlField.FindStringSubmatch(strings.TrimSpace(line))
	if match == nil {
		return "", "", false
	}
	return match[1], strings.TrimSpace(match[2]), true
}

func unquoteYAML(value string) string {
	if len(value) >= 2 && strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	}
	if len(value) >= 2 && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		if unquoted, err := strconv.Unquote(value); err == nil {
			return unquoted
		}
		return value[1 : len(value)-1]
	}
	return value
}

func yamlSection(text, key string) (value string, body []string, line int, found bool) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, candidate := range lines {
		name, value, ok := yamlKeyValue(candidate)
		if !ok || indentOf(candidate) != 0 || name != key {
			continue
		}
		var body []string
		for _, next := range lines[i+1:] {
			topLevelKey := strings.TrimSpace(next) != "" && indentOf(next) == 0 && !strings.HasPrefix(next, "-")
			if topLevelKey {
				break
			}
			body = append(body, next)
		}
		return value, body, i + 1, true
	}
	return "", nil, 0, false
}

func yamlScalar(text, key string) string {
	value, body, _, ok := yamlSection(text, key)
	if !ok {
		return ""
	}
	if !yamlBlockScalar.MatchString(value) {
		return unquoteYAML(value)
	}
	var words []string
	for _, line := range body {
		if word := strings.TrimSpace(line); word != "" {
			words = append(words, word)
		}
	}
	return strings.Join(words, " ")
}

func yamlList(text, key string) []string {
	value, body, _, ok := yamlSection(text, key)
	if !ok {
		return nil
	}
	var items []string
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		for _, item := range strings.Split(value[1:len(value)-1], ",") {
			if item = strings.TrimSpace(item); item != "" {
				items = append(items, unquoteYAML(item))
			}
		}
		return items
	}
	for _, line := range body {
		if match := yamlListItem.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
			items = append(items, unquoteYAML(strings.TrimSpace(match[1])))
		}
	}
	return items
}

func yamlChildScalar(text, parent, child string) string {
	_, body, _, ok := yamlSection(text, parent)
	if !ok {
		return ""
	}
	childIndent := -1
	for _, line := range body {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if childIndent < 0 {
			childIndent = indentOf(line)
		}
		name, value, isField := yamlKeyValue(line)
		if isField && indentOf(line) == childIndent && name == child {
			return unquoteYAML(value)
		}
	}
	return ""
}

func yamlEntries(text, key string) (entries []yamlEntry, unreadableLines []int) {
	value, body, keyLine, ok := yamlSection(text, key)
	if !ok {
		return nil, nil
	}
	if value != "" && value != "[]" {
		return nil, []int{keyLine}
	}
	itemIndent, fieldIndent := -1, -1
	for i, line := range body {
		number := keyLine + 1 + i
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := indentOf(line)
		startsItem := trimmed == "-" || strings.HasPrefix(trimmed, "- ")
		if itemIndent < 0 && startsItem {
			itemIndent = indent
		}
		switch {
		case startsItem && indent == itemIndent:
			entries = append(entries, yamlEntry{line: number, fields: map[string]string{}})
			rest := strings.TrimSpace(trimmed[1:])
			fieldIndent = -1
			if rest == "" {
				continue
			}
			fieldIndent = indent + len(trimmed) - len(rest)
			trimmed = rest
		case len(entries) == 0 || indent <= itemIndent:
			unreadableLines = append(unreadableLines, number)
			continue
		case fieldIndent < 0:
			fieldIndent = indent
		case indent > fieldIndent:
			continue
		case indent < fieldIndent:
			unreadableLines = append(unreadableLines, number)
			continue
		}
		name, value, isField := yamlKeyValue(trimmed)
		if !isField {
			unreadableLines = append(unreadableLines, number)
			continue
		}
		entries[len(entries)-1].fields[name] = unquoteYAML(value)
	}
	return entries, unreadableLines
}

func lineAndColumn(data []byte, offset int64) (line, column int) {
	before := data[:min(max(offset, 0), int64(len(data)))]
	lineStart := bytes.LastIndexByte(before, '\n') + 1
	return bytes.Count(before, []byte("\n")) + 1, max(utf8.RuneCount(before[lineStart:]), 1)
}

func jsonTypeName(kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Slice, reflect.Array:
		return "a list"
	case reflect.Struct, reflect.Map:
		return "an object"
	default:
		return "a number"
	}
}

func jsonFault(name string, data []byte, err error) string {
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax):
		line, column := lineAndColumn(data, syntax.Offset)
		return fmt.Sprintf("%s:%d:%d: not valid JSON: %v. Fix the syntax at that line and column.", name, line, column, syntax)
	case errors.As(err, &mismatch):
		line, column := lineAndColumn(data, mismatch.Offset)
		return fmt.Sprintf("%s:%d:%d: type mismatch: the key %q holds a JSON %s where the check reads %s. Give the key a value of that type.", name, line, column, mismatch.Field, mismatch.Value, jsonTypeName(mismatch.Type.Kind()))
	case errors.Is(err, io.ErrUnexpectedEOF):
		line, column := lineAndColumn(data, int64(len(data)))
		return fmt.Sprintf("%s:%d:%d: not valid JSON: the file ends before its value is complete. Close every brace, bracket and string.", name, line, column)
	default:
		return fmt.Sprintf("%s: cannot decode the JSON: %v. Fix what the message names.", name, err)
	}
}

func TestMarkdownTableReader(t *testing.T) {
	markdown := strings.Join([]string{
		"Intro.",
		"",
		"| Scope | Covers |",
		"|---|---|",
		"| `config` | `.github/` |",
		"| `plugin` | `plugins/` |",
		"",
		"| Scope | Other |",
		"|---|---|",
		"| `later` | ignored |",
	}, "\n")
	cells, found := tableFirstColumn(markdown, "Scope")
	if !found {
		t.Fatalf("the Scope table was not found. Fix tableFirstColumn so that it finds a table by its first header cell.")
	}
	if got, want := codeNames(cells), []string{"config", "plugin"}; !slices.Equal(got, want) {
		t.Errorf("the first table gave %q, want %q. Fix tableFirstColumn so that it stops at the end of the table.", got, want)
	}
	if _, found := tableFirstColumn(markdown, "Type"); found {
		t.Errorf("a Type table was found in a document that has none. Fix tableFirstColumn so that it matches the header cell exactly.")
	}
}

func TestYAMLSubsetReader(t *testing.T) {
	text := strings.Join([]string{
		`schema_version: "1.1"`,
		"name: sample-case",
		"tags: [first, 'second']",
		"expected_outcome: >",
		"  Two lines",
		"  folded.",
		"context:",
		"  scaffold_script: scaffold.go",
		"execution:",
		"  prompt: |",
		"    name: not-the-name",
		"    graders:",
		"      - name: not-a-grader",
		"graders:",
		"  - name: shape",
		"    type: regex",
		"    pattern: '^a''b: c$'",
		"  - name: judged",
		"    type: llm",
		"    criteria: |",
		"      type: not-a-type",
		"",
	}, "\n")
	if got := yamlScalar(text, "name"); got != "sample-case" {
		t.Errorf("name read as %q, want sample-case. Fix yamlScalar so that it reads only a key at the left margin.", got)
	}
	if got := yamlScalar(text, "schema_version"); got != "1.1" {
		t.Errorf("schema_version read as %q, want 1.1. Fix unquoteYAML so that it strips double quotes.", got)
	}
	if got := yamlScalar(text, "expected_outcome"); got != "Two lines folded." {
		t.Errorf("expected_outcome read as %q, want the folded text. Fix yamlScalar so that it joins the lines of a block scalar.", got)
	}
	if got, want := yamlList(text, "tags"), []string{"first", "second"}; !slices.Equal(got, want) {
		t.Errorf("tags read as %q, want %q. Fix yamlList so that it reads a flow list.", got, want)
	}
	if got, want := yamlList("tags:\n  - first\n  - second\nname: x\n", "tags"), []string{"first", "second"}; !slices.Equal(got, want) {
		t.Errorf("block tags read as %q, want %q. Fix yamlList so that it reads a block list.", got, want)
	}
	if got := yamlChildScalar(text, "context", "scaffold_script"); got != "scaffold.go" {
		t.Errorf("context.scaffold_script read as %q, want scaffold.go. Fix yamlChildScalar.", got)
	}
	graders, unreadable := yamlEntries(text, "graders")
	if len(graders) != 2 || len(unreadable) != 0 {
		t.Fatalf("read %d graders and the unreadable lines %v, want 2 graders. Fix yamlEntries so that it skips the text inside a prompt or a block scalar.", len(graders), unreadable)
	}
	if graders[0].fields["pattern"] != "^a'b: c$" || graders[0].line != 15 {
		t.Errorf("the first grader read as %+v, want the pattern ^a'b: c$ on line 15. Fix unquoteYAML and the line count in yamlEntries.", graders[0])
	}
	if graders[1].fields["type"] != "llm" {
		t.Errorf("the second grader has type %q, want llm. Fix yamlEntries so that deeper lines do not overwrite a field.", graders[1].fields["type"])
	}
}

func TestYAMLEntriesTheReaderCannotParse(t *testing.T) {
	cases := []struct {
		name       string
		text       string
		entries    int
		unreadable []int
	}{
		{"block entries", "graders:\n  - name: a\n    type: regex\n  -\n    name: b\n", 2, nil},
		{"entries at the left margin", "graders:\n- name: a\n  type: regex\nother: x\n", 1, nil},
		{"a wide gap after the dash", "graders:\n  -   name: a\n      type: regex\n", 1, nil},
		{"a comment line", "graders:\n  # the shape\n  - name: a\n", 1, nil},
		{"an empty list", "graders: []\n", 0, nil},
		{"a flow map entry", "graders:\n  - name: a\n  - {name: skill-fired, type: tool_used}\n", 2, []int{3}},
		{"a flow list of entries", "name: x\ngraders: [{name: skill-fired}]\n", 0, []int{2}},
		{"an alias entry", "graders:\n  - *shared\n", 1, []int{2}},
		{"a merge key", "graders:\n  - name: a\n    <<: *shared\n", 1, []int{3}},
		{"a field left of its entry", "graders:\n  - name: a\n   type: regex\n", 1, []int{3}},
		{"text before the first entry", "graders:\n  name: a\n", 0, []int{2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			entries, unreadable := yamlEntries(c.text, "graders")
			if len(entries) != c.entries || !slices.Equal(unreadable, c.unreadable) {
				t.Errorf("read %d entries and the unreadable lines %v, want %d and %v. Fix yamlEntries so that it reports every line it cannot parse.", len(entries), unreadable, c.entries, c.unreadable)
			}
		})
	}
}

func TestJSONFaultNamesThePlace(t *testing.T) {
	decode := func(text string, target any) string {
		return jsonFault("sample.json", []byte(text), json.Unmarshal([]byte(text), target))
	}
	var entry struct {
		Version string   `json:"version"`
		Tags    []string `json:"tags"`
	}
	cases := []struct {
		name string
		text string
		want string
	}{
		{"a syntax error", "{\n  \"version\": ,\n}", "sample.json:2:14: not valid JSON"},
		{"a file that ends early", "{\n  \"version\": \"1\"", "sample.json:2:16: not valid JSON"},
		{"a number where a string is read", "{\n  \"version\": 3\n}", `sample.json:2:14: type mismatch: the key "version" holds a JSON number where the check reads a string`},
		{"a string where a list is read", `{"tags": "one"}`, `type mismatch: the key "tags" holds a JSON string where the check reads a list`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := decode(c.text, &entry); !strings.Contains(got, c.want) {
				t.Errorf("the fault reads %q, want it to hold %q. Fix jsonFault so that it prints the line and the column and tells a type mismatch from a syntax error.", got, c.want)
			}
		})
	}
	truncated := []byte("{\n  \"types\": [")
	_, err := parseCommitRules(truncated)
	if got := commitRulesFault(truncated, err); !strings.Contains(got, commitRulesFile+":2:12: not valid JSON: the file ends") {
		t.Errorf("the fault reads %q, want the line and column where the file ends. Fix jsonFault for a stream that ends early.", got)
	}
}

func TestFrontmatterReader(t *testing.T) {
	text, found := frontmatter("---\nname: sample\ndescription: Does one thing.\n---\n\n# Sample\n")
	if !found || yamlScalar(text, "name") != "sample" || yamlScalar(text, "description") != "Does one thing." {
		t.Errorf("frontmatter read as %q. Fix frontmatter so that it returns the lines between the two --- lines.", text)
	}
	if _, found := frontmatter("# No frontmatter\n\n---\n"); found {
		t.Errorf("frontmatter was found in a file that does not open with ---. Fix frontmatter so that it needs --- on the first line.")
	}
}
