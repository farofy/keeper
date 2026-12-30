package test

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

const (
	hooksManifest        = pluginDirectory + "/hooks/hooks.json"
	sessionStartOutput   = pluginDirectory + "/hooks/session-start.json"
	sessionStartEvent    = "SessionStart"
	additionalContextCap = 10000
	shellOperators       = ";&|()<>"
	shellGlobCharacters  = "*?["
	sessionDirectory     = ""
	unknownDirectory     = "?"
)

var (
	pluginRootVariable = regexp.MustCompile(`\$(?:\{CLAUDE_PLUGIN_ROOT\}|CLAUDE_PLUGIN_ROOT\b)`)
	relativeFilePath   = regexp.MustCompile(`^(?:\./)?[A-Za-z0-9._-][A-Za-z0-9._ -]*(?:/[A-Za-z0-9._ -]+)+$`)
	plainFileName      = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._ -]*\.[A-Za-z0-9]+$`)
	fileExtension      = regexp.MustCompile(`\.[A-Za-z0-9]+$`)
)

type hooksFile struct {
	Hooks map[string][]struct {
		Hooks []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"hooks"`
	} `json:"hooks"`
}

type hookOutput struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

type printedOutput struct {
	event string
	file  string
}

func (r repository) hasDirectory(directory string) bool {
	return slices.ContainsFunc(r.files, func(name string) bool { return strings.HasPrefix(name, directory+"/") })
}

func shellCommands(command string) [][]string {
	var commands [][]string
	var words []string
	var word []rune
	inWord := false
	quote := rune(0)
	endWord := func() {
		if inWord {
			words = append(words, string(word))
		}
		word, inWord = nil, false
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 {
			commands = append(commands, words)
		}
		words = nil
	}
	runes := []rune(command)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		escapes := r == '\\' && i+1 < len(runes)
		switch {
		case quote == '\'' && r == '\'', quote == '"' && r == '"':
			quote = 0
		case quote == '"' && escapes && strings.ContainsRune("\"\\$`", runes[i+1]):
			i++
			word = append(word, runes[i])
		case quote != 0:
			word = append(word, r)
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case escapes:
			i++
			word, inWord = append(word, runes[i]), true
		case unicode.IsSpace(r):
			endWord()
		case strings.ContainsRune(shellOperators, r):
			endCommand()
		default:
			word, inWord = append(word, r), true
		}
	}
	endCommand()
	return commands
}

func pathUnderPluginRoot(word string) (string, bool) {
	at := pluginRootVariable.FindStringIndex(word)
	if at == nil {
		return "", false
	}
	return path.Clean(pluginDirectory + "/" + word[at[1]:]), true
}

func namesRelativeFile(words []string, i int) bool {
	return relativeFilePath.MatchString(words[i]) || (i > 0 && words[0] == "cat" && plainFileName.MatchString(words[i]))
}

func commandPathProblems(repo repository, event, command string) (problems []string, printed []printedOutput) {
	workingDirectory := sessionDirectory
	for _, words := range shellCommands(command) {
		changesDirectory := words[0] == "cd"
		if changesDirectory && len(words) == 1 {
			workingDirectory = unknownDirectory
		}
		for i, word := range words {
			if strings.ContainsAny(word, shellGlobCharacters) {
				continue
			}
			name, named := pathUnderPluginRoot(word)
			insidePlugin := workingDirectory != sessionDirectory && workingDirectory != unknownDirectory
			switch {
			case named:
			case insidePlugin && namesRelativeFile(words, i):
				name, named = path.Clean(workingDirectory+"/"+word), true
			case workingDirectory == sessionDirectory && relativeFilePath.MatchString(word) && (fileExtension.MatchString(word) || repo.has(path.Clean(pluginDirectory+"/"+word))):
				problems = append(problems, fmt.Sprintf("%s: the %s command names the relative path %q, which resolves against the directory the session runs in. Write ${CLAUDE_PLUGIN_ROOT}/%s for a file of the plugin, or ${CLAUDE_PROJECT_DIR}/%s for a file of the project.", hooksManifest, event, word, strings.TrimPrefix(word, "./"), strings.TrimPrefix(word, "./")))
			}
			if changesDirectory && i == 1 {
				workingDirectory = unknownDirectory
				if named {
					workingDirectory = name
				}
			}
			switch {
			case !named || name == pluginDirectory:
			case !strings.HasPrefix(name, pluginDirectory+"/"):
				problems = append(problems, fmt.Sprintf("%s: the %s command reaches %s, outside the plugin. An installed plugin holds only %s, so move the file into it and correct the path.", hooksManifest, event, name, pluginDirectory))
			case !repo.has(name) && !repo.hasDirectory(name):
				problems = append(problems, fmt.Sprintf("%s: the %s command names %s, which is not in the repository. Add the file, or correct the path in the command.", hooksManifest, event, name))
			case i > 0 && words[0] == "cat" && strings.HasSuffix(name, ".json") && repo.has(name):
				printed = append(printed, printedOutput{event: event, file: name})
			}
		}
	}
	return problems, printed
}

