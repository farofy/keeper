package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	pluginManifest      = pluginDirectory + "/.claude-plugin/plugin.json"
	marketplaceManifest = ".claude-plugin/marketplace.json"
	readmeDocument      = "README.md"
	changelogDocument   = "CHANGELOG.md"
)

var filesThePluginCopies = []string{"LICENSE", "NOTICE"}

type pluginEntry struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	License     string `json:"license"`
}

type marketplace struct {
	Plugins []pluginEntry `json:"plugins"`
}

func skillProblems(repo repository) []string {
	var problems []string
	for _, skill := range repo.childDirectories(skillsDirectory) {
		name := skillsDirectory + "/" + skill + "/SKILL.md"
		if !repo.has(name) {
			problems = append(problems, fmt.Sprintf("%s is missing. Add it, or remove the directory %s/%s.", name, skillsDirectory, skill))
			continue
		}
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		fields, found := frontmatter(string(data))
		if !found {
			problems = append(problems, fmt.Sprintf("%s:1: no frontmatter. Open the file with a --- line, then name and description, then a closing --- line.", name))
			continue
		}
		if got := yamlScalar(fields, "name"); got != skill {
			problems = append(problems, fmt.Sprintf("%s: the frontmatter name is %q and the directory is %q. Make the two equal.", name, got, skill))
		}
		problems = append(problems, plainScalarProblems(name, fields)...)
		if yamlScalar(fields, "description") == "" {
			problems = append(problems, fmt.Sprintf("%s: the frontmatter has no description. Add one that says when to use the skill.", name))
		}
	}
	return problems
}

func plainScalarProblems(name, fields string) []string {
	var problems []string
	for _, line := range strings.Split(fields, "\n") {
		key, value, isField := yamlKeyValue(line)
		if !isField || value == "" || indentOf(line) != 0 || yamlBlockScalar.MatchString(value) || strings.ContainsAny(value[:1], `"'`) {
			continue
		}
		if strings.Contains(value, ": ") || strings.HasSuffix(value, ":") || strings.Contains(value, " #") || strings.ContainsAny(value[:1], "[]{},#&*!|>%@`") {
			problems = append(problems, fmt.Sprintf("%s: the value of %s is not valid YAML without quotes, or YAML reads only a part of it. Put the whole value in double quotes, as a strict parser drops the skill or its description.", name, key))
		}
	}
	return problems
}

func readmeSkillProblems(readme string, skills []string) []string {
	cells, found := tableFirstColumn(readme, "Skill")
	if !found {
		return []string{fmt.Sprintf("%s has no table whose first column is \"Skill\". Restore the skill table.", readmeDocument)}
	}
	rows := codeNames(cells)
	var problems []string
	for _, skill := range skills {
		count := 0
		for _, row := range rows {
			if row == skill {
				count++
			}
		}
		if count != 1 {
			problems = append(problems, fmt.Sprintf("the skill table in %s has %d rows for %q. Give the skill exactly one row.", readmeDocument, count, skill))
		}
	}
	for _, row := range rows {
		if !slices.Contains(skills, row) {
			problems = append(problems, fmt.Sprintf("the skill table in %s has a row for %q, and %s holds no such skill. Remove the row, or add the skill.", readmeDocument, row, skillsDirectory))
		}
	}
	return problems
}

func manifestProblems(pluginJSON, marketplaceJSON []byte) []string {
	var plugin pluginEntry
	if err := json.Unmarshal(pluginJSON, &plugin); err != nil {
		return []string{jsonFault(pluginManifest, pluginJSON, err)}
	}
	var market marketplace
	if err := json.Unmarshal(marketplaceJSON, &market); err != nil {
		return []string{jsonFault(marketplaceManifest, marketplaceJSON, err)}
	}
	var problems []string
	if plugin.Version == "" {
		problems = append(problems, fmt.Sprintf("%s has no version. Add one, as an installed copy updates only when the version moves.", pluginManifest))
	}
	at := slices.IndexFunc(market.Plugins, func(entry pluginEntry) bool { return entry.Name == plugin.Name })
	if at < 0 {
		return append(problems, fmt.Sprintf("%s has no entry named %q. Add the entry, or correct the name in %s.", marketplaceManifest, plugin.Name, pluginManifest))
	}
	entry := market.Plugins[at]
	if entry.Description != plugin.Description {
		problems = append(problems, fmt.Sprintf("the description is %q in %s and %q in %s. Make the two equal.", plugin.Description, pluginManifest, entry.Description, marketplaceManifest))
	}
	if entry.License != plugin.License {
		problems = append(problems, fmt.Sprintf("the license is %q in %s and %q in %s. Make the two equal.", plugin.License, pluginManifest, entry.License, marketplaceManifest))
	}
	return problems
}

