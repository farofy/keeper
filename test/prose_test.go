package test

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"unicode"
)

type proseFinding struct {
	line   int
	column int
	what   string
}

type markFinding struct {
	offset int
	what   string
}

type proseDocument struct {
	runes             []rune
	original          []rune
	paragraphs        [][2]int
	unclosedFenceLine int
}

const (
	semicolonInProse = "a semicolon"
	vscodeDirectory  = ".vscode"
)

var (
	forbiddenEvenInQuotations = map[rune]string{
		'\u2014': "an em dash",
		'\u2013': "an en dash",
		'\u2015': "a horizontal bar",
		'\u2026': "a single-character ellipsis",
		'\u2018': "a curly quote",
		'\u2019': "a curly quote",
		'\u201c': "a curly quote",
		'\u201d': "a curly quote",
		'\u201e': "a curly quote",
		'\u201f': "a curly quote",
		'\u037e': "a Greek question mark, which looks like a semicolon,",
		'\uff1b': "a fullwidth semicolon",
	}
	proseKeysInJSON      = []string{"description", "additionalContext"}
	elementsThatHoldCode = []string{"code", "pre", "kbd", "samp", "script", "style"}

	blockquotePrefix      = regexp.MustCompile(`^(?: {0,3}> ?)+`)
	listItem              = regexp.MustCompile(`^( *)([-*+]|[0-9]{1,9}[.)])( +)\S`)
	headingOrTableRow     = regexp.MustCompile(`^ {0,3}(?:#{1,6}(?: |$)|\|)`)
	htmlComment           = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlTag               = regexp.MustCompile(`</?[A-Za-z][^<>]*>`)
	readerFacingAttribute = regexp.MustCompile(`\b(?:alt|title)="([^"]*)"`)
	htmlEntity            = regexp.MustCompile(`&(?:[A-Za-z][A-Za-z0-9]*|#[0-9]+|#[xX][0-9A-Fa-f]+);`)
	urlInProse            = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s<>)]*[^\s<>).,;:!?]`)
)

func blank(text string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		return ' '
	}, text)
}

func blankRunes(runes []rune, from, to int) {
	for i := from; i < to; i++ {
		if runes[i] != '\n' {
			runes[i] = ' '
		}
	}
}

func backtickRun(runes []rune, start int) int {
	width := 0
	for start+width < len(runes) && runes[start+width] == '`' {
		width++
	}
	return width
}

func closingBacktickRun(runes []rune, from, width int) int {
	for i := from; i < len(runes); {
		if runes[i] != '`' {
			i++
			continue
		}
		run := backtickRun(runes, i)
		if run == width {
			return i
		}
		i += run
	}
	return -1
}

func maskCodeSpans(paragraph string) string {
	runes := []rune(paragraph)
	for i := 0; i < len(runes); {
		if runes[i] != '`' {
			i++
			continue
		}
		width := backtickRun(runes, i)
		end := closingBacktickRun(runes, i+width, width)
		if end < 0 {
			return paragraph
		}
		blankRunes(runes, i, end+width)
		i = end + width
	}
	return string(runes)
}

func maskElementsThatHoldCode(text string) string {
	text = htmlComment.ReplaceAllStringFunc(text, blank)
	for _, name := range elementsThatHoldCode {
		element := regexp.MustCompile(`(?is)<` + name + `\b[^<>]*>.*?</` + name + `\s*>`)
		text = element.ReplaceAllStringFunc(text, blank)
	}
	return text
}

func maskHTMLTags(text string) string {
	return htmlTag.ReplaceAllStringFunc(text, func(tag string) string {
		masked := []rune(blank(tag))
		for _, match := range readerFacingAttribute.FindAllStringSubmatchIndex(tag, -1) {
			start := len([]rune(tag[:match[2]]))
			copy(masked[start:], []rune(tag[match[2]:match[3]]))
		}
		return string(masked)
	})
}

