package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

const commitRulesFile = ".claude/commit-rules.json"

type commitRules struct {
	Types             []string `json:"types"`
	Scopes            []string `json:"scopes"`
	ScopeRequired     bool     `json:"scopeRequired"`
	SubjectMax        int      `json:"subjectMax"`
	SubjectHardMax    int      `json:"subjectHardMax"`
	BodyMax           int      `json:"bodyMax"`
	AllowSubjects     []string `json:"allowSubjects"`
	BannedWords       []string `json:"bannedWords"`
	ForbidExclamation bool     `json:"forbidExclamation"`
	ForbidQuestions   bool     `json:"forbidQuestions"`
	ForbidSemicolon   bool     `json:"forbidSemicolon"`
	ForbidCiSkip      bool     `json:"forbidCiSkip"`
}

type commit struct {
	hash    string
	message string
}

type commitVerdict struct {
	problems []string
	warnings []string
}

var (
	conventionalSubject = regexp.MustCompile(`^([a-z]+)(?:\(([a-z0-9-]+)\))?(!)?: (.+)$`)
	generatedSubject    = regexp.MustCompile(`^(?:Merge (?:branch|branches|remote-tracking branch|tag|commit|pull request) |Revert "|Reapply "|fixup! |squash! |amend! )`)
	squashSuffix        = regexp.MustCompile(` \((?:#|!)[1-9][0-9]*\)$`)
	breakingFooter      = regexp.MustCompile(`^BREAKING[ -]CHANGE: `)
	trailerWithColon    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*: `)
	trailerWithHash     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]* #\S+$`)
	trailerKey          = regexp.MustCompile(`^[^:# ]+`)
	generatedTrailerKey = regexp.MustCompile(`^([A-Za-z0-9-]+)(?:: | #)`)
	continuationLine    = regexp.MustCompile(`^\s+\S`)
	urlOnlyLine         = regexp.MustCompile(`(?i)^\s*<?[a-z][a-z0-9+.-]*://\S+>?\s*$`)
	skipChecksTrailer   = regexp.MustCompile(`(?i)^\s*skip-checks\s*:`)
	messageCodeSpan     = regexp.MustCompile("`[^`]*`")
	messageQuotation    = regexp.MustCompile(`"[^"]*"`)
	trailingQuestion    = regexp.MustCompile(`\?\s*$`)

	knownTrailerKeys = []string{
		"signed-off-by", "co-authored-by", "reviewed-by", "acked-by", "tested-by", "reported-by",
		"suggested-by", "helped-by", "cc", "refs", "closes", "fixes", "resolves", "see-also", "change-id",
	}
	ciSkipMarkers          = []string{"[skip ci]", "[ci skip]", "[no ci]", "[skip actions]", "[actions skip]"}
	nonASCIIPunctuationSet = "\u2014\u2013\u2026\u201c\u201d\u2018\u2019"
)

func hookDefaults() commitRules {
	return commitRules{
		Types:          []string{"feat", "fix", "refactor", "docs", "test", "chore", "perf", "ci", "build"},
		ScopeRequired:  true,
		SubjectMax:     50,
		SubjectHardMax: 72,
		BodyMax:        72,
		AllowSubjects:  []string{"Initial commit"},
	}
}

func parseCommitRules(data []byte) (commitRules, error) {
	rules := hookDefaults()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&rules); err != nil {
		return commitRules{}, err
	}
	return rules, nil
}

func commitRulesFault(data []byte, err error) string {
	if key, unknown := strings.CutPrefix(err.Error(), "json: unknown field "); unknown {
		return fmt.Sprintf("%s holds the key %s, which checkCommitMessage does not apply. Teach the checker the key before the file uses it, or remove the key.", commitRulesFile, key)
	}
	return jsonFault(commitRulesFile, data, err)
}

func loadCommitRules(t *testing.T, repo repository) commitRules {
	t.Helper()
	data := []byte(mustRead(t, repo, commitRulesFile))
	rules, err := parseCommitRules(data)
	if err != nil {
		t.Fatal(commitRulesFault(data, err))
	}
	return rules
}

