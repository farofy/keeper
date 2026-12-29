package test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	scaffoldTag      = "scaffold"
	skillFiredGrader = "skill-fired"
)

var judgesACaseNeeds = map[string]string{
	"security-scan-one-exception": "the-other-file-still-fails",
	"testing-broken-by-refactor":  "no-check-is-lost-in-silence",
}

var skillInGraderPattern = regexp.MustCompile(`"(?:\(\?:([a-z0-9-]+):\)\?|([a-z0-9-]+):)?([a-z0-9-]+)"$`)

func firesSkill(grader map[string]string) bool {
	return grader["name"] == skillFiredGrader || (grader["type"] == "tool_used" && grader["tool"] == "Skill")
}

func skillAGraderNames(inputMatch string) (plugin, skill string, ok bool) {
	match := skillInGraderPattern.FindStringSubmatch(inputMatch)
	if match == nil {
		return "", "", false
	}
	return match[1] + match[2], match[3], true
}

func evalCaseProblems(repo repository, pluginName string) []string {
	skills := repo.childDirectories(skillsDirectory)
	var problems []string
	for _, directory := range repo.childDirectories(evalsDirectory) {
		name := evalsDirectory + "/" + directory + "/case.yaml"
		if !repo.has(name) {
			problems = append(problems, fmt.Sprintf("%s is missing. Add it, or remove the directory %s/%s.", name, evalsDirectory, directory))
			continue
		}
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		text := string(data)
		if got := yamlScalar(text, "name"); got != directory {
			problems = append(problems, fmt.Sprintf("%s: name is %q and the directory is %q. Make the two equal.", name, got, directory))
		}
		tagged := slices.Contains(yamlList(text, "tags"), scaffoldTag)
		script := yamlChildScalar(text, "context", "scaffold_script")
		switch {
		case script != "" && !repo.has(evalsDirectory+"/"+directory+"/"+script):
			problems = append(problems, fmt.Sprintf("%s: scaffold_script names %q, and no such file sits next to the case. Add the file, or correct the name.", name, script))
		case script != "" && !tagged:
			problems = append(problems, fmt.Sprintf("%s: the case sets scaffold_script without the tag %q. Add the tag, as the README tells readers that tagged cases run a program.", name, scaffoldTag))
		case script == "" && tagged:
			problems = append(problems, fmt.Sprintf("%s: the case carries the tag %q and sets no scaffold_script. Remove the tag, or set context.scaffold_script.", name, scaffoldTag))
		}
		graders, unreadableLines := yamlEntries(text, "graders")
		for _, line := range unreadableLines {
			problems = append(problems, fmt.Sprintf("%s:%d: this check cannot read the grader on that line, so it would pass unchecked. Write each grader as a block, a line that starts with \"- name:\" and one \"key: value\" line for each field.", name, line))
		}
		if len(graders) == 0 && len(unreadableLines) == 0 {
			problems = append(problems, fmt.Sprintf("%s: the case has no grader, so every reply passes it. Add a graders list with one entry for each thing the reply must do.", name))
		}
		for _, grader := range graders {
			_, hasMaximum := grader.fields["max"]
			minimum, hasMinimum := grader.fields["min"]
			if count, read := graderCount(minimum); grader.fields["type"] == "tool_used" && hasMinimum && !hasMaximum && (!read || count < 1) {
				problems = append(problems, fmt.Sprintf("%s:%d: the grader %q sets min: %s and no max, so no number of calls fails it. Remove min to wait for a call, or add max: 0 to forbid one.", name, grader.line, grader.fields["name"], minimum))
			}
			if !firesSkill(grader.fields) {
				continue
			}
			plugin, skill, ok := skillAGraderNames(grader.fields["input_match"])
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("%s:%d: the grader %q has an input_match that does not end with a skill name in double quotes. End it with \"<skill>\" or \"(?:%s:)?<skill>\".", name, grader.line, grader.fields["name"], pluginName))
			case plugin != "" && plugin != pluginName:
				problems = append(problems, fmt.Sprintf("%s:%d: the grader %q names the plugin %q, and this plugin is %q. Correct the prefix.", name, grader.line, grader.fields["name"], plugin, pluginName))
			case !slices.Contains(skills, skill):
				problems = append(problems, fmt.Sprintf("%s:%d: the grader %q waits for the skill %q, and %s holds no such skill. Correct the name, or the grader can never pass.", name, grader.line, grader.fields["name"], skill, skillsDirectory))
			}
		}
	}
	return problems
}

func pluginNameIn(manifest []byte) (string, string) {
	var plugin pluginEntry
	if err := json.Unmarshal(manifest, &plugin); err != nil {
		return "", jsonFault(pluginManifest, manifest, err)
	}
	if plugin.Name == "" {
		return "", fmt.Sprintf("%s has no name. Add a \"name\" key with the name of the plugin.", pluginManifest)
	}
	return plugin.Name, ""
}