func maskLinkDestinations(text string) string {
	runes := []rune(text)
	for i := 0; i+1 < len(runes); i++ {
		if runes[i] != ']' || runes[i+1] != '(' {
			continue
		}
		depth := 1
		for j := i + 2; j < len(runes) && depth > 0; j++ {
			switch {
			case runes[j] == '(':
				depth++
			case runes[j] == ')':
				depth--
			}
			if depth == 0 || unicode.IsSpace(runes[j]) {
				blankRunes(runes, i+2, j)
				break
			}
		}
	}
	return string(runes)
}

func opensQuotation(original []rune, at int) bool {
	return (at == 0 || !isWordRune(original[at-1])) && at+1 < len(original) && !unicode.IsSpace(original[at+1])
}

func closesQuotation(original []rune, at int) bool {
	return at > 0 && !unicode.IsSpace(original[at-1]) && (at+1 == len(original) || !isWordRune(original[at+1]))
}

func maskQuotations(masked, original []rune) {
	var quotations [][2]int
	opened := -1
	for i, r := range masked {
		switch {
		case r != '"':
		case opened < 0 && opensQuotation(original, i):
			opened = i
		case opened >= 0 && closesQuotation(original, i):
			quotations = append(quotations, [2]int{opened, i + 1})
			opened = -1
		default:
			return
		}
	}
	if opened >= 0 {
		return
	}
	for _, quotation := range quotations {
		blankRunes(masked, quotation[0], quotation[1])
	}
}

func entityAsItsMark(entity string) string {
	decoded := []rune(html.UnescapeString(entity))
	if len(decoded) != 1 {
		return blank(entity)
	}
	if _, forbidden := forbiddenEvenInQuotations[decoded[0]]; !forbidden && decoded[0] != ';' {
		return blank(entity)
	}
	return string(decoded) + strings.Repeat(" ", len([]rune(entity))-1)
}

func paragraphMarks(codeMasked, original string) []markFinding {
	prose := maskHTMLTags(codeMasked)
	prose = htmlEntity.ReplaceAllStringFunc(prose, entityAsItsMark)
	prose = urlInProse.ReplaceAllStringFunc(maskLinkDestinations(prose), blank)
	runes := []rune(prose)
	var marks []markFinding
	for i, r := range runes {
		if what, forbidden := forbiddenEvenInQuotations[r]; forbidden {
			marks = append(marks, markFinding{offset: i, what: what})
		}
	}
	maskQuotations(runes, []rune(original))
	for i, r := range runes {
		if r == ';' {
			marks = append(marks, markFinding{offset: i, what: semicolonInProse})
		}
	}
	sort.SliceStable(marks, func(a, b int) bool { return marks[a].offset < marks[b].offset })
	return marks
}

func indentWidth(line string) int {
	width := 0
	for _, r := range line {
		switch r {
		case ' ':
			width++
		case '\t':
			width += 4 - width%4
		default:
			return width
		}
	}
	return width
}

func openingFence(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	for _, mark := range []string{"`", "~"} {
		run := len(trimmed) - len(strings.TrimLeft(trimmed, mark))
		if run < 3 {
			continue
		}
		if mark == "`" && strings.Contains(trimmed[run:], "`") {
			continue
		}
		return trimmed[:run]
	}
	return ""
}

func closesFence(line, fence string) bool {
	trimmed := strings.TrimSpace(line)
	return len(trimmed) >= len(fence) && strings.Trim(trimmed, fence[:1]) == ""
}