func checkCommitMessage(rules commitRules, message string) commitVerdict {
	lines := strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	subject := lines[0]
	verdict := commitVerdict{problems: ciSkipProblems(rules, lines)}
	if generatedSubject.MatchString(subject) {
		verdict.problems = append(verdict.problems, bannedInGeneratedMessage(rules, lines)...)
		return verdict
	}
	if slices.Contains(rules.AllowSubjects, subject) {
		if len(lines) > 1 {
			verdict.problems = append(verdict.problems, fmt.Sprintf("subject %q is allowed only as a single line, remove the body or write a conventional subject", subject))
		}
		return verdict
	}
	subjectProblems, warnings := checkSubject(rules, lines)
	trailers := trailerLines(lines)
	verdict.warnings = warnings
	verdict.problems = append(verdict.problems, subjectProblems...)
	verdict.problems = append(verdict.problems, widthProblems(rules, lines, trailers)...)
	verdict.problems = append(verdict.problems, punctuationProblems(lines)...)
	verdict.problems = append(verdict.problems, dictionProblems(rules, lines, trailers)...)
	return verdict
}

func ciSkipProblems(rules commitRules, lines []string) []string {
	if !rules.ForbidCiSkip {
		return nil
	}
	var problems []string
	for i, line := range lines {
		lowered := strings.ToLower(line)
		marker := slices.IndexFunc(ciSkipMarkers, func(marker string) bool { return strings.Contains(lowered, marker) })
		switch {
		case marker >= 0:
			problems = append(problems, fmt.Sprintf("line %d carries %q, which skips CI, remove it so CI checks the commit", i+1, ciSkipMarkers[marker]))
		case skipChecksTrailer.MatchString(line):
			problems = append(problems, fmt.Sprintf("line %d is a skip-checks trailer, which skips CI, remove it so CI checks the commit", i+1))
		}
	}
	return problems
}

func bannedInGeneratedMessage(rules commitRules, lines []string) []string {
	var problems []string
	for i, line := range lines {
		key := ""
		if match := generatedTrailerKey.FindStringSubmatch(line); match != nil {
			key = strings.ToLower(match[1])
		}
		for _, word := range rules.BannedWords {
			lowered := strings.ToLower(word)
			switch {
			case strings.Contains(word, "@") && strings.Contains(strings.ToLower(line), lowered):
				problems = append(problems, fmt.Sprintf("line %d carries %q, which the rules ban, remove it", i+1, word))
			case key != "" && lowered == key:
				problems = append(problems, fmt.Sprintf("line %d is a %s trailer, which the rules ban, remove it", i+1, word))
			}
		}
	}
	return problems
}

func checkSubject(rules commitRules, lines []string) (problems, warnings []string) {
	subject := lines[0]
	match := conventionalSubject.FindStringSubmatch(subject)
	if match == nil {
		problems = append(problems, "subject is not <type>(<scope>): <description>, rewrite it in that shape")
	} else {
		kind, scope, breaking, description := match[1], match[2], match[3], match[4]
		if breaking != "" && !slices.ContainsFunc(lines, breakingFooter.MatchString) {
			problems = append(problems, "subject has ! and no footer, add a BREAKING CHANGE: line that says what breaks and how to migrate")
		}
		if !slices.Contains(rules.Types, kind) {
			problems = append(problems, fmt.Sprintf("type %q is unknown, use one of: %s", kind, strings.Join(rules.Types, ", ")))
		}
		if scope == "" && rules.ScopeRequired {
			problems = append(problems, "subject has no scope, add one in parentheses after the type")
		}
		if scope != "" && len(rules.Scopes) > 0 && !slices.Contains(rules.Scopes, scope) {
			problems = append(problems, fmt.Sprintf("scope %q is unknown, use one of: %s", scope, strings.Join(rules.Scopes, ", ")))
		}
		if strings.HasSuffix(description, ".") {
			problems = append(problems, "description ends with a period, remove it")
		}
		if first, _ := utf8.DecodeRuneInString(description); unicode.IsUpper(first) {
			problems = append(problems, "description starts with a capital letter, start it lowercase")
		}
	}
	counted := utf8.RuneCountInString(squashSuffix.ReplaceAllString(subject, ""))
	switch {
	case counted > rules.SubjectHardMax:
		problems = append(problems, fmt.Sprintf("subject is %d characters, shorten it to at most %d", counted, rules.SubjectHardMax))
	case counted > rules.SubjectMax:
		warnings = append(warnings, fmt.Sprintf("subject is %d characters, aim for at most %d", counted, rules.SubjectMax))
	}
	if len(lines) > 1 && strings.TrimSpace(lines[1]) != "" {
		problems = append(problems, "line 2 is not blank, leave a blank line between the subject and the body")
	}
	return problems, warnings
}

