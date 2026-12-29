package test

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

type linkFinding struct {
	line   int
	target string
}

var (
	htmlLinkAttribute = regexp.MustCompile(`\b(?:src|href)="([^"]*)"`)
	urlScheme         = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9+.-]*:|//)`)
	lineSuffix        = regexp.MustCompile(`:[0-9]+(?::[0-9]+)?$`)
	linkDefinition    = regexp.MustCompile(`(?m)^ {0,3}\[[^\]\n^][^\]\n]*\]:[ \t]*<?([^\s<>]+)>?(?:[ \t]+(?:"[^"\n]*"|'[^'\n]*'|\([^()\n]*\)))?[ \t]*$`)
)

func linkTargets(markdown string) []linkFinding {
	document := readDocumentWithoutCode(markdown)
	runes := document.runes
	var links []linkFinding
	for i := 0; i+1 < len(runes); i++ {
		if runes[i] != ']' || runes[i+1] != '(' {
			continue
		}
		depth, end := 1, -1
		for j := i + 2; j < len(runes) && end < 0; j++ {
			switch {
			case runes[j] == '(':
				depth++
			case runes[j] == ')':
				depth--
			}
			if depth == 0 || unicode.IsSpace(runes[j]) {
				end = j
			}
		}
		if end < 0 {
			continue
		}
		line, _ := document.position(i)
		links = append(links, linkFinding{line: line, target: string(runes[i+2 : end])})
	}
	text := string(runes)
	for _, pattern := range []*regexp.Regexp{htmlLinkAttribute, linkDefinition} {
		for _, match := range pattern.FindAllStringSubmatchIndex(text, -1) {
			line, _ := document.position(len([]rune(text[:match[2]])))
			links = append(links, linkFinding{line: line, target: text[match[2]:match[3]]})
		}
	}
	return links
}

func pathALinkNames(from, target string) (string, bool) {
	if target == "" || strings.HasPrefix(target, "#") || urlScheme.MatchString(target) || strings.ContainsAny(target, "<>") {
		return "", false
	}
	target, _, _ = strings.Cut(target, "#")
	target, _, _ = strings.Cut(target, "?")
	target = lineSuffix.ReplaceAllString(target, "")
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	if rooted, fromRoot := strings.CutPrefix(target, "/"); fromRoot {
		return path.Clean(rooted), true
	}
	return path.Clean(path.Join(path.Dir(from), target)), true
}

func linkProblems(repo repository) []string {
	var problems []string
	for _, name := range repo.withSuffix(".md") {
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		for _, link := range linkTargets(string(data)) {
			named, checked := pathALinkNames(name, link.target)
			if !checked || named == "." || repo.has(named) || repo.hasDirectory(named) {
				continue
			}
			problems = append(problems, fmt.Sprintf("%s:%d: the link to %q names %s, which is not in the repository. Correct the path, or add the file it points to.", name, link.line, link.target, named))
		}
	}
	return problems
}

func TestRelativeLinksReachTrackedFiles(t *testing.T) {
	reportAll(t, linkProblems(trackedRepository(t)))
}

func TestPathALinkNames(t *testing.T) {
	cases := []struct {
		from    string
		target  string
		want    string
		checked bool
	}{
		{"README.md", "LICENSE", "LICENSE", true},
		{"README.md", "./docs/guide.md#install", "docs/guide.md", true},
		{"docs/guide.md", "../LICENSE", "LICENSE", true},
		{"docs/guide.md", "images/logo.png", "docs/images/logo.png", true},
		{"docs/guide.md", "/plugins/keeper/", "plugins/keeper", true},
		{"docs/guide.md", "../../outside.md", "../outside.md", true},
		{"README.md", "test/prose_test.go:12", "test/prose_test.go", true},
		{"README.md", "test/prose_test.go:12:4", "test/prose_test.go", true},
		{"README.md", "docs/guide.md?plain=1#L3", "docs/guide.md", true},
		{"README.md", "docs/a%20guide.md", "docs/a guide.md", true},
		{"README.md", "#install", "", false},
		{"README.md", "", "", false},
		{"README.md", "https://example.com/docs/guide.md", "", false},
		{"README.md", "mailto:dev@example.com", "", false},
		{"README.md", "//example.com/logo.png", "", false},
		{"README.md", "docs/<issue key>.md", "", false},
	}
	for _, c := range cases {
		got, checked := pathALinkNames(c.from, c.target)
		if got != c.want || checked != c.checked {
			t.Errorf("the link %q in %s resolved to %q, checked %t, want %q, %t. Fix pathALinkNames.", c.target, c.from, got, checked, c.want, c.checked)
		}
	}
}

