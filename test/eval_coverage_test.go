package test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func graderCount(value string) (count int, read bool) {
	number, _, _ := strings.Cut(value, " #")
	count, err := strconv.Atoi(strings.TrimSpace(number))
	return count, err == nil
}

func skillCoverageProblems(repo repository) []string {
	called := map[string]bool{}
	heldBack := map[string]bool{}
	for _, directory := range repo.childDirectories(evalsDirectory) {
		data, err := repo.read(evalsDirectory + "/" + directory + "/case.yaml")
		if err != nil {
			continue
		}
		graders, _ := yamlEntries(string(data), "graders")
		for _, grader := range graders {
			if !firesSkill(grader.fields) {
				continue
			}
			_, skill, ok := skillAGraderNames(grader.fields["input_match"])
			if !ok {
				continue
			}
			_, hasMinimum := grader.fields["min"]
			minimum, minimumRead := graderCount(grader.fields["min"])
			maximum, maximumRead := graderCount(grader.fields["max"])
			switch {
			case maximumRead && maximum == 0:
				heldBack[skill] = true
			case !hasMinimum || (minimumRead && minimum > 0):
				called[skill] = true
			}
		}
	}
	var problems []string
	for _, skill := range repo.childDirectories(skillsDirectory) {
		if !called[skill] {
			problems = append(problems, fmt.Sprintf("%s/%s: no eval case waits for this skill to be called. Add a case under %s with a tool_used grader on Skill whose input_match ends with \"%s\".", skillsDirectory, skill, evalsDirectory, skill))
		}
		if !heldBack[skill] {
			problems = append(problems, fmt.Sprintf("%s/%s: no eval case checks that this skill stays out of a task it has no part in. Add a case under %s with a tool_used grader on Skill that sets max: 0 and whose input_match ends with \"%s\".", skillsDirectory, skill, evalsDirectory, skill))
		}
	}
	return problems
}

func TestEverySkillHasACaseOnEachSide(t *testing.T) {
	reportAll(t, skillCoverageProblems(trackedRepository(t)))
}

func TestSkillCoverageProblemsAreCaught(t *testing.T) {
	called := evalCase("name: called", "graders:", "  - name: skill-fired", "    type: tool_used", "    tool: Skill", "    arm: with-only", `    input_match: '"skill"\s*:\s*"(?:tidy-kit:)?tidy"'`)
	heldBack := evalCase("name: held-back", "graders:", "  - name: skill-not-fired", "    type: tool_used", "    tool: Skill", "    arm: both", "    min: 0", "    max: 0", `    input_match: '"skill"\s*:\s*"(?:tidy-kit:)?tidy"'`)

	expectClean(t, skillCoverageProblems(fixtureRepository(t, map[string]string{
		skillsDirectory + "/tidy/SKILL.md":      "# Tidy\n",
		evalsDirectory + "/called/case.yaml":    called,
		evalsDirectory + "/held-back/case.yaml": heldBack,
	})))

	problems := skillCoverageProblems(fixtureRepository(t, map[string]string{
		skillsDirectory + "/tidy/SKILL.md":      "# Tidy\n",
		skillsDirectory + "/neat/SKILL.md":      "# Neat\n",
		skillsDirectory + "/bare/SKILL.md":      "# Bare\n",
		evalsDirectory + "/called/case.yaml":    called,
		evalsDirectory + "/held-back/case.yaml": evalCase("name: held-back", "graders:", "  - name: skill-not-fired", "    type: tool_used", "    tool: Skill", "    max: 0", `    input_match: '"skill"\s*:\s*"neat"'`),
	}))
	if len(problems) != 4 {
		t.Errorf("got %d problems, want 4: %q. Fix skillCoverageProblems.", len(problems), problems)
	}
	withMinimum := func(minimum string) []string {
		return skillCoverageProblems(fixtureRepository(t, map[string]string{
			skillsDirectory + "/tidy/SKILL.md":      "# Tidy\n",
			evalsDirectory + "/called/case.yaml":    strings.Replace(called, "    arm: with-only\n", "    arm: with-only\n    min: "+minimum+"\n", 1),
			evalsDirectory + "/held-back/case.yaml": heldBack,
		}))
	}
	for _, minimum := range []string{"0", "00", `"0"`, "0 # the skill may stay out", "0.0", "none"} {
		expectProblem(t, withMinimum(minimum), "skills/tidy: no eval case waits for this skill to be called")
	}
	for _, minimum := range []string{"1", "2", "1 # at least once"} {
		expectClean(t, withMinimum(minimum))
	}
	expectClean(t, skillCoverageProblems(fixtureRepository(t, map[string]string{
		skillsDirectory + "/tidy/SKILL.md":      "# Tidy\n",
		evalsDirectory + "/called/case.yaml":    called,
		evalsDirectory + "/held-back/case.yaml": strings.Replace(heldBack, "    max: 0\n", "    max: 0 # never\n", 1),
	})))
	expectProblem(t, problems, "skills/tidy: no eval case checks that this skill stays out")
	expectProblem(t, problems, "skills/neat: no eval case waits for this skill to be called")
	expectProblem(t, problems, "skills/bare: no eval case waits for this skill to be called")
	expectProblem(t, problems, "skills/bare: no eval case checks that this skill stays out")
}