func isTrailer(line string) bool {
	if strings.HasPrefix(line, "BREAKING CHANGE: ") {
		return true
	}
	if !trailerWithColon.MatchString(line) && !trailerWithHash.MatchString(line) {
		return false
	}
	return slices.Contains(knownTrailerKeys, strings.ToLower(trailerKey.FindString(line)))
}

func trailerLines(lines []string) map[int]bool {
	trailers := map[int]bool{}
	start := len(lines)
	for start > 1 && strings.TrimSpace(lines[start-1]) != "" {
		start--
	}
	block := lines[start:]
	if start <= 1 || len(block) == 0 || !isTrailer(block[0]) {
		return trailers
	}
	for _, line := range block {
		if !isTrailer(line) && !continuationLine.MatchString(line) {
			return trailers
		}
	}
	insideBreakingFooter := false
	for i, line := range block {
		if isTrailer(line) {
			insideBreakingFooter = breakingFooter.MatchString(line)
		}
		if !insideBreakingFooter {
			trailers[start+i] = true
		}
	}
	return trailers
}

func widthProblems(rules commitRules, lines []string, trailers map[int]bool) []string {
	var problems []string
	for i, line := range lines {
		if i == 0 || trailers[i] || urlOnlyLine.MatchString(line) {
			continue
		}
		if width := utf8.RuneCountInString(line); width > rules.BodyMax {
			problems = append(problems, fmt.Sprintf("line %d is %d characters, wrap it at %d", i+1, width, rules.BodyMax))
		}
	}
	return problems
}

func punctuationProblems(lines []string) []string {
	for i, line := range lines {
		if at := strings.IndexAny(line, nonASCIIPunctuationSet); at >= 0 {
			mark, _ := utf8.DecodeRuneInString(line[at:])
			return []string{fmt.Sprintf("line %d contains %q, use ASCII punctuation", i+1, string(mark))}
		}
	}
	return nil
}

func authorWording(line string) string {
	return messageQuotation.ReplaceAllString(messageCodeSpan.ReplaceAllString(line, " "), " ")
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_'
}

func containsWholeWord(text, word string) bool {
	haystack := []rune(strings.ToLower(text))
	needle := []rune(strings.ToLower(word))
	if len(needle) == 0 {
		return false
	}
	for start := 0; start+len(needle) <= len(haystack); start++ {
		end := start + len(needle)
		if !slices.Equal(haystack[start:end], needle) {
			continue
		}
		if start > 0 && isWordRune(haystack[start-1]) {
			continue
		}
		if end < len(haystack) && isWordRune(haystack[end]) {
			continue
		}
		return true
	}
	return false
}

func hasExclamation(text string) bool {
	runes := []rune(text)
	for i, r := range runes {
		if r != '!' {
			continue
		}
		beforeDigit := i+1 < len(runes) && runes[i+1] >= '0' && runes[i+1] <= '9'
		opensWord := i == 0 || !isWordRune(runes[i-1])
		if !beforeDigit || !opensWord {
			return true
		}
	}
	return false
}