func changelogProblems(pluginJSON []byte, changelog string) []string {
	var plugin pluginEntry
	if err := json.Unmarshal(pluginJSON, &plugin); err != nil {
		return []string{jsonFault(pluginManifest, pluginJSON, err)}
	}
	heading := fmt.Sprintf("## %s (", plugin.Version)
	lines := strings.Split(changelog, "\n")
	at := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, heading) })
	if at < 0 {
		return []string{fmt.Sprintf("%s has no entry for version %s of %s. Add the heading \"%s<year-month-day>)\" above the newest entry, and say under it what changed for a person who uses the plugin.", changelogDocument, plugin.Version, pluginManifest, heading)}
	}
	for _, line := range lines[at+1:] {
		if strings.HasPrefix(line, "## ") {
			break
		}
		if strings.HasPrefix(line, "- ") {
			return nil
		}
	}
	return []string{fmt.Sprintf("%s:%d: the entry for version %s holds no list item. Say under it, in a line that starts with \"- \", what changed for a person who uses the plugin.", changelogDocument, at+1, plugin.Version)}
}

func copyProblems(repo repository) []string {
	var problems []string
	for _, name := range filesThePluginCopies {
		duplicate := pluginDirectory + "/" + name
		var contents [][]byte
		for _, file := range []string{name, duplicate} {
			if !repo.has(file) {
				problems = append(problems, fmt.Sprintf("%s is not in the repository. The plugin carries a copy of %s, as an installed plugin holds only its own directory, so add %s and keep the two identical.", file, name, file))
				continue
			}
			content, err := repo.read(file)
			if err != nil {
				problems = append(problems, readFault(file, err))
				continue
			}
			contents = append(contents, content)
		}
		if len(contents) == 2 && !bytes.Equal(contents[0], contents[1]) {
			problems = append(problems, fmt.Sprintf("%s differs from %s. Copy %s over it.", duplicate, name, name))
		}
	}
	return problems
}

func TestEverySkillIsNamedAfterItsDirectory(t *testing.T) {
	repo := trackedRepository(t)
	if len(repo.childDirectories(skillsDirectory)) == 0 {
		t.Errorf("%s holds no skill. Restore the skills, or point skillsDirectory at their new place.", skillsDirectory)
	}
	reportAll(t, skillProblems(repo))
}

func TestReadmeListsEverySkillOnce(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, readmeSkillProblems(mustRead(t, repo, readmeDocument), repo.childDirectories(skillsDirectory)))
}

func TestManifestsAgree(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, manifestProblems([]byte(mustRead(t, repo, pluginManifest)), []byte(mustRead(t, repo, marketplaceManifest))))
}

func TestChangelogHasTheVersionOfThePlugin(t *testing.T) {
	repo := trackedRepository(t)
	reportAll(t, changelogProblems([]byte(mustRead(t, repo, pluginManifest)), mustRead(t, repo, changelogDocument)))
}

func TestPluginCarriesTheRootLicenseFiles(t *testing.T) {
	reportAll(t, copyProblems(trackedRepository(t)))
}