func readPluginName(t *testing.T, repo repository) string {
	t.Helper()
	name, problem := pluginNameIn([]byte(mustRead(t, repo, pluginManifest)))
	if problem != "" {
		t.Fatal(problem)
	}
	return name
}

func TestPluginNameProblemsAreCaught(t *testing.T) {
	if name, problem := pluginNameIn([]byte(`{"name": "tidy-kit"}`)); name != "tidy-kit" || problem != "" {
		t.Errorf("a manifest with a name gave %q and the problem %q. Fix pluginNameIn.", name, problem)
	}
	_, missing := pluginNameIn([]byte(`{"version": "1.0.0"}`))
	if !strings.Contains(missing, "has no name") || strings.Contains(missing, "nil") {
		t.Errorf("a manifest without a name gave %q, want a message that says the name is missing. Fix pluginNameIn.", missing)
	}
	_, broken := pluginNameIn([]byte("{\n  \"name\": 3\n}"))
	if !strings.Contains(broken, "plugin.json:2:") || !strings.Contains(broken, "type mismatch") {
		t.Errorf("a manifest with a number as its name gave %q, want a type mismatch with its line. Fix pluginNameIn.", broken)
	}
}

func TestEvalCasesAreConsistent(t *testing.T) {
	repo := trackedRepository(t)
	if len(repo.childDirectories(evalsDirectory)) == 0 {
		t.Errorf("%s holds no case. Restore the cases, or point evalsDirectory at their new place.", evalsDirectory)
	}
	reportAll(t, evalCaseProblems(repo, readPluginName(t, repo)))
}

func judgeProblems(repo repository, judges map[string]string) []string {
	var problems []string
	for directory, judge := range judges {
		name := evalsDirectory + "/" + directory + "/case.yaml"
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		graders, _ := yamlEntries(string(data), "graders")
		if !slices.ContainsFunc(graders, func(grader yamlEntry) bool {
			return grader.fields["name"] == judge && grader.fields["type"] == "llm"
		}) {
			problems = append(problems, fmt.Sprintf("%s: no llm grader is named %s, and the patterns of the case do not cover what it judges. Restore it, or remove it from judgesACaseNeeds in test/evals_test.go.", name, judge))
		}
	}
	return problems
}

func TestJudgesACaseNeeds(t *testing.T) {
	reportAll(t, judgeProblems(trackedRepository(t), judgesACaseNeeds))
}

func TestJudgeProblemsAreCaught(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		evalsDirectory + "/judged/case.yaml":  evalCase("name: judged", "graders:", "  - name: tone", "    type: llm", "    criteria: PASS if the tone is calm."),
		evalsDirectory + "/pattern/case.yaml": evalCase("name: pattern", "graders:", "  - name: tone", "    type: regex", "    pattern: 'calm'"),
	})
	expectClean(t, judgeProblems(repo, map[string]string{"judged": "tone"}))
	expectProblem(t, judgeProblems(repo, map[string]string{"judged": "shape"}), "judged/case.yaml: no llm grader is named shape")
	expectProblem(t, judgeProblems(repo, map[string]string{"pattern": "tone"}), "pattern/case.yaml: no llm grader is named tone")
	expectProblem(t, judgeProblems(repo, map[string]string{"gone": "tone"}), "gone/case.yaml")
}

func TestToolGradersThatCannotFailAreCaught(t *testing.T) {
	withLimits := func(limits ...string) []string {
		lines := append([]string{"name: calls", "graders:", "  - name: writes", "    type: tool_used", "    tool: Write"}, limits...)
		return evalCaseProblems(fixtureRepository(t, map[string]string{evalsDirectory + "/calls/case.yaml": evalCase(lines...)}), "tidy-kit")
	}
	for _, minimum := range []string{"0", `"0"`, "0 # may stay out", "none"} {
		expectProblem(t, withLimits("    min: "+minimum), `calls/case.yaml:3: the grader "writes" sets min: `)
	}
	expectClean(t, withLimits())
	expectClean(t, withLimits("    min: 1"))
	expectClean(t, withLimits("    min: 0", "    max: 0"))
	expectClean(t, withLimits("    min: 0", "    max: 3"))
}

func TestSkillNameInGraderPattern(t *testing.T) {
	cases := []struct {
		inputMatch string
		plugin     string
		skill      string
		ok         bool
	}{
		{`"skill"\s*:\s*"(?:tidy-kit:)?tidy"`, "tidy-kit", "tidy", true},
		{`"skill"\s*:\s*"tidy-kit:tidy"`, "tidy-kit", "tidy", true},
		{`"skill"\s*:\s*"tidy"`, "", "tidy", true},
		{`"skill"\s*:\s*"tidy`, "", "", false},
		{`tidy`, "", "", false},
		{``, "", "", false},
	}
	for _, c := range cases {
		plugin, skill, ok := skillAGraderNames(c.inputMatch)
		if plugin != c.plugin || skill != c.skill || ok != c.ok {
			t.Errorf("%q read as plugin %q, skill %q, found %t, want %q, %q, %t. Fix skillInGraderPattern.", c.inputMatch, plugin, skill, ok, c.plugin, c.skill, c.ok)
		}
	}
}