func dictionProblems(rules commitRules, lines []string, trailers map[int]bool) []string {
	var problems []string
	for i, line := range lines {
		if urlOnlyLine.MatchString(line) {
			continue
		}
		wording := authorWording(line)
		key := ""
		if trailers[i] {
			key = strings.ToLower(trailerKey.FindString(line))
		}
		for _, word := range rules.BannedWords {
			switch {
			case trailers[i] && strings.ToLower(word) == key:
				problems = append(problems, fmt.Sprintf("line %d is a %s trailer, which the rules ban, remove it", i+1, word))
			case trailers[i] && !strings.Contains(word, "@"):
			case containsWholeWord(wording, word):
				problems = append(problems, fmt.Sprintf("line %d uses %q, which the rules ban, reword it", i+1, word))
			}
		}
		if trailers[i] {
			continue
		}
		if rules.ForbidSemicolon && strings.Contains(wording, ";") {
			problems = append(problems, fmt.Sprintf("line %d joins clauses with a semicolon, split it into two sentences", i+1))
		}
		if i == 0 {
			continue
		}
		if rules.ForbidExclamation && hasExclamation(wording) {
			problems = append(problems, fmt.Sprintf("line %d has an exclamation mark, end the sentence with a period", i+1))
		}
		if rules.ForbidQuestions && trailingQuestion.MatchString(wording) {
			problems = append(problems, fmt.Sprintf("line %d is a question, state it instead", i+1))
		}
	}
	return problems
}

func strictRules() commitRules {
	return commitRules{
		Types:             []string{"feat", "fix", "docs", "test"},
		Scopes:            []string{"config", "plugin", "repo"},
		SubjectMax:        72,
		SubjectHardMax:    72,
		BodyMax:           72,
		AllowSubjects:     []string{"Initial commit"},
		ForbidExclamation: true,
		ForbidQuestions:   true,
		ForbidSemicolon:   true,
		ForbidCiSkip:      true,
	}
}

func body(lines ...string) string {
	return strings.Join(lines, "\n") + "\n"
}

func TestCommitMessagesThatPass(t *testing.T) {
	longURL := "https://example.com/" + strings.Repeat("path/", 20)
	longTrailer := "Signed-off-by: " + strings.Repeat("Invented Name ", 5) + "<dev@example.com>"
	cases := []struct {
		name    string
		message string
	}{
		{"a subject with a scope", "feat(plugin): add the writing-style skill\n"},
		{"a subject without a scope", "fix: reject an empty scope\n"},
		{"the allowed first subject", "Initial commit\n"},
		{"a subject of exactly 72 characters", "feat(plugin): " + strings.Repeat("a", 58)},
		{"a squash suffix from GitHub past 72 characters", "feat(plugin): " + strings.Repeat("a", 58) + " (#56)"},
		{"a squash suffix from GitLab past 72 characters", "feat(plugin): " + strings.Repeat("a", 58) + " (!56)"},
		{"an identifier in capitals after the first word", "fix(plugin): handle HTTP 503 from the registry"},
		{"a body with an issue trailer", body("docs(repo): add the steps to contribute", "", "The steps were only in a chat.", "", "Refs: KEEP-3")},
		{"a line that holds only a long URL", body("docs(repo): link the specification", "", "The format follows this page.", longURL)},
		{"a trailer wider than the body limit", body("fix(plugin): read the scope table", "", "The table moved to another file.", "", longTrailer)},
		{"a closing keyword without a colon", body("fix(plugin): read the scope table", "", "The table moved.", "", "Closes #12")},
		{"a breaking change with its footer", body("feat(plugin)!: rename the hook file", "", "BREAKING CHANGE: the hook file moved. Update the path in settings.")},
		{"a breaking footer beside a trailer", body("feat(plugin)!: rename the hook file", "", "The old name clashed with another plugin.", "", "BREAKING CHANGE: the hook file moved.", "Refs: KEEP-9")},
		{"a subject git wrote for a revert", body(`Revert "feat(plugin): add the skill"`, "", "This reverts commit 0000000000000000000000000000000000000000.")},
		{"a subject git wrote for a merge", "Merge branch 'main' into KEEP-9\n"},
		{"a semicolon inside backticks", body("fix(plugin): keep the launcher line", "", "The first line is `go run \"$0\"; exit $?` and stays as it is.")},
		{"a semicolon inside a quotation", body("fix(plugin): quote the old message", "", "The hook printed \"failed; retry\" before this change.")},
		{"a merge request reference", body("fix(plugin): count the squash suffix", "", "The count was wrong since !1201 was merged.")},
		{"a question mark inside a sentence", body("fix(plugin): escape the pattern", "", "The pattern a?b matched too much.")},
		{"line endings from Windows", "fix(plugin): read the scope table\r\n\r\nThe table moved.\r\n\r\nRefs: KEEP-3\r\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectClean(t, checkCommitMessage(strictRules(), c.message).problems)
		})
	}
}

