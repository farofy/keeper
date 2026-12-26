package test

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	rulesDocument   = "AGENTS.md"
	typesDocument   = skillsDirectory + "/commit-convention/SKILL.md"
	writingDocument = skillsDirectory + "/writing-style/SKILL.md"
)

var (
	statedSubjectLimit   = regexp.MustCompile(`At most (\d+) characters, type and scope included`)
	statedBodyLimit      = regexp.MustCompile(`No line of the body or the footer is longer than (\d+) characters`)
	statedAllowedSubject = regexp.MustCompile("`([^`]+)` is an exception, a single line with no body")
)

type statedSwitch struct {
	key    string
	on     func(commitRules) bool
	phrase string
}

var switchesTheWritingSkillStates = []statedSwitch{
	{"forbidSemicolon", func(rules commitRules) bool { return rules.ForbidSemicolon }, "Never join two clauses with an em dash or a semicolon"},
	{"forbidExclamation", func(rules commitRules) bool { return rules.ForbidExclamation }, "exclamation marks"},
	{"forbidQuestions", func(rules commitRules) bool { return rules.ForbidQuestions }, "rhetorical questions"},
}

func onOneLine(markdown string) string {
	return strings.Join(strings.Fields(markdown), " ")
}

func statedNumber(sentence *regexp.Regexp, document string) (int, bool) {
	match := sentence.FindStringSubmatch(onOneLine(document))
	if match == nil {
		return 0, false
	}
	number, err := strconv.Atoi(match[1])
	return number, err == nil
}

func limitDisagreements(rules commitRules, conventionSkill, writingSkill string) []string {
	var problems []string
	limits := []struct {
		key      string
		value    int
		sentence *regexp.Regexp
	}{
		{"subjectHardMax", rules.SubjectHardMax, statedSubjectLimit},
		{"subjectMax", rules.SubjectMax, statedSubjectLimit},
		{"bodyMax", rules.BodyMax, statedBodyLimit},
	}
	for _, limit := range limits {
		stated, found := statedNumber(limit.sentence, conventionSkill)
		switch {
		case !found:
			problems = append(problems, fmt.Sprintf("%s no longer holds the sentence that matches %q, so %s in %s is pinned to nothing. Restore the sentence, or update the pattern in this check to the new wording.", typesDocument, limit.sentence, limit.key, commitRulesFile))
		case stated != limit.value:
			problems = append(problems, fmt.Sprintf("%s is %d in %s and %s states %d. Make the two equal.", limit.key, limit.value, commitRulesFile, typesDocument, stated))
		}
	}
	var allowed []string
	for _, match := range statedAllowedSubject.FindAllStringSubmatch(onOneLine(conventionSkill), -1) {
		allowed = append(allowed, match[1])
	}
	for _, subject := range rules.AllowSubjects {
		if !slices.Contains(allowed, subject) {
			problems = append(problems, fmt.Sprintf("allowSubjects in %s lists %q, which %s does not state as an exception. Remove it from the file, or add the sentence that allows it.", commitRulesFile, subject, typesDocument))
		}
	}
	for _, subject := range allowed {
		if !slices.Contains(rules.AllowSubjects, subject) {
			problems = append(problems, fmt.Sprintf("%s states %q as an exception, and allowSubjects in %s lacks it. Add it to the file, or remove the sentence.", typesDocument, subject, commitRulesFile))
		}
	}
	for _, stated := range switchesTheWritingSkillStates {
		switch {
		case !strings.Contains(onOneLine(writingSkill), stated.phrase):
			problems = append(problems, fmt.Sprintf("%s no longer holds the words %q, so %s in %s is pinned to nothing. Restore the rule, or update switchesTheWritingSkillStates to the new wording.", writingDocument, stated.phrase, stated.key, commitRulesFile))
		case !stated.on(rules):
			problems = append(problems, fmt.Sprintf("%s is off in %s, and %s states the rule with the words %q. Set it to true.", stated.key, commitRulesFile, writingDocument, stated.phrase))
		}
	}
	if !rules.ForbidCiSkip {
		problems = append(problems, fmt.Sprintf("forbidCiSkip is off in %s. Set it to true, as a marker such as [skip ci] lets a commit avoid its checks. %s does not state this rule, so this check is the only place that holds it.", commitRulesFile, typesDocument))
	}
	return problems
}

func listDisagreements(listName string, listed []string, tableName string, markdown, header string) []string {
	cells, found := tableFirstColumn(markdown, header)
	if !found {
		return []string{fmt.Sprintf("%s has no table whose first column is %q. Restore the table, or point this check at the document that now holds it.", tableName, header)}
	}
	documented := codeNames(cells)
	var problems []string
	for _, name := range listed {
		if !slices.Contains(documented, name) {
			problems = append(problems, fmt.Sprintf("%s lists %q, which the %s table in %s lacks. Add the row, or remove %q from %s.", listName, name, header, tableName, name, listName))
		}
	}
	for _, name := range documented {
		if !slices.Contains(listed, name) {
			problems = append(problems, fmt.Sprintf("the %s table in %s lists %q, which %s lacks. Add %q to %s, or remove the row.", header, tableName, name, listName, name, listName))
		}
	}
	for i, name := range documented {
		if slices.Contains(documented[:i], name) {
			problems = append(problems, fmt.Sprintf("the %s table in %s lists %q twice. Remove one of the rows.", header, tableName, name))
		}
	}
	return problems
}