func hookOutputProblems(name string, data []byte, event string) (problems []string, context string, decoded bool) {
	var output hookOutput
	if err := json.Unmarshal(data, &output); err != nil {
		return []string{jsonFault(name, data, err)}, "", false
	}
	context = output.HookSpecificOutput.AdditionalContext
	if got := output.HookSpecificOutput.HookEventName; got != event {
		problems = append(problems, fmt.Sprintf("%s: hookSpecificOutput.hookEventName is %q and the file is printed for the event %q. Set it to %q.", name, got, event, event))
	}
	if strings.TrimSpace(context) == "" {
		problems = append(problems, fmt.Sprintf("%s: hookSpecificOutput.additionalContext is empty. Write the rules the hook adds to a session there.", name))
	}
	if length := utf8.RuneCountInString(context); length > additionalContextCap {
		problems = append(problems, fmt.Sprintf("%s: hookSpecificOutput.additionalContext is %d characters, and Claude Code keeps at most %d. Shorten it by %d characters.", name, length, additionalContextCap, length-additionalContextCap))
	}
	return problems, context, true
}

func hooksManifestProblems(repo repository) []string {
	data, err := repo.read(hooksManifest)
	if err != nil {
		return []string{readFault(hooksManifest, err)}
	}
	var manifest hooksFile
	if err := json.Unmarshal(data, &manifest); err != nil {
		return []string{jsonFault(hooksManifest, data, err)}
	}
	events := make([]string, 0, len(manifest.Hooks))
	for event := range manifest.Hooks {
		events = append(events, event)
	}
	sort.Strings(events)
	var problems []string
	var printed []printedOutput
	commandHooks := map[string]int{}
	for _, event := range events {
		for _, group := range manifest.Hooks[event] {
			for _, hook := range group.Hooks {
				if hook.Type != "command" || strings.TrimSpace(hook.Command) == "" {
					continue
				}
				commandHooks[event]++
				pathProblems, outputs := commandPathProblems(repo, event, hook.Command)
				problems = append(problems, pathProblems...)
				printed = append(printed, outputs...)
			}
		}
	}
	if commandHooks[sessionStartEvent] == 0 {
		problems = append(problems, fmt.Sprintf("%s registers no command hook under %s. Add one that prints %s, or the rules reach no session.", hooksManifest, sessionStartEvent, sessionStartOutput))
	}
	problems = append(problems, unprintedOutputProblems(repo, printed)...)
	return append(problems, printedOutputProblems(repo, printed)...)
}

func unprintedOutputProblems(repo repository, printed []printedOutput) []string {
	var problems []string
	for _, name := range repo.withSuffix(".json") {
		if name == hooksManifest || path.Dir(name) != path.Dir(hooksManifest) {
			continue
		}
		if !slices.ContainsFunc(printed, func(output printedOutput) bool { return output.file == name }) {
			problems = append(problems, fmt.Sprintf("%s: no command hook in %s prints this file with cat, so its text reaches no session and this check does not read it. Write the command as cat \"${CLAUDE_PLUGIN_ROOT}/hooks/%s\", or remove the file.", name, hooksManifest, path.Base(name)))
		}
	}
	return problems
}

func printedOutputProblems(repo repository, printed []printedOutput) []string {
	var problems []string
	contexts := map[string]string{}
	var files []string
	for _, output := range printed {
		data, err := repo.read(output.file)
		if err != nil {
			problems = append(problems, readFault(output.file, err))
			continue
		}
		outputProblems, context, decoded := hookOutputProblems(output.file, data, output.event)
		problems = append(problems, outputProblems...)
		if _, seen := contexts[output.file]; decoded && !seen {
			files = append(files, output.file)
			contexts[output.file] = context
		}
	}
	for _, file := range files[min(1, len(files)):] {
		if contexts[file] != contexts[files[0]] {
			problems = append(problems, fmt.Sprintf("%s and %s carry different additionalContext. Make the two strings equal, so that every event delivers the same rules.", files[0], file))
		}
	}
	return problems
}

