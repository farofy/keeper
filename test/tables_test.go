package test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

const (
	claudeDocument = "CLAUDE.md"
	labelsDocument = "MAINTAINING.md"
	typeLabel      = "type::"
	areaLabel      = "area::"
	areaLabelRow   = areaLabel + "<scope>"
)

var labelColor = regexp.MustCompile(`^[0-9A-Fa-f]{6}$`)

func rowCountProblems(document, tableName, header string, markdown string, names []string, source string) []string {
	cells, found := tableFirstColumn(markdown, header)
	if !found {
		return []string{fmt.Sprintf("%s has no table whose first column is %q. Restore the %s table.", document, header, tableName)}
	}
	rows := codeNames(cells)
	var problems []string
	for _, name := range names {
		count := 0
		for _, row := range rows {
			if row == name {
				count++
			}
		}
		if count != 1 {
			problems = append(problems, fmt.Sprintf("the %s table in %s has %d rows for %q, which %s holds. Give it exactly one row.", tableName, document, count, name, source))
		}
	}
	for _, row := range rows {
		if !slices.Contains(names, row) {
			problems = append(problems, fmt.Sprintf("the %s table in %s has a row for %q, which %s does not hold. Remove the row, or add %q there.", tableName, document, row, source, row))
		}
	}
	return problems
}

func registeredEvents(manifest []byte) ([]string, string) {
	var hooks hooksFile
	if err := json.Unmarshal(manifest, &hooks); err != nil {
		return nil, jsonFault(hooksManifest, manifest, err)
	}
	events := make([]string, 0, len(hooks.Hooks))
	for event := range hooks.Hooks {
		events = append(events, event)
	}
	sort.Strings(events)
	return events, ""
}

func readmeHookProblems(readme string, manifest []byte) []string {
	events, fault := registeredEvents(manifest)
	if fault != "" {
		return []string{fault}
	}
	return rowCountProblems(readmeDocument, "hook", "Hook", readme, events, hooksManifest)
}

func labelProblems(maintaining string, types []string) []string {
	rows, found := tableRows(maintaining, "Label")
	if !found {
		return []string{fmt.Sprintf("%s has no table whose first column is \"Label\". Restore the label table.", labelsDocument)}
	}
	var problems []string
	rowsFor := map[string]int{}
	typeWithColor := map[string]string{}
	for _, row := range rows {
		label := codeNames(row[:1])[0]
		rowsFor[label]++
		color := ""
		if len(row) > 1 {
			if spans := codeSpansIn(row[1]); len(spans) > 0 {
				color = strings.ToUpper(spans[0])
			}
		}
		if !labelColor.MatchString(color) {
			problems = append(problems, fmt.Sprintf("the label table in %s gives %q the color %q. Write six hex digits in backticks, as gh label create takes them.", labelsDocument, label, color))
			continue
		}
		kind, isType := strings.CutPrefix(label, typeLabel)
		switch {
		case !isType:
		case !slices.Contains(types, kind):
			problems = append(problems, fmt.Sprintf("the label table in %s has a row for %q, and %s lists no type %q. Remove the row, or add the type.", labelsDocument, label, commitRulesFile, kind))
		case typeWithColor[color] != "" && typeWithColor[color] != label:
			problems = append(problems, fmt.Sprintf("the label table in %s gives %q and %q the same color %s. Give each type its own color, so that a reviewer tells them apart.", labelsDocument, typeWithColor[color], label, color))
		default:
			typeWithColor[color] = label
		}
		if strings.HasPrefix(label, areaLabel) && label != areaLabelRow {
			problems = append(problems, fmt.Sprintf("the label table in %s has a row for %q. Keep one row named %q, as every area label has the same color.", labelsDocument, label, areaLabelRow))
		}
	}
	for _, label := range append([]string{areaLabelRow}, withPrefix(typeLabel, types)...) {
		if rowsFor[label] != 1 {
			problems = append(problems, fmt.Sprintf("the label table in %s has %d rows for %q. Give it exactly one row with its color.", labelsDocument, rowsFor[label], label))
		}
	}
	return problems
}

func withPrefix(prefix string, names []string) []string {
	prefixed := make([]string, 0, len(names))
	for _, name := range names {
		prefixed = append(prefixed, prefix+name)
	}
	return prefixed
}