func readProseDocument(markdown string) proseDocument {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	document := proseDocument{original: []rune(strings.Join(lines, "\n"))}
	document.runes = slices.Clone(document.original)
	fence, fenceDepth := "", 0
	listOffset, previousDepth := 0, 0
	afterBreak, inIndentedCode, paragraphOpen, previousStandsAlone := true, false, false, false
	start := 0
	for i, line := range lines {
		end := start + len([]rune(line))
		prefix := blockquotePrefix.FindString(line)
		depth, inner := strings.Count(prefix, ">"), line[len(prefix):]
		if fence != "" && depth < fenceDepth {
			fence, document.unclosedFenceLine = "", 0
		}
		isFence, isIndentedCode, isBlank, standsAlone := false, false, strings.TrimSpace(inner) == "", false
		switch {
		case fence != "":
			isFence = true
			if closesFence(inner, fence) {
				fence, document.unclosedFenceLine = "", 0
			}
		case openingFence(inner) != "":
			isFence = true
			fence, fenceDepth, document.unclosedFenceLine = openingFence(inner), depth, i+1
		case isBlank:
			isIndentedCode = inIndentedCode
		case (afterBreak || inIndentedCode) && indentWidth(inner) >= listOffset+4:
			isIndentedCode = true
		default:
			item := listItem.FindStringSubmatch(inner)
			standsAlone = headingOrTableRow.MatchString(inner)
			switch {
			case item != nil:
				listOffset = len(item[1]) + len(item[2]) + min(len(item[3]), 4)
			case afterBreak && indentWidth(inner) < listOffset:
				listOffset = 0
			}
			if !paragraphOpen || item != nil || standsAlone || previousStandsAlone || depth != previousDepth {
				document.paragraphs = append(document.paragraphs, [2]int{start, end})
			}
			document.paragraphs[len(document.paragraphs)-1][1] = end
			previousStandsAlone, previousDepth = standsAlone, depth
		}
		if isFence || (isIndentedCode && !isBlank) {
			blankRunes(document.runes, start, end)
		}
		paragraphOpen = !isFence && !isIndentedCode && !isBlank
		inIndentedCode = isIndentedCode
		afterBreak = isBlank || isFence || standsAlone
		start = end + 1
	}
	return document
}

func (d proseDocument) position(offset int) (line, column int) {
	line, column = 1, 1
	for _, r := range d.original[:offset] {
		column++
		if r == '\n' {
			line, column = line+1, 1
		}
	}
	return line, column
}

func readDocumentWithoutCode(markdown string) proseDocument {
	document := readProseDocument(markdown)
	for _, paragraph := range document.paragraphs {
		from, to := paragraph[0], paragraph[1]
		copy(document.runes[from:to], []rune(maskCodeSpans(string(document.runes[from:to]))))
	}
	copy(document.runes, []rune(maskElementsThatHoldCode(string(document.runes))))
	return document
}

func markdownFindings(markdown string) (findings []proseFinding, unclosedFenceLine int) {
	document := readDocumentWithoutCode(markdown)
	for _, paragraph := range document.paragraphs {
		from, to := paragraph[0], paragraph[1]
		for _, mark := range paragraphMarks(string(document.runes[from:to]), string(document.original[from:to])) {
			line, column := document.position(from + mark.offset)
			findings = append(findings, proseFinding{line: line, column: column, what: mark.what})
		}
	}
	return findings, document.unclosedFenceLine
}

func proseProblem(location string, finding proseFinding) string {
	return fmt.Sprintf("%s:%d:%d: %s in prose. Rewrite the sentence with ASCII punctuation and without a semicolon. If the text is code or names the character itself, put it in backticks.", location, finding.line, finding.column, finding.what)
}

func insideVSCodeDirectory(name string) bool {
	return slices.Contains(strings.Split(name, "/"), vscodeDirectory)
}