func TestHooksManifestIsValid(t *testing.T) {
	reportAll(t, hooksManifestProblems(trackedRepository(t)))
}

func TestSessionStartOutputIsValid(t *testing.T) {
	repo := trackedRepository(t)
	problems, _, _ := hookOutputProblems(sessionStartOutput, []byte(mustRead(t, repo, sessionStartOutput)), sessionStartEvent)
	reportAll(t, problems)
}

func TestShellCommandsAreSplitIntoWords(t *testing.T) {
	cases := []struct {
		command string
		want    [][]string
	}{
		{`cat "${CLAUDE_PLUGIN_ROOT}/hooks/session start.json"`, [][]string{{"cat", "${CLAUDE_PLUGIN_ROOT}/hooks/session start.json"}}},
		{`cd "$CLAUDE_PLUGIN_ROOT/hooks"&& cat a.json; echo 'x y' ""`, [][]string{{"cd", "$CLAUDE_PLUGIN_ROOT/hooks"}, {"cat", "a.json"}, {"echo", "x y", ""}}},
		{`cat a\ b.json "c\"d" | sed 's/a/b/' > out.txt`, [][]string{{"cat", "a b.json", `c"d`}, {"sed", "s/a/b/"}, {"out.txt"}}},
		{`echo "$(cat hooks/a.json)"`, [][]string{{"echo", "$(cat hooks/a.json)"}}},
		{`  `, nil},
	}
	for _, c := range cases {
		got := shellCommands(c.command)
		if len(got) != len(c.want) {
			t.Errorf("%q split into %q, want %q. Fix shellCommands.", c.command, got, c.want)
			continue
		}
		for i := range got {
			if !slices.Equal(got[i], c.want[i]) {
				t.Errorf("%q split into %q, want %q. Fix shellCommands.", c.command, got, c.want)
			}
		}
	}
}

func hooksJSON(event, command string) string {
	encoded, _ := json.Marshal(command)
	return fmt.Sprintf(`{"hooks": {%q: [{"hooks": [{"type": "command", "command": %s}]}]}}`, event, encoded)
}

func outputJSON(event, context string) string {
	encoded, _ := json.Marshal(context)
	return fmt.Sprintf(`{"hookSpecificOutput": {"hookEventName": %q, "additionalContext": %s}}`, event, encoded)
}