func TestSkillProblemsAreCaught(t *testing.T) {
	good := "---\nname: tidy\ndescription: Use before tidying.\n---\n\n# Tidy\n"
	expectClean(t, skillProblems(fixtureRepository(t, map[string]string{
		skillsDirectory + "/tidy/SKILL.md": good,
	})))
	problems := skillProblems(fixtureRepository(t, map[string]string{
		skillsDirectory + "/tidy/SKILL.md":       strings.Replace(good, "name: tidy", "name: neat", 1),
		skillsDirectory + "/quiet/SKILL.md":      "---\nname: quiet\ndescription:\n---\n",
		skillsDirectory + "/folded/SKILL.md":     "---\nname: folded\ndescription: >\n  Use before\n  folding.\n---\n",
		skillsDirectory + "/bare/SKILL.md":       "# Bare\n",
		skillsDirectory + "/empty/reference.md":  "A reference with no skill file beside it.\n",
		skillsDirectory + "/open/SKILL.md":       "---\nname: open\ndescription: Never closes.\n",
		skillsDirectory + "/README.md":           "Not a skill directory.\n",
		pluginDirectory + "/elsewhere/SKILL.md":  "# Outside the skills directory\n",
		skillsDirectory + "/tidy/notes/SKILL.md": "# A nested file is not a skill\n",
	}))
	if len(problems) != 5 {
		t.Errorf("got %d problems, want 5: %q. Fix skillProblems.", len(problems), problems)
	}
	expectProblem(t, problems, `tidy/SKILL.md: the frontmatter name is "neat" and the directory is "tidy"`)
	expectProblem(t, problems, "quiet/SKILL.md: the frontmatter has no description")
	expectProblem(t, problems, "bare/SKILL.md:1: no frontmatter")
	expectProblem(t, problems, "empty/SKILL.md is missing")
	expectProblem(t, problems, "open/SKILL.md:1: no frontmatter")
}

func TestPlainScalarProblemsAreCaught(t *testing.T) {
	for _, value := range []string{"Use before tidying.", `"Rules: use before tidying."`, "'Issue #1: tidy'", ">", "See https://example.com/a#b first."} {
		expectClean(t, plainScalarProblems("tidy/SKILL.md", "name: tidy\ndescription: "+value+"\n  folded: text # kept"))
	}
	for _, value := range []string{"Rules: use before tidying.", "Use before:", "Fixes #1 and #2.", "[Use before tidying.", "`tidy` first.", "*Use before tidying."} {
		expectProblem(t, plainScalarProblems("tidy/SKILL.md", "name: tidy\ndescription: "+value), "tidy/SKILL.md: the value of description is not valid YAML without quotes")
	}
}

func TestReadmeSkillTableProblemsAreCaught(t *testing.T) {
	table := func(rows ...string) string {
		return "## Skills\n\n| Skill | Covers |\n|---|---|\n" + strings.Join(rows, "\n") + "\n\n## Hooks\n\n| Hook | Does |\n|---|---|\n| [`Start`](hooks.json) | Prints |\n"
	}
	tidy := "| [`tidy`](skills/tidy/SKILL.md) | Tidying |"
	neat := "| [`neat`](skills/neat/SKILL.md) | Neatness |"
	skills := []string{"neat", "tidy"}
	expectClean(t, readmeSkillProblems(table(tidy, neat), skills))
	expectProblem(t, readmeSkillProblems(table(tidy), skills), `has 0 rows for "neat"`)
	expectProblem(t, readmeSkillProblems(table(tidy, neat, tidy), skills), `has 2 rows for "tidy"`)
	expectProblem(t, readmeSkillProblems(table(tidy, neat), []string{"tidy"}), `has a row for "neat"`)
	expectProblem(t, readmeSkillProblems("# No table here\n", skills), "has no table")
}