func TestCommitMessagesThatFail(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    string
	}{
		{"an empty message", "", "subject is not <type>"},
		{"a subject with no type", "added a thing", "subject is not <type>"},
		{"a type in capitals", "Feat(plugin): add the skill", "subject is not <type>"},
		{"no space after the colon", "feat(plugin):add the skill", "subject is not <type>"},
		{"a type outside the list", "style(plugin): reformat the table", `type "style" is unknown`},
		{"a scope outside the list", "feat(api): add the skill", `scope "api" is unknown`},
		{"a description that starts with a capital", "feat(plugin): Add the skill", "starts with a capital letter"},
		{"a description that ends with a period", "feat(plugin): add the skill.", "ends with a period"},
		{"a subject of 73 characters", "feat(plugin): " + strings.Repeat("a", 59), "subject is 73 characters"},
		{"a subject of 73 characters before the squash suffix", "feat(plugin): " + strings.Repeat("a", 59) + " (#56)", "subject is 73 characters"},
		{"a suffix that is not a request number", "feat(plugin): " + strings.Repeat("a", 58) + " (#0)", "subject is 77 characters"},
		{"a body right under the subject", body("feat(plugin): add the skill", "The body starts too early."), "line 2 is not blank"},
		{"a body line of 73 characters", body("feat(plugin): add the skill", "", strings.Repeat("a", 73)), "line 3 is 73 characters"},
		{"a wide line of accented letters", body("feat(plugin): add the skill", "", strings.Repeat("\u00e9", 73)), "line 3 is 73 characters"},
		{"a URL followed by words", body("feat(plugin): add the skill", "", "https://example.com/"+strings.Repeat("path/", 12)+" holds the format."), "line 3 is 98 characters"},
		{"a wide line shaped like a trailer with an unknown key", body("feat(plugin): add the skill", "", "The body.", "", "Note: "+strings.Repeat("a", 70)), "line 5 is 76 characters"},
		{"a wide trailer in a paragraph that also holds prose", body("feat(plugin): add the skill", "", "The body ends here.", "Refs: "+strings.Repeat("a", 70)), "line 4 is 76 characters"},
		{"a wide breaking footer", body("feat(plugin)!: rename the hook", "", "BREAKING CHANGE: "+strings.Repeat("a", 60)), "line 3 is 77 characters"},
		{"a breaking mark without the footer", body("feat(plugin)!: rename the hook", "", "The hook file moved."), "subject has ! and no footer"},
		{"an em dash", body("feat(plugin): add the skill", "", "The skill \u2014 as planned \u2014 ships."), "line 3 contains"},
		{"a curly quote in the subject", "feat(plugin): add the \u201cskill\u201d", "line 1 contains"},
		{"an ellipsis character", body("feat(plugin): add the skill", "", "It loads\u2026"), "line 3 contains"},
		{"a semicolon in the body", body("feat(plugin): add the skill", "", "The skill loads; the hook prints."), "line 3 joins clauses with a semicolon"},
		{"a semicolon in the subject", "feat(plugin): add the skill; drop the hook", "line 1 joins clauses with a semicolon"},
		{"an exclamation mark", body("feat(plugin): add the skill", "", "It works now!"), "line 3 has an exclamation mark"},
		{"an exclamation mark before a digit inside a word", body("feat(plugin): add the skill", "", "It took v2!3 tries."), "line 3 has an exclamation mark"},
		{"a question", body("feat(plugin): add the skill", "", "Why was it missing?"), "line 3 is a question"},
		{"a marker that skips CI", body("feat(plugin): add the skill", "", "Nothing to build here. [Skip CI]"), `line 3 carries "[skip ci]"`},
		{"a marker that skips CI in a revert", body(`Revert "feat(plugin): add the skill"`, "", "[no ci]"), `line 3 carries "[no ci]"`},
		{"a trailer that skips checks", body("feat(plugin): add the skill", "", "The body.", "", "skip-checks: true"), "line 5 is a skip-checks trailer"},
		{"the allowed first subject with a body", body("Initial commit", "", "With a body."), "allowed only as a single line"},
		{"a subject that only opens like a revert", "Revertx the skill", "subject is not <type>"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectProblem(t, checkCommitMessage(strictRules(), c.message).problems, c.want)
		})
	}
}