func jsonProseProblems(name string, data []byte) []string {
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		if insideVSCodeDirectory(name) {
			return nil
		}
		return []string{jsonFault(name, data, err)}
	}
	var problems []string
	var visit func(location string, value any)
	visit = func(location string, value any) {
		switch value := value.(type) {
		case map[string]any:
			keys := make([]string, 0, len(value))
			for key := range value {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				text, isText := value[key].(string)
				if !isText || !slices.Contains(proseKeysInJSON, key) {
					visit(location+"."+key, value[key])
					continue
				}
				findings, _ := markdownFindings(text)
				for _, finding := range findings {
					problems = append(problems, fmt.Sprintf("%s: %s, line %d, character %d of the string: %s in prose. Rewrite the sentence with ASCII punctuation and without a semicolon.", name, strings.TrimPrefix(location+"."+key, "."), finding.line, finding.column, finding.what))
				}
			}
		case []any:
			for i, item := range value {
				visit(fmt.Sprintf("%s[%d]", location, i), item)
			}
		}
	}
	visit("", document)
	return problems
}

func proseProblems(repo repository) []string {
	var problems []string
	for _, name := range repo.withSuffix(".md") {
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		findings, unclosedFenceLine := markdownFindings(string(data))
		for _, finding := range findings {
			problems = append(problems, proseProblem(name, finding))
		}
		if unclosedFenceLine > 0 {
			problems = append(problems, fmt.Sprintf("%s:%d: this code fence never closes, so the check cannot read the rest of the file. Close the fence with the same marker.", name, unclosedFenceLine))
		}
	}
	for _, name := range repo.withSuffix(".json") {
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, readFault(name, err))
			continue
		}
		problems = append(problems, jsonProseProblems(name, data)...)
	}
	return problems
}

func TestProseUsesPlainPunctuation(t *testing.T) {
	reportAll(t, proseProblems(trackedRepository(t)))
}

func foundMarks(markdown string) []string {
	findings, _ := markdownFindings(markdown)
	var found []string
	for _, finding := range findings {
		found = append(found, fmt.Sprintf("%d:%d %s", finding.line, finding.column, finding.what))
	}
	return found
}

type proseCase struct {
	name string
	text string
	want []string
}

func runProseCases(t *testing.T, cases []proseCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := foundMarks(c.text); !slices.Equal(got, c.want) {
				t.Errorf("%q gave %q, want %q. Fix the masks so that they hide code, quotations, markup and URLs and nothing else.", c.text, got, c.want)
			}
		})
	}
}

func TestProsePunctuationOnOneLine(t *testing.T) {
	runProseCases(t, []proseCase{
		{"a plain sentence", "The skill's rules apply: one, two and three.", nil},
		{"a semicolon between clauses", "The skill loads; the hook prints.", []string{"1:16 a semicolon"}},
		{"an em dash", "The skill \u2014 as planned.", []string{"1:11 an em dash"}},
		{"an en dash", "Pages 1\u20132.", []string{"1:8 an en dash"}},
		{"an ellipsis character", "It loads\u2026", []string{"1:9 a single-character ellipsis"}},
		{"curly quotes", "A \u201cquoted\u201d word and it\u2019s here.", []string{"1:3 a curly quote", "1:10 a curly quote", "1:23 a curly quote"}},
		{"a semicolon in a code span", "Run `a; b` first.", nil},
		{"a semicolon in a code span with two backticks", "Run ``a ` ; b`` first.", nil},
		{"a semicolon in a quotation", `The hook printed "failed; retry" once.`, nil},
		{"a semicolon in a table cell of code", "| `;` | banned |", nil},
		{"a semicolon in a table cell of prose", "| one; two | banned |", []string{"1:6 a semicolon"}},
		{"a semicolon in a style attribute", `<span style="color: red; width: 1px">text</span>`, nil},
		{"a semicolon in a single-quoted attribute", `<span style='color: red; width: 1px'>text</span>`, nil},
		{"a semicolon in the text an image shows", `<img width="360" alt="A king; a key" src="logo.png">`, []string{"1:29 a semicolon"}},
		{"a semicolon between two tags", "<b>one</b>; <b>two</b>", []string{"1:11 a semicolon"}},
		{"entities", "Fish &amp; chips &#169; &#xA9; &lt;tag&gt;.", nil},
		{"an em dash written as an entity", "The skill &mdash; as planned.", []string{"1:11 an em dash"}},
		{"an em dash written as a numbered entity", "One &#8212; two &#x2014; three.", []string{"1:5 an em dash", "1:17 an em dash"}},
		{"a curly quote written as an entity", "It&rsquo;s here.", []string{"1:3 a curly quote"}},
		{"a semicolon written as an entity", "One clause&semi; another&#59; a third.", []string{"1:11 a semicolon", "1:25 a semicolon"}},
		{"a semicolon written as an entity in a quotation", `The hook printed "failed&#59; retry" once.`, nil},
		{"a semicolon inside a URL", "See https://example.com/a;b for it.", nil},
		{"a semicolon right after a URL", "See https://example.com/a; then stop.", []string{"1:26 a semicolon"}},
		{"a semicolon in a link destination", "[the page](docs/a;b.md) holds it.", nil},
		{"a semicolon in a link text", "[one; two](docs/a.md) holds it.", []string{"1:5 a semicolon"}},
	})
}