func scopePathProblems(repo repository, rules string) []string {
	rows, found := tableRows(rules, "Scope")
	if !found {
		return []string{fmt.Sprintf("%s has no table whose first column is \"Scope\". Restore the scope table.", rulesDocument)}
	}
	var problems []string
	for _, row := range rows {
		scope := codeNames(row[:1])[0]
		var covered []string
		if len(row) > 1 {
			covered = codeSpansIn(row[1])
		}
		if len(covered) == 0 {
			problems = append(problems, fmt.Sprintf("the scope table in %s lists no path for %q. Name the files and directories the scope covers, each in backticks.", rulesDocument, scope))
		}
		for _, name := range covered {
			directory, isDirectory := strings.CutSuffix(name, "/")
			switch {
			case isDirectory && !repo.hasDirectory(directory):
				problems = append(problems, fmt.Sprintf("the scope table in %s lists the directory %q under %q, and no tracked file sits in it. Correct the entry, or remove it.", rulesDocument, name, scope))
			case !isDirectory && !repo.has(name):
				problems = append(problems, fmt.Sprintf("the scope table in %s lists the file %q under %q, which is not in the repository. Correct the entry, or remove it. Write a directory with a slash at its end.", rulesDocument, name, scope))
			}
		}
	}
	return problems
}

func rulesImportProblems(claude string) []string {
	for _, line := range strings.Split(strings.ReplaceAll(claude, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "@"+rulesDocument {
			return nil
		}
	}
	return []string{fmt.Sprintf("%s has no line @%s, so Claude Code loads none of the rules in %s. Restore the line.", claudeDocument, rulesDocument, rulesDocument)}
}

func TestClaudeFileImportsTheRules(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, rulesImportProblems(mustRead(t, repo, claudeDocument)))
}

func TestMissingRulesImportIsCaught(t *testing.T) {
	expectClean(t, rulesImportProblems("@"+rulesDocument+"\n"))
	expectClean(t, rulesImportProblems("# Rules\r\n\r\n"+"@"+rulesDocument+"\r\n"))
	expectProblem(t, rulesImportProblems(""), "CLAUDE.md has no line @AGENTS.md")
	expectProblem(t, rulesImportProblems("See AGENTS.md.\n"), "CLAUDE.md has no line @AGENTS.md")
}

func TestReadmeListsEveryHookEventOnce(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, readmeHookProblems(mustRead(t, repo, readmeDocument), []byte(mustRead(t, repo, hooksManifest))))
}

func TestLabelTableMatchesTheCommitTypes(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, labelProblems(mustRead(t, repo, labelsDocument), loadCommitRules(t, repo).Types))
}

func TestScopeTablePathsExist(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, scopePathProblems(repo, mustRead(t, repo, rulesDocument)))
}

func TestReadmeHookTableProblemsAreCaught(t *testing.T) {
	table := func(rows ...string) string {
		return "## Skills\n\n| Skill | Covers |\n|---|---|\n| [`tidy`](skills/tidy/SKILL.md) | Tidying |\n\n## Hooks\n\n| Hook | Does |\n|---|---|\n" + strings.Join(rows, "\n") + "\n"
	}
	session := "| [`SessionStart`](hooks/hooks.json) | Adds the rules |"
	subagent := "| [`SubagentStart`](hooks/hooks.json) | Adds the rules to a subagent |"
	one := []byte(`{"hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": "true"}]}]}}`)
	two := []byte(`{"hooks": {"SessionStart": [{"hooks": []}], "SubagentStart": [{"hooks": []}]}}`)
	expectClean(t, readmeHookProblems(table(session), one))
	expectClean(t, readmeHookProblems(table(subagent, session), two))
	expectProblem(t, readmeHookProblems(table(session), two), `has 0 rows for "SubagentStart"`)
	expectProblem(t, readmeHookProblems(table(session, subagent), one), `has a row for "SubagentStart"`)
	expectProblem(t, readmeHookProblems(table(session, session), one), `has 2 rows for "SessionStart"`)
	expectProblem(t, readmeHookProblems(table(), one), `has 0 rows for "SessionStart"`)
	expectProblem(t, readmeHookProblems("# No table\n", one), `has no table whose first column is "Hook"`)
	expectProblem(t, readmeHookProblems(table(session), []byte(`{"hooks": `)), "hooks.json:1:10: not valid JSON")
}