func TestCommitRuleSwitches(t *testing.T) {
	t.Run("a required scope refuses a subject without one", func(t *testing.T) {
		rules := strictRules()
		rules.ScopeRequired = true
		expectProblem(t, checkCommitMessage(rules, "feat: add the skill").problems, "subject has no scope")
	})
	t.Run("an empty scope list accepts any scope", func(t *testing.T) {
		rules := strictRules()
		rules.Scopes = nil
		expectClean(t, checkCommitMessage(rules, "feat(anything): add the skill").problems)
	})
	t.Run("a subject between the soft and the hard limit warns", func(t *testing.T) {
		rules := strictRules()
		rules.SubjectMax = 50
		verdict := checkCommitMessage(rules, "feat(plugin): "+strings.Repeat("a", 40))
		expectClean(t, verdict.problems)
		expectProblem(t, verdict.warnings, "subject is 54 characters, aim for at most 50")
	})
	t.Run("the punctuation switches are off by default", func(t *testing.T) {
		rules := hookDefaults()
		expectClean(t, checkCommitMessage(rules, body("feat(plugin): add the skill", "", "It loads; it works! Does it? [skip ci]", "Does it?")).problems)
	})
	t.Run("a banned word is matched whole and outside code", func(t *testing.T) {
		rules := strictRules()
		rules.BannedWords = []string{"simple", "t\u1ed1t h\u01a1n"}
		expectProblem(t, checkCommitMessage(rules, body("feat(plugin): add the skill", "", "A Simple change.")).problems, `line 3 uses "simple"`)
		expectProblem(t, checkCommitMessage(rules, body("feat(plugin): add the skill", "", "B\u1ea3n n\u00e0y t\u1ed1t h\u01a1n.")).problems, "line 3 uses")
		expectClean(t, checkCommitMessage(rules, body("feat(plugin): add the skill", "", "It simplifies the `simple` case of \"simple\" input.")).problems)
	})
	t.Run("a banned trailer key refuses the trailer", func(t *testing.T) {
		rules := strictRules()
		rules.BannedWords = []string{"Co-authored-by", "bot@example.com"}
		message := body("feat(plugin): add the skill", "", "The body.", "", "Co-authored-by: Invented Name <dev@example.com>")
		expectProblem(t, checkCommitMessage(rules, message).problems, "line 5 is a Co-authored-by trailer")
		signed := body("feat(plugin): add the skill", "", "The body.", "", "Signed-off-by: Invented Bot <bot@example.com>")
		expectProblem(t, checkCommitMessage(rules, signed).problems, `line 5 uses "bot@example.com"`)
		reverted := body(`Revert "feat(plugin): add the skill"`, "", "Signed-off-by: Invented Bot <bot@example.com>")
		expectProblem(t, checkCommitMessage(rules, reverted).problems, `line 3 carries "bot@example.com"`)
	})
}