func TestProseMarksPairAcrossAParagraph(t *testing.T) {
	runProseCases(t, []proseCase{
		{"a semicolon after a quotation that wraps", "No \"as we\ndiscussed\"; so \"you asked for\" stays.", []string{"2:11 a semicolon"}},
		{"a semicolon inside a quotation that wraps", "No \"as we; and\ndiscussed\" stays.", nil},
		{"quotations that wrap inside a list item", "- Nothing quotes the chat. No \"as we\n  agreed\", no \"you said so\", no pasted text.", nil},
		{"inch marks around a semicolon", `A 5" disk; a 3" disk.`, []string{"1:10 a semicolon"}},
		{"a quotation that never closes", `She said "wait; stop and left.`, []string{"1:15 a semicolon"}},
		{"a quotation that closes twice", `She said "wait" now"; then left.`, []string{"1:21 a semicolon"}},
		{"a quotation that ends with code", "She typed \"run `x`\"; then left.", []string{"1:20 a semicolon"}},
		{"a semicolon inside a code span that wraps", "Run `git add\n-A; git status` first.", nil},
		{"a semicolon after a code span that wraps", "Run `git\nstatus`; then stop.", []string{"2:8 a semicolon"}},
		{"a semicolon after a backtick that never closes", "A lone ` here; and more.", []string{"1:14 a semicolon"}},
		{"a code span beside a backtick that never closes", "Run `a; b` and a lone ` mark.", []string{"1:7 a semicolon"}},
		{"an open quotation in the paragraph before", "An open \" mark.\n\nNext `a; b` and \"c; d\" pass.", nil},
		{"an open quotation in the list item before", "- one \"open\n- two\" closes; here", []string{"2:14 a semicolon"}},
		{"an open quotation in the table row before", "| a \"b | c |\n| d\" ; e | f |", []string{"2:6 a semicolon"}},
		{"an open backtick in the line above a heading", "Open ` here\n# Run `a; b` now", nil},
	})
}

func TestProseForbidsRunesEvenInQuotations(t *testing.T) {
	runProseCases(t, []proseCase{
		{"an em dash in a quotation", "The \"fast \u2014 safe\" path.", []string{"1:11 an em dash"}},
		{"a curly quote in a quotation", "The \"it\u2019s fine\" line.", []string{"1:8 a curly quote"}},
		{"an ASCII semicolon in a quotation", `The "fast; safe" path.`, nil},
		{"an em dash in a code span", "The `\u2014` character.", nil},
		{"a low double quote", "A \u201equoted word.", []string{"1:3 a curly quote"}},
		{"a reversed double quote", "A \u201fquoted word.", []string{"1:3 a curly quote"}},
		{"a Greek question mark", "One clause\u037e another.", []string{"1:11 a Greek question mark, which looks like a semicolon,"}},
		{"a fullwidth semicolon", "One clause\uff1b another.", []string{"1:11 a fullwidth semicolon"}},
		{"a horizontal bar", "One clause \u2015 another.", []string{"1:12 a horizontal bar"}},
		{"a fullwidth semicolon in a quotation", "The \"one\uff1b two\" line.", []string{"1:9 a fullwidth semicolon"}},
	})
}