func TestCommitRulesAgreeWithTheDocuments(t *testing.T) {
	repo := trackedRepository(t)
	rules := loadCommitRules(t, repo)
	reportAll(t, listDisagreements("scopes in "+commitRulesFile, rules.Scopes, rulesDocument, mustRead(t, repo, rulesDocument), "Scope"))
	reportAll(t, listDisagreements("types in "+commitRulesFile, rules.Types, typesDocument, mustRead(t, repo, typesDocument), "Type"))
	reportAll(t, limitDisagreements(rules, mustRead(t, repo, typesDocument), mustRead(t, repo, writingDocument)))
}

func TestLimitDisagreementsAreCaught(t *testing.T) {
	convention := strings.Join([]string{
		"- `Initial commit` is an exception, a single line with no",
		"  body.",
		"- At most 72 characters, type and scope included.",
		"- No line of the body or the footer is longer than 72",
		"  characters. Wrap at 70.",
	}, "\n")
	writing := strings.Join([]string{
		"- Short sentences. Never join two clauses with an em dash",
		"  or a semicolon.",
		"- No pictograph emoji, exclamation marks or rhetorical",
		"  questions.",
	}, "\n")
	expectClean(t, limitDisagreements(strictRules(), convention, writing))
	cases := []struct {
		name       string
		change     func(*commitRules)
		convention string
		writing    string
		want       string
	}{
		{"a longer subject limit", func(rules *commitRules) { rules.SubjectHardMax = 100 }, convention, writing, "subjectHardMax is 100 in " + commitRulesFile + " and " + typesDocument + " states 72"},
		{"a shorter warning limit", func(rules *commitRules) { rules.SubjectMax = 50 }, convention, writing, "subjectMax is 50 in"},
		{"a longer body limit", func(rules *commitRules) { rules.BodyMax = 80 }, convention, writing, "bodyMax is 80 in"},
		{"a document that states another subject limit", func(*commitRules) {}, strings.Replace(convention, "At most 72", "At most 50", 1), writing, "subjectHardMax is 72 in " + commitRulesFile + " and " + typesDocument + " states 50"},
		{"a document that dropped the body limit", func(*commitRules) {}, strings.Replace(convention, "longer than 72", "too long, see 72", 1), writing, "bodyMax in " + commitRulesFile + " is pinned to nothing"},
		{"an allowed subject the document does not state", func(rules *commitRules) { rules.AllowSubjects = append(rules.AllowSubjects, "wip") }, convention, writing, `lists "wip", which`},
		{"an exception the file lacks", func(rules *commitRules) { rules.AllowSubjects = nil }, convention, writing, `states "Initial commit" as an exception, and allowSubjects`},
		{"semicolons allowed", func(rules *commitRules) { rules.ForbidSemicolon = false }, convention, writing, "forbidSemicolon is off in"},
		{"exclamation marks allowed", func(rules *commitRules) { rules.ForbidExclamation = false }, convention, writing, "forbidExclamation is off in"},
		{"questions allowed", func(rules *commitRules) { rules.ForbidQuestions = false }, convention, writing, "forbidQuestions is off in"},
		{"CI skip markers allowed", func(rules *commitRules) { rules.ForbidCiSkip = false }, convention, writing, "forbidCiSkip is off in"},
		{"a document that dropped the semicolon rule", func(*commitRules) {}, convention, strings.Replace(writing, "or a semicolon", "or a comma", 1), "forbidSemicolon in " + commitRulesFile + " is pinned to nothing"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rules := strictRules()
			c.change(&rules)
			expectProblem(t, limitDisagreements(rules, c.convention, c.writing), c.want)
		})
	}
}

func TestListDisagreementsAreCaught(t *testing.T) {
	table := "| Scope | Covers |\n|---|---|\n| `config` | `.github/` |\n| `plugin` | `plugins/` |\n"
	expectClean(t, listDisagreements("scopes", []string{"plugin", "config"}, "RULES.md", table, "Scope"))
	expectProblem(t, listDisagreements("scopes", []string{"config", "plugin", "repo"}, "RULES.md", table, "Scope"), `scopes lists "repo"`)
	expectProblem(t, listDisagreements("scopes", []string{"config"}, "RULES.md", table, "Scope"), `lists "plugin", which scopes lacks`)
	expectProblem(t, listDisagreements("scopes", []string{"config", "plugin"}, "RULES.md", table+"| `plugin` | again |\n", "Scope"), `lists "plugin" twice`)
	expectProblem(t, listDisagreements("types", []string{"feat"}, "RULES.md", table, "Type"), "has no table")
}