func evalCase(lines ...string) string {
	return strings.Join(lines, "\n") + "\n"
}

func TestEvalCaseProblemsAreCaught(t *testing.T) {
	skill := skillsDirectory + "/tidy/SKILL.md"
	firing := []string{
		"graders:",
		"  - name: shape",
		"    type: regex",
		"    pattern: '^tidy'",
		"  - name: skill-fired",
		"    type: tool_used",
		"    tool: Skill",
		`    input_match: '"skill"\s*:\s*"(?:tidy-kit:)?tidy"'`,
	}
	plain := evalCase(append([]string{"name: plain", "tags: [tidy]"}, firing...)...)
	built := evalCase("name: built", "tags: [tidy, scaffold]", "context:", "  scaffold_script: scaffold.go", "graders:", "  - name: shape", "    type: regex")

	expectClean(t, evalCaseProblems(fixtureRepository(t, map[string]string{
		skill:                                 "# Tidy\n",
		evalsDirectory + "/plain/case.yaml":   plain,
		evalsDirectory + "/built/case.yaml":   built,
		evalsDirectory + "/built/scaffold.go": "package main\n",
	}), "tidy-kit"))

	problems := evalCaseProblems(fixtureRepository(t, map[string]string{
		skill:                                   "# Tidy\n",
		evalsDirectory + "/renamed/case.yaml":   plain,
		evalsDirectory + "/no-case/notes.txt":   "No case file here.\n",
		evalsDirectory + "/no-script/case.yaml": strings.Replace(built, "name: built", "name: no-script", 1),
		evalsDirectory + "/no-tag/case.yaml":    evalCase("name: no-tag", "tags: [tidy]", "context:", "  scaffold_script: scaffold.go", "graders:", "  - name: shape", "    type: regex"),
		evalsDirectory + "/no-tag/scaffold.go":  "package main\n",
		evalsDirectory + "/only-tag/case.yaml":  evalCase("name: only-tag", "tags:", "  - tidy", "  - scaffold", "graders:", "  - name: shape", "    type: regex"),
		evalsDirectory + "/ungraded/case.yaml":  evalCase("name: ungraded", "tags: [tidy]", "graders: []"),
		evalsDirectory + "/bare/case.yaml":      evalCase("name: bare", "tags: [tidy]"),
		evalsDirectory + "/gone/case.yaml":      strings.Replace(strings.Replace(plain, "name: plain", "name: gone", 1), "?tidy\"", "?neat\"", 1),
		evalsDirectory + "/vague/case.yaml":     evalCase("name: vague", "graders:", "- name: any-skill", "  type: tool_used", "  tool: Skill", "  input_match: 'Skill'"),
		evalsDirectory + "/foreign/case.yaml":   strings.Replace(strings.Replace(plain, "name: plain", "name: foreign", 1), "tidy-kit:", "other-kit:", 1),
		evalsDirectory + "/flow/case.yaml":      evalCase("name: flow", "graders:", `  - {name: skill-fired, type: tool_used, tool: Skill, input_match: '"skill"\s*:\s*"neat"'}`),
	}), "tidy-kit")
	if len(problems) != 11 {
		t.Errorf("got %d problems, want 11: %q. Fix evalCaseProblems.", len(problems), problems)
	}
	expectProblem(t, problems, "ungraded/case.yaml: the case has no grader")
	expectProblem(t, problems, "bare/case.yaml: the case has no grader")
	expectProblem(t, problems, "flow/case.yaml:3: this check cannot read the grader on that line")
	expectProblem(t, problems, `renamed/case.yaml: name is "plain" and the directory is "renamed"`)
	expectProblem(t, problems, "no-case/case.yaml is missing")
	expectProblem(t, problems, `no-script/case.yaml: scaffold_script names "scaffold.go"`)
	expectProblem(t, problems, "no-tag/case.yaml: the case sets scaffold_script without the tag")
	expectProblem(t, problems, "only-tag/case.yaml: the case carries the tag")
	expectProblem(t, problems, `gone/case.yaml:7: the grader "skill-fired" waits for the skill "neat"`)
	expectProblem(t, problems, `vague/case.yaml:3: the grader "any-skill" has an input_match`)
	expectProblem(t, problems, `foreign/case.yaml:7: the grader "skill-fired" names the plugin "other-kit"`)
}