func TestLabelTableProblemsAreCaught(t *testing.T) {
	table := func(rows ...string) string {
		return "## Labels\n\n| Label | Color |\n|---|---|\n" + strings.Join(rows, "\n") + "\n\n## Merge\n"
	}
	area := "| `area::<scope>` | `F57C00` orange |"
	feat := "| `type::feat` | `0052CC` blue |"
	fix := "| `type::fix` | `d73a4a` red |"
	types := []string{"feat", "fix"}
	expectClean(t, labelProblems(table(area, feat, fix), types))
	expectClean(t, labelProblems(table(fix, feat, area, "| `priority::high` | `F57C00` orange |"), types))
	cases := []struct {
		name string
		rows []string
		want string
	}{
		{"a type without a row", []string{area, feat}, `has 0 rows for "type::fix"`},
		{"a type with two rows", []string{area, feat, fix, fix}, `has 2 rows for "type::fix"`},
		{"a row for a type the rules lack", []string{area, feat, fix, "| `type::style` | `112233` navy |"}, `lists no type "style"`},
		{"no area row", []string{feat, fix}, `has 0 rows for "area::<scope>"`},
		{"two area rows", []string{area, area, feat, fix}, `has 2 rows for "area::<scope>"`},
		{"an area row for one scope", []string{area, feat, fix, "| `area::plugin` | `F57C00` orange |"}, `has a row for "area::plugin"`},
		{"a color of five digits", []string{area, feat, "| `type::fix` | `D73A4` red |"}, `gives "type::fix" the color "D73A4"`},
		{"a color with a hash", []string{area, feat, "| `type::fix` | `#D73A4A` red |"}, `gives "type::fix" the color "#D73A4A"`},
		{"a color that is a word", []string{area, feat, "| `type::fix` | red |"}, `gives "type::fix" the color ""`},
		{"a row with no color cell", []string{area, feat, "| `type::fix` |"}, `gives "type::fix" the color ""`},
		{"two types with one color", []string{area, feat, "| `type::fix` | `0052cc` blue |"}, `gives "type::feat" and "type::fix" the same color 0052CC`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectProblem(t, labelProblems(table(c.rows...), types), c.want)
		})
	}
	expectProblem(t, labelProblems("# No table\n", types), `has no table whose first column is "Label"`)
}

func TestScopeTablePathProblemsAreCaught(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		"AGENTS.md":            "# Rules\n",
		".github/labels.yml":   "labels: []\n",
		"plugins/tidy/a.json":  "{}\n",
		"docs/guides/start.md": "# Start\n",
	})
	table := func(rows ...string) string {
		return "## Commits\n\n| Scope | Covers |\n|---|---|\n" + strings.Join(rows, "\n") + "\n"
	}
	expectClean(t, scopePathProblems(repo, table("| `config` | `.github/` |", "| `plugin` | `plugins/` |", "| `repo` | `AGENTS.md`, `docs/guides/`, `docs/guides/start.md` |")))
	cases := []struct {
		name string
		row  string
		want string
	}{
		{"a file that was renamed", "| `repo` | `AGENTS.md`, `CONTRIBUTING.md` |", `lists the file "CONTRIBUTING.md" under "repo"`},
		{"a directory that is gone", "| `config` | `.github/`, `.claude/` |", `lists the directory ".claude/" under "config"`},
		{"a directory written without its slash", "| `plugin` | `plugins` |", `lists the file "plugins" under "plugin"`},
		{"a file written as a directory", "| `repo` | `AGENTS.md/` |", `lists the directory "AGENTS.md/" under "repo"`},
		{"a directory whose name only starts the same", "| `plugin` | `plug/` |", `lists the directory "plug/" under "plugin"`},
		{"a scope with no path", "| `repo` | everything else |", `lists no path for "repo"`},
		{"a scope with no second cell", "| `repo` |", `lists no path for "repo"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectProblem(t, scopePathProblems(repo, table(c.row)), c.want)
		})
	}
	expectProblem(t, scopePathProblems(repo, "# No table\n"), `has no table whose first column is "Scope"`)
}