func TestHookCommandPaths(t *testing.T) {
	output := outputJSON("SessionStart", "Write no comment.")
	cases := []struct {
		name    string
		command string
		files   map[string]string
		want    string
	}{
		{"the variable in braces", `cat "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.json"`, map[string]string{sessionStartOutput: output}, ""},
		{"the variable without braces", `cat "$CLAUDE_PLUGIN_ROOT/hooks/session-start.json"`, map[string]string{sessionStartOutput: output}, ""},
		{"a directory of the plugin", `cd "${CLAUDE_PLUGIN_ROOT}/hooks" && cat session-start.json`, map[string]string{sessionStartOutput: output}, ""},
		{"the plugin root alone", `ls "${CLAUDE_PLUGIN_ROOT}"`, nil, ""},
		{"a file name with a space", `cat "${CLAUDE_PLUGIN_ROOT}/hooks/session start.json"`, map[string]string{pluginDirectory + "/hooks/session start.json": output}, ""},
		{"a sed expression", `cat "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.json" | sed 's/a/b/'`, map[string]string{sessionStartOutput: output}, ""},
		{"a file of the project", `cat "${CLAUDE_PROJECT_DIR}/.claude/rules.md"`, nil, ""},
		{"a missing file after braces", `cat "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.json"`, nil, "names " + sessionStartOutput + ", which is not in the repository"},
		{"a missing file without braces", `cat $CLAUDE_PLUGIN_ROOT/hooks/session-start.json`, nil, "names " + sessionStartOutput + ", which is not in the repository"},
		{"a missing directory", `cd "${CLAUDE_PLUGIN_ROOT}/scripts" && ./run.sh`, nil, "names " + pluginDirectory + "/scripts, which is not in the repository"},
		{"a program in the directory the command moved to", `cd "${CLAUDE_PLUGIN_ROOT}/hooks" && ./run.sh`, map[string]string{pluginDirectory + "/hooks/run.sh": "true\n"}, ""},
		{"a missing program in the directory the command moved to", `cd "${CLAUDE_PLUGIN_ROOT}/hooks" && ./run.sh`, map[string]string{sessionStartOutput: output}, "names " + pluginDirectory + "/hooks/run.sh, which is not in the repository"},
		{"a missing file in the directory the command moved to", `cd "${CLAUDE_PLUGIN_ROOT}/hooks" && cat start.json`, map[string]string{sessionStartOutput: output}, "names " + pluginDirectory + "/hooks/start.json, which is not in the repository"},
		{"a relative path after a move out of the plugin", `cd /tmp && cat notes/a.json`, nil, ""},
		{"a missing file with a space", `cat "${CLAUDE_PLUGIN_ROOT}/hooks/session start.json"`, map[string]string{sessionStartOutput: output}, "names " + pluginDirectory + "/hooks/session start.json, which is not in the repository"},
		{"a path that leaves the plugin", `cat "${CLAUDE_PLUGIN_ROOT}/../../AGENTS.md"`, map[string]string{"AGENTS.md": "# Rules\n"}, "reaches AGENTS.md, outside the plugin"},
		{"a bare relative path to a missing file", `cat hooks/session-start.json`, nil, `names the relative path "hooks/session-start.json"`},
		{"a bare relative path to a file of the plugin", `cat ./hooks/session-start.json`, map[string]string{sessionStartOutput: output}, `names the relative path "./hooks/session-start.json"`},
		{"a bare relative directory of the plugin", `ls hooks/data`, map[string]string{pluginDirectory + "/hooks/data": "{}"}, `names the relative path "hooks/data"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{hooksManifest: hooksJSON("SessionStart", c.command)}
			for name, content := range c.files {
				files[name] = content
			}
			problems := hooksManifestProblems(fixtureRepository(t, files))
			if c.want == "" {
				expectClean(t, problems)
				return
			}
			expectProblem(t, problems, c.want)
		})
	}
}

func TestHooksManifestProblemsAreCaught(t *testing.T) {
	output := outputJSON("SessionStart", "Write no comment.")
	printing := `cat "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.json"`
	cases := []struct {
		name     string
		manifest string
		want     string
	}{
		{"an event with no group", `{"hooks": {"SessionStart": []}}`, "registers no command hook under SessionStart"},
		{"a group with no hook", `{"hooks": {"SessionStart": [{"hooks": []}]}}`, "registers no command hook under SessionStart"},
		{"a hook that is not a command", `{"hooks": {"SessionStart": [{"hooks": [{"type": "prompt", "prompt": "Say the rules."}]}]}}`, "registers no command hook under SessionStart"},
		{"a command hook with an empty command", `{"hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": " "}]}]}}`, "registers no command hook under SessionStart"},
		{"a command hook under another event only", hooksJSON("Stop", "true"), "registers no command hook under SessionStart"},
		{"no hooks key", `{}`, "registers no command hook under SessionStart"},
		{"broken syntax", "{\n  \"hooks\": {", "hooks.json:2:12: not valid JSON"},
		{"a list where an object is read", `{"hooks": []}`, `hooks.json:1:11: type mismatch: the key "hooks" holds a JSON array where the check reads an object`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectProblem(t, hooksManifestProblems(fixtureRepository(t, map[string]string{
				hooksManifest:      c.manifest,
				sessionStartOutput: output,
			})), c.want)
		})
	}
	expectClean(t, hooksManifestProblems(fixtureRepository(t, map[string]string{
		hooksManifest:      hooksJSON("SessionStart", printing),
		sessionStartOutput: output,
	})))
	expectProblem(t, hooksManifestProblems(fixtureRepository(t, map[string]string{
		"README.md": "# No hooks\n",
	})), hooksManifest+" is missing")
}

func TestEveryPrintedHookOutputIsChecked(t *testing.T) {
	subagentOutput := pluginDirectory + "/hooks/subagent-start.json"
	manifest := `{"hooks": {
		"SessionStart": [{"hooks": [{"type": "command", "command": "cat \"${CLAUDE_PLUGIN_ROOT}/hooks/session-start.json\""}]}],
		"SubagentStart": [{"hooks": [{"type": "command", "command": "cat \"$CLAUDE_PLUGIN_ROOT/hooks/subagent-start.json\""}]}]
	}}`
	rules := "Write no comment."
	problemsWith := func(session, subagent string) []string {
		return hooksManifestProblems(fixtureRepository(t, map[string]string{
			hooksManifest:      manifest,
			sessionStartOutput: session,
			subagentOutput:     subagent,
		}))
	}
	expectClean(t, problemsWith(outputJSON("SessionStart", rules), outputJSON("SubagentStart", rules)))
	expectClean(t, problemsWith(outputJSON("SessionStart", strings.Repeat("\u00e9", additionalContextCap)), outputJSON("SubagentStart", strings.Repeat("\u00e9", additionalContextCap))))
	expectProblem(t, problemsWith(outputJSON("SessionStart", rules), outputJSON("SessionStart", rules)), `subagent-start.json: hookSpecificOutput.hookEventName is "SessionStart" and the file is printed for the event "SubagentStart"`)
	expectProblem(t, problemsWith(outputJSON("SessionStart", rules), outputJSON("SubagentStart", "")), "subagent-start.json: hookSpecificOutput.additionalContext is empty")
	expectProblem(t, problemsWith(outputJSON("SessionStart", rules), `{"hookSpecificOutput": `), "subagent-start.json:1:23: not valid JSON")
	expectProblem(t, problemsWith(outputJSON("SessionStart", rules), outputJSON("SubagentStart", rules+" Write no docstring.")), "session-start.json and "+subagentOutput+" carry different additionalContext")
	moved := strings.Replace(manifest, `cat \"$CLAUDE_PLUGIN_ROOT/hooks/subagent-start.json\"`, `cd \"$CLAUDE_PLUGIN_ROOT/hooks\" && cat subagent-start.json`, 1)
	expectProblem(t, hooksManifestProblems(fixtureRepository(t, map[string]string{
		hooksManifest:      moved,
		sessionStartOutput: outputJSON("SessionStart", rules),
		subagentOutput:     outputJSON("Stop", rules),
	})), `subagent-start.json: hookSpecificOutput.hookEventName is "Stop"`)
	silent := strings.Replace(manifest, `cat \"${CLAUDE_PLUGIN_ROOT}/hooks/session-start.json\"`, `true`, 1)
	expectProblem(t, hooksManifestProblems(fixtureRepository(t, map[string]string{
		hooksManifest:      silent,
		sessionStartOutput: outputJSON("SessionStart", rules),
		subagentOutput:     outputJSON("SubagentStart", rules),
	})), sessionStartOutput+": no command hook in "+hooksManifest+" prints this file with cat")
	redirected := strings.Replace(manifest, `cat \"$CLAUDE_PLUGIN_ROOT/hooks/subagent-start.json\"`, `cat < \"$CLAUDE_PLUGIN_ROOT/hooks/subagent-start.json\"`, 1)
	expectProblem(t, hooksManifestProblems(fixtureRepository(t, map[string]string{
		hooksManifest:      redirected,
		sessionStartOutput: outputJSON("SessionStart", rules),
		subagentOutput:     outputJSON("Stop", "Other rules."),
	})), subagentOutput+": no command hook in "+hooksManifest+" prints this file with cat")
	long := strings.Repeat("a", additionalContextCap+1)
	expectProblem(t, problemsWith(outputJSON("SessionStart", long), outputJSON("SubagentStart", long)), "session-start.json: hookSpecificOutput.additionalContext is 10001 characters")
}

func TestHookOutputProblemsAreCaught(t *testing.T) {
	check := func(text string) []string {
		problems, _, _ := hookOutputProblems(sessionStartOutput, []byte(text), sessionStartEvent)
		return problems
	}
	expectClean(t, check(outputJSON("SessionStart", "Write no comment.")))
	expectProblem(t, check(outputJSON("Stop", "Write no comment.")), `hookEventName is "Stop"`)
	expectProblem(t, check(outputJSON("SessionStart", "  ")), "additionalContext is empty")
	expectProblem(t, check(`{"hookSpecificOutput": {"hookEventName": "SessionStart"}}`), "additionalContext is empty")
	expectProblem(t, check(`{}`), `hookEventName is ""`)
	expectProblem(t, check(`{"hookSpecificOutput": `), "session-start.json:1:23: not valid JSON")
	expectProblem(t, check(`{"hookSpecificOutput": {"additionalContext": 3}}`), `type mismatch: the key "hookSpecificOutput.additionalContext" holds a JSON number where the check reads a string`)
}