func TestLinkProblemsAreCaught(t *testing.T) {
	guide := strings.Join([]string{
		"# Guide",
		"",
		"See [the license](../LICENSE), [the plugin](../plugins/keeper/) and [this part](#guide).",
		"Read [the site](https://example.com/missing.md) or write to [us](mailto:dev@example.com).",
		"A template: [<issue key>](https://example.com/browse/<issue key>) and [key](issues/<issue key>.md).",
		"Code is not a link: `[gone](gone-in-span.md)`.",
		"",
		"```",
		"[gone](gone-in-fence.md)",
		"```",
		"",
		"    [gone](gone-in-indented-block.md)",
		"",
		"<img alt=\"A logo\" src=\"images/logo.png\"> and <img src=\"images/gone.png\">",
		"![a diagram](images/gone-diagram.png) and [a line](guide.md:3) and [a part](other.md#top).",
		"[a wrapped",
		"link](gone-wrapped.md) and [parentheses](notes_(old).md) and [a title](gone-titled.md \"Title\").",
		"<a href=\"/docs/gone-rooted.md\">rooted</a> and [outside](../../outside.md).",
		"See [the notes][notes], [the license][license] and a footnote[^1].",
		"",
		"[notes]: gone-reference.md",
		"[license]: ../LICENSE \"The license\"",
		"[^1]: gone-footnote.md is the text of a footnote.",
		"",
		"[MAIN]: gone-word is the target branch, in a line that only opens like a definition.",
		"",
		"[key]: <issue key>",
		"",
		"[steps]: <gone-in-brackets.md> 'The steps'",
		"",
		"```",
		"[fenced]: gone-definition-in-fence.md",
		"```",
	}, "\n")
	problems := linkProblems(fixtureRepository(t, map[string]string{
		"LICENSE":                  "License text.\n",
		"plugins/keeper/README.md": "# Plugin\n",
		"docs/guide.md":            guide,
		"docs/other.md":            "# Other\n\n[back](guide.md)\n",
		"docs/images/logo.png":     "PNG",
		"docs/notes_(old).md":      "# Notes\n",
		"docs/gone-in-span.txt":    "Not Markdown, so [gone](nowhere.md) is not read.\n",
	}))
	want := []string{
		`docs/guide.md:14: the link to "images/gone.png" names docs/images/gone.png`,
		`docs/guide.md:15: the link to "images/gone-diagram.png" names docs/images/gone-diagram.png`,
		`docs/guide.md:17: the link to "gone-wrapped.md" names docs/gone-wrapped.md`,
		`docs/guide.md:17: the link to "gone-titled.md" names docs/gone-titled.md`,
		`docs/guide.md:18: the link to "/docs/gone-rooted.md" names docs/gone-rooted.md`,
		`docs/guide.md:18: the link to "../../outside.md" names ../outside.md`,
		`docs/guide.md:21: the link to "gone-reference.md" names docs/gone-reference.md`,
		`docs/guide.md:29: the link to "gone-in-brackets.md" names docs/gone-in-brackets.md`,
	}
	if len(problems) != len(want) {
		t.Errorf("got %d problems, want %d: %q. Fix linkTargets so that it reads links in prose only, and pathALinkNames so that it skips what is not a path in the repository.", len(problems), len(want), problems)
	}
	for _, fragment := range want {
		expectProblem(t, problems, fragment)
	}
}