func TestProseSkipsCodeBlocksAndMarkup(t *testing.T) {
	runProseCases(t, []proseCase{
		{"a fence inside a blockquote", "> ```sh\n> a; b\n> ```\n> After; here.", []string{"4:8 a semicolon"}},
		{"a fence that ends with its blockquote", "> ```sh\n> a; b\nAfter; here.", []string{"3:6 a semicolon"}},
		{"a fence inside a nested blockquote", "> > ~~~\n> > a; b\n> > ~~~\n> Back; here.", []string{"4:7 a semicolon"}},
		{"an indented block after a blank line", "Text.\n\n    a; b\n    c; d\n\n    e; f\nAfter; here.", []string{"7:6 a semicolon"}},
		{"an indented block after a tab", "Text.\n\n\ta; b\n", nil},
		{"an indented block at the top of a file", "    a; b\n\nText.", nil},
		{"an indented line that continues a paragraph", "Text\n    more; text.", []string{"2:9 a semicolon"}},
		{"a paragraph that continues a list item", "1. Step one.\n\n   Still the step; prose.", []string{"3:18 a semicolon"}},
		{"an indented block inside a list item", "- item\n\n      code; here\n", nil},
		{"an indented block after a list ends", "- item\n\nText.\n\n    code; here\n", nil},
		{"an HTML comment", "Before <!-- a; b --> after.", nil},
		{"an HTML comment over several paragraphs", "<!--\na; b\n\nc; d\n-->\nAfter; here.", []string{"6:6 a semicolon"}},
		{"an HTML comment that never closes", "Before <!-- a; b", []string{"1:14 a semicolon"}},
		{"a code element", "Press <code>a; b</code> now.", nil},
		{"a code element with an attribute", "Press <code class=\"sh\">a; b</code> now.", nil},
		{"a preformatted element over several lines", "<pre>\na; b\n\nc; d\n</pre>\n", nil},
		{"a keyboard element", "Press <kbd>;</kbd> now.", nil},
		{"an emphasis element", "Press <em>a; b</em> now.", []string{"1:12 a semicolon"}},
		{"a link destination with parentheses", "[the page](https://example.com/a_(b);c) holds it.", nil},
		{"a link destination with a title", "[the page](docs/a;b.md \"The; title\") holds it.", nil},
		{"a semicolon after a link destination with parentheses", "[the page](https://example.com/a_(b)); then stop.", []string{"1:38 a semicolon"}},
	})
}

func TestProseFindingNamesLineAndColumn(t *testing.T) {
	markdown := "# Title\n\nFine `a;b` text.\nCaf\u00e9 `x` one; two.\n"
	findings, _ := markdownFindings(markdown)
	want := []proseFinding{{line: 4, column: 13, what: "a semicolon"}}
	if !slices.Equal(findings, want) {
		t.Errorf("got %+v, want %+v. Fix the masks so that each keeps the number of characters, or the column drifts.", findings, want)
	}
}

func TestProseSkipsFencedCode(t *testing.T) {
	markdown := strings.Join([]string{
		"Before.",
		"```go",
		"a := 1; b := 2",
		"```",
		"1. A step:",
		"   ~~~~",
		"   x; y",
		"   ~~~",
		"   z; w",
		"   ~~~~",
		"After; here.",
		"A span ```c; d``` on one line.",
		"```e; f``` opens a line and is a span.",
	}, "\n")
	want := []proseFinding{{line: 11, column: 6, what: "a semicolon"}}
	got, unclosedFenceLine := markdownFindings(markdown)
	if !slices.Equal(got, want) || unclosedFenceLine != 0 {
		t.Errorf("got %+v and an open fence on line %d, want %+v and no open fence. Fix openingFence and closesFence so that only fenced code is skipped.", got, unclosedFenceLine, want)
	}
}

