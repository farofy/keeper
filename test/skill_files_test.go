package test

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	skillFilePath = regexp.MustCompile("`((?:references|assets)/[A-Za-z0-9._/-]+)`")
	skillFileName = regexp.MustCompile(`[A-Za-z0-9._-]+\.[a-z]+`)
)

func skillFileProblems(repo repository) []string {
	var problems []string
	skills := repo.childDirectories(skillsDirectory)
	for _, skill := range skills {
		directory := skillsDirectory + "/" + skill
		var references []string
		named := map[string]bool{}
		for _, name := range repo.files {
			if path.Dir(name) == directory+"/references" {
				references = append(references, name)
			}
			if !strings.HasPrefix(name, directory+"/") || path.Ext(name) != ".md" {
				continue
			}
			data, err := repo.read(name)
			if err != nil {
				problems = append(problems, readFault(name, err))
				continue
			}
			for _, paragraph := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n\n") {
				for _, match := range skillFilePath.FindAllStringSubmatch(paragraph, -1) {
					reached := repo.has(directory+"/"+match[1]) || slices.ContainsFunc(skills, func(other string) bool {
						return strings.Contains(paragraph, "`"+other+"`") && repo.has(skillsDirectory+"/"+other+"/"+match[1])
					})
					if !reached {
						problems = append(problems, fmt.Sprintf("%s: the text names `%s`, and neither this skill nor a skill named in the same paragraph holds that file. Correct the path, or add the file.", name, match[1]))
					}
				}
				for _, file := range skillFileName.FindAllString(paragraph, -1) {
					if file != path.Base(name) {
						named[file] = true
					}
				}
			}
		}
		for _, reference := range references {
			if !named[path.Base(reference)] {
				problems = append(problems, fmt.Sprintf("%s: no other file of the skill names this file, so nobody reads it. Name it in %s/SKILL.md, or remove it.", reference, directory))
			}
		}
	}
	return problems
}

func TestSkillsNameTheFilesTheyHold(t *testing.T) {
	reportAll(t, skillFileProblems(trackedRepository(t)))
}

func TestSkillFileProblemsAreCaught(t *testing.T) {
	tidy := skillsDirectory + "/tidy"
	neat := skillsDirectory + "/neat"
	files := map[string]string{
		tidy + "/SKILL.md":               "Read `references/steps.md` and copy `assets/go/tidy_test.go`.\n\nThe `neat` skill holds\n`references/walk.md`.\n",
		tidy + "/references/steps.md":    "`more.md` holds the rest.\n",
		tidy + "/references/more.md":     "# More\n",
		tidy + "/assets/go/tidy_test.go": "package tidy\n",
		neat + "/SKILL.md":               "Read `references/walk.md`.\n",
		neat + "/references/walk.md":     "# Walk\n",
	}
	expectClean(t, skillFileProblems(fixtureRepository(t, files)))

	files[tidy+"/SKILL.md"] = "Read `references/step.md` and copy `assets/go/tidy_tests.go`.\n\nThe `neat` skill is another.\n\nRead `references/walk.md`.\n"
	problems := skillFileProblems(fixtureRepository(t, files))
	if len(problems) != 4 {
		t.Errorf("got %d problems, want 4: %q. Fix skillFileProblems.", len(problems), problems)
	}
	expectProblem(t, problems, "tidy/SKILL.md: the text names `references/step.md`")
	expectProblem(t, problems, "tidy/SKILL.md: the text names `assets/go/tidy_tests.go`")
	expectProblem(t, problems, "tidy/SKILL.md: the text names `references/walk.md`")
	expectProblem(t, problems, "tidy/references/steps.md: no other file of the skill names this file")
}