func TestManifestProblemsAreCaught(t *testing.T) {
	plugin := `{"name": "tidy", "version": "1.2.3", "description": "Tidies.", "license": "Apache-2.0"}`
	market := `{"plugins": [{"name": "other", "description": "Else.", "license": "MIT"}, {"name": "tidy", "description": "Tidies.", "license": "Apache-2.0"}]}`
	expectClean(t, manifestProblems([]byte(plugin), []byte(market)))
	expectProblem(t, manifestProblems([]byte(strings.Replace(plugin, `"version": "1.2.3", `, "", 1)), []byte(market)), "has no version")
	expectProblem(t, manifestProblems([]byte(strings.Replace(plugin, "Tidies.", "Tidies more.", 1)), []byte(market)), `the description is "Tidies more."`)
	expectProblem(t, manifestProblems([]byte(strings.Replace(plugin, "Apache-2.0", "MIT", 1)), []byte(market)), `the license is "MIT"`)
	expectProblem(t, manifestProblems([]byte(strings.Replace(plugin, `"tidy"`, `"neat"`, 1)), []byte(market)), `has no entry named "neat"`)
	expectProblem(t, manifestProblems([]byte(`{"name": `), []byte(market)), "plugin.json:1:9: not valid JSON")
	expectProblem(t, manifestProblems([]byte(plugin), []byte(`[`)), "marketplace.json:1:1: not valid JSON")
	expectProblem(t, manifestProblems([]byte(strings.Replace(plugin, `"1.2.3"`, "2", 1)), []byte(market)), `plugin.json:1:29: type mismatch: the key "version" holds a JSON number`)
}

func TestChangelogProblemsAreCaught(t *testing.T) {
	plugin := []byte(`{"version": "1.2.0"}`)
	older := "## 1.1.0 (2026-01-01)\n\n- Tidies.\n"
	expectClean(t, changelogProblems(plugin, "# Changelog\n\n## 1.2.0 (2026-01-02)\n\n- Tidies more.\n\n"+older))
	expectProblem(t, changelogProblems(plugin, "# Changelog\n\n"+older), "CHANGELOG.md has no entry for version 1.2.0")
	expectProblem(t, changelogProblems(plugin, "## 1.2.0-rc.1 (2026-01-02)\n\n- Tidies more.\n"), "CHANGELOG.md has no entry for version 1.2.0")
	expectProblem(t, changelogProblems(plugin, "## 1.2.0 (2026-01-02)\n\n"+older), "CHANGELOG.md:1: the entry for version 1.2.0 holds no list item")
	expectProblem(t, changelogProblems([]byte(`{"version": `), older), "plugin.json:1:12: not valid JSON")
}

func TestCopyProblemsAreCaught(t *testing.T) {
	expectClean(t, copyProblems(fixtureRepository(t, map[string]string{
		"LICENSE":                    "License text.\n",
		"NOTICE":                     "Notice text.\n",
		pluginDirectory + "/LICENSE": "License text.\n",
		pluginDirectory + "/NOTICE":  "Notice text.\n",
	})))
	problems := copyProblems(fixtureRepository(t, map[string]string{
		"LICENSE":                    "License text.\n",
		"NOTICE":                     "Notice text.\n",
		pluginDirectory + "/LICENSE": "License text.\r\n",
	}))
	expectProblem(t, problems, pluginDirectory+"/LICENSE differs from LICENSE")
	expectProblem(t, problems, pluginDirectory+"/NOTICE is not in the repository")
	if len(problems) != 2 {
		t.Errorf("got %d problems, want 2: %q. Fix copyProblems so that it names only the file that is missing or differs.", len(problems), problems)
	}
}

func TestCopyProblemNamesTheUnreadableFile(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		"LICENSE":                    "License text.\n",
		"NOTICE":                     "Notice text.\n",
		pluginDirectory + "/LICENSE": "License text.\n",
		pluginDirectory + "/NOTICE":  "Notice text.\n",
	})
	locked := filepath.Join(repo.root, filepath.FromSlash(pluginDirectory), "NOTICE")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatalf("cannot lock the fixture %s: %v. Check that the temporary directory is writable.", locked, err)
	}
	if _, err := os.ReadFile(locked); err == nil {
		t.Skip("this user reads a file with no permissions, so the unreadable case did not run. Run the tests as a user other than root to cover it.")
	}
	problems := copyProblems(repo)
	if len(problems) != 1 {
		t.Errorf("got %d problems, want 1: %q. Fix copyProblems.", len(problems), problems)
	}
	expectProblem(t, problems, "cannot read "+pluginDirectory+"/NOTICE: ")
	expectProblem(t, problems, "permission denied")
}