func TestProseReportsFenceThatNeverCloses(t *testing.T) {
	if _, unclosedFenceLine := markdownFindings("Text.\n```\ncode; code\n"); unclosedFenceLine != 2 {
		t.Errorf("got line %d for the open fence, want 2. Fix markdownFindings so that an open fence cannot hide the rest of a file.", unclosedFenceLine)
	}
	repo := fixtureRepository(t, map[string]string{"docs/guide.md": "Text.\n\n~~~\ncode\n"})
	expectProblem(t, proseProblems(repo), "docs/guide.md:3: this code fence never closes")
}

func TestProseInJSONStrings(t *testing.T) {
	document := `{
		"description": "One; two.",
		"command": "a; b",
		"plugins": [{"description": "Fine."}, {"description": "A \u2014 B."}],
		"hookSpecificOutput": {"additionalContext": "Read \u201cthis\u201d."}
	}`
	problems := jsonProseProblems("manifest.json", []byte(document))
	if len(problems) != 4 {
		t.Errorf("got %d problems, want 4: %q. Fix jsonProseProblems so that it reads every key in proseKeysInJSON and no other.", len(problems), problems)
	}
	expectProblem(t, problems, "manifest.json: description, line 1, character 4 of the string: a semicolon")
	expectProblem(t, problems, "manifest.json: plugins[1].description, line 1, character 3 of the string: an em dash")
	expectProblem(t, problems, "manifest.json: hookSpecificOutput.additionalContext, line 1, character 6 of the string: a curly quote")
	expectProblem(t, jsonProseProblems("broken.json", []byte(`{"description": `)), "broken.json:1:16: not valid JSON")
}

func TestProseCheckSkipsEditorSettingsWithComments(t *testing.T) {
	commented := "{\n  // a note; with a semicolon\n  \"description\": \"One; two.\"\n}\n"
	problems := proseProblems(fixtureRepository(t, map[string]string{
		".vscode/settings.json":        commented,
		"tools/.vscode/launch.json":    commented,
		".vscode/extensions.json":      `{"description": "Three; four."}`,
		"config/settings.json":         commented,
		"notvscode/.vscodex/a.json":    commented,
		"docs/.vscode-notes/list.json": `{"description": "Fine."}`,
	}))
	if len(problems) != 3 {
		t.Errorf("got %d problems, want 3: %q. Fix jsonProseProblems so that only a file under %s may fail to parse.", len(problems), problems, vscodeDirectory)
	}
	expectProblem(t, problems, ".vscode/extensions.json: description, line 1, character 6 of the string: a semicolon")
	expectProblem(t, problems, "config/settings.json:2:3: not valid JSON")
	expectProblem(t, problems, "notvscode/.vscodex/a.json:2:3: not valid JSON")
}

func TestProseCheckReadsMarkdownAndJSONOnly(t *testing.T) {
	repo := fixtureRepository(t, map[string]string{
		"LICENSE":              "Copied text; kept as the upstream project wrote it.\n",
		"README.md":            "# Fixture\n\nPlain text.\n",
		"docs/guide.md":        "# Guide\n\nOne clause; another clause.\n",
		"plugin/manifest.json": `{"description": "Rules \u2013 all of them."}`,
		"script.go":            "package main\n\nfunc main() { a := 1; _ = a }\n",
	})
	problems := proseProblems(repo)
	if len(problems) != 2 {
		t.Errorf("got %d problems, want 2: %q. Fix proseProblems so that it reads tracked .md and .json files only.", len(problems), problems)
	}
	expectProblem(t, problems, "docs/guide.md:3:11: a semicolon")
	expectProblem(t, problems, "plugin/manifest.json: description, line 1, character 7 of the string: an en dash")
}