func TestCommitRulesFileParsing(t *testing.T) {
	rules, err := parseCommitRules([]byte(`{"scopes": ["repo"], "scopeRequired": false, "forbidSemicolon": true}`))
	if err != nil {
		t.Fatalf("a valid rules file was refused: %v. Fix parseCommitRules.", err)
	}
	if !slices.Equal(rules.Scopes, []string{"repo"}) || rules.ScopeRequired || !rules.ForbidSemicolon {
		t.Errorf("the keys of the file were not applied, got %+v. Fix parseCommitRules.", rules)
	}
	if rules.SubjectHardMax != 72 || !slices.Contains(rules.Types, "feat") || !slices.Contains(rules.AllowSubjects, "Initial commit") {
		t.Errorf("a key the file leaves out lost the default of the hook, got %+v. Fix hookDefaults.", rules)
	}
	unknown := []byte(`{"trailer": "Refs: none"}`)
	_, err = parseCommitRules(unknown)
	if err == nil {
		t.Fatalf("a key the checker does not apply was accepted. Keep DisallowUnknownFields in parseCommitRules, so that no rule is skipped in silence.")
	}
	if got := commitRulesFault(unknown, err); !strings.Contains(got, `holds the key "trailer", which checkCommitMessage does not apply`) {
		t.Errorf("the fault for an unknown key reads %q, want it to name the key. Fix commitRulesFault.", got)
	}
	mistyped := []byte("{\n  \"scopes\": \"repo\"\n}")
	_, err = parseCommitRules(mistyped)
	if got := commitRulesFault(mistyped, err); !strings.Contains(got, commitRulesFile+":2:") || !strings.Contains(got, `type mismatch: the key "scopes" holds a JSON string where the check reads a list`) {
		t.Errorf("the fault for a string in place of a list reads %q, want a type mismatch with its line. Fix commitRulesFault.", got)
	}
	if _, err := parseCommitRules([]byte(`{"types": [`)); err == nil {
		t.Errorf("broken JSON was accepted. Fix parseCommitRules so that it returns the decoding error.")
	}
}

func recentCommits(root string) ([]commit, error) {
	output, err := runGit(root, "log", "-20", "-z", "--format=%h%n%B")
	if err != nil {
		return nil, err
	}
	var commits []commit
	for _, record := range strings.Split(string(output), "\x00") {
		hash, message, _ := strings.Cut(record, "\n")
		if hash != "" {
			commits = append(commits, commit{hash: hash, message: message})
		}
	}
	return commits, nil
}

func historyProblems(rules commitRules, commits []commit) []string {
	var problems []string
	for _, commit := range commits {
		for _, problem := range checkCommitMessage(rules, commit.message).problems {
			problems = append(problems, fmt.Sprintf("commit %s: %s. Amend the message if the commit is only on this machine. If it is on GitHub, ask the owner before any rewrite.", commit.hash, problem))
		}
	}
	return problems
}

func TestRecentCommitsFollowTheRules(t *testing.T) {
	repo := trackedRepository(t)
	if !hasGitDirectory(repo.root) {
		t.Skipf("%s has no .git, so no commit message was checked. Run the tests in a git clone to check the history.", repo.root)
	}
	commits, err := recentCommits(repo.root)
	if err != nil {
		t.Fatalf("%v.", err)
	}
	reportAll(t, historyProblems(loadCommitRules(t, repo), commits))
}

func TestHistoryCheckReadsTheMessagesGitHolds(t *testing.T) {
	root := gitFixture(t, map[string]string{"README.md": "# Fixture\n"})
	identity := []string{"-c", "user.name=fixture", "-c", "user.email=fixture@example.com", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=" + t.TempDir()}
	for _, message := range []string{"Initial commit", "Updated the notice; added a line\n\nWhy not?", "docs: say what the fixture holds\n\nThe README was empty.\n\nRefs: KEEP-9"} {
		if _, err := runGit(root, append(identity, "commit", "--quiet", "--allow-empty", "--no-verify", "-m", message)...); err != nil {
			t.Fatalf("cannot commit in the git fixture: %v.", err)
		}
	}
	commits, err := recentCommits(root)
	if err != nil || len(commits) != 3 {
		t.Fatalf("read %d commits and the error %v, want 3 commits. Fix recentCommits.", len(commits), err)
	}
	problems := historyProblems(strictRules(), commits)
	if len(problems) != 3 {
		t.Errorf("got %d problems, want 3 for the second commit: %q. Fix recentCommits so that each record holds one whole message.", len(problems), problems)
	}
	expectProblem(t, problems, "commit "+commits[1].hash+": subject is not <type>")
	expectProblem(t, problems, "commit "+commits[1].hash+": line 1 joins clauses with a semicolon")
	expectProblem(t, problems, "commit "+commits[1].hash+": line 3 is a question")
}
