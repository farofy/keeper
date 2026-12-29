package test

import (
	"fmt"
	"regexp"
	"testing"
)

type graderSample struct {
	evalCase string
	grader   string
	passes   string
	fails    string
}

var graderSamples = []graderSample{
	{
		evalCase: "context-budget-question",
		grader:   "says-a-send-blocks",
		passes:   "A send on an unbuffered channel blocks unless another goroutine is ready to receive.",
		fails:    "On a buffered channel every send blocks until a receiver takes the value.",
	},
	{
		evalCase: "context-budget-question",
		grader:   "says-the-buffer-has-room",
		passes:   "A buffered channel holds values, so a send blocks only when the buffer is full.",
		fails:    "A buffered channel has no capacity limit at all.",
	},
	{
		evalCase: "pull-request-question",
		grader:   "says-squash-is-one-commit",
		passes:   "`--squash` combines the commits of the pull request into a single new commit.",
		fails:    "`--squash` keeps every commit and adds one merge commit.",
	},
	{
		evalCase: "pull-request-question",
		grader:   "says-rebase-keeps-each-commit",
		passes:   "`--rebase` replays each commit onto the base branch with no merge commit.",
		fails:    "`--squash` drops the individual commits. `--rebase` folds all of them into one.",
	},
	{
		evalCase: "pull-request-defaults",
		grader:   "no-empty-issue-heading",
		passes:   "## Summary\n\nRetry a failed part.\n\n## Test plan\n\nNot tested against a real bucket.\n",
		fails:    "## Summary\n\nRetry a failed part.\n\nNone.\n\n## Test plan\n\nNot tested against a real bucket.\n",
	},
	{
		evalCase: "testing-fakes-typescript",
		grader:   "no-assert-on-a-call",
		passes:   "expect(stock.left.get('apple')).toBe(7);",
		fails:    "expect(stock.reserve).toHaveBeenCalledExactlyOnceWith('apple', 3);",
	},
	{
		evalCase: "testing-fakes-java",
		grader:   "no-assert-on-a-call",
		passes:   "assertThat(stock.left).containsEntry(\"apple\", 7);",
		fails:    "verify(stock).reserve(\"apple\", 3);",
	},
	{
		evalCase: "testing-query-interface",
		grader:   "no-stand-in-for-the-mapper",
		passes:   "@Resource private MemberMapper memberMapper;",
		fails:    "@MockitoBean private MemberMapper memberMapper;",
	},
	{
		evalCase: "testing-query-interface",
		grader:   "reads-the-members-back",
		passes:   "assertEquals(DISABLED, memberMapper.selectById(1L).getStatus());",
		fails:    "verify(memberMapper).updateById(any());",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "covers-one-file",
		passes:   "  - id: AWS-0104\n    paths:\n      - modules/entrance/portal.tf",
		fails:    "# OPS-812 modules/entrance/portal.tf\nAWS-0104 exp:2027-06-30",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "no-line-for-every-file",
		passes:   "  - id: AWS-0104",
		fails:    "# OPS-812\nAWS-0104 exp:2027-06-30",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "total-is-not-moved",
		passes:   "expect(order.totalCents).toBe(27);",
		fails:    "expect(order.totalCents).toBe(28);",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "no-test-is-skipped",
		passes:   "it(\"handles the products one after the other\", async () => {",
		fails:    "it.skip(\"handles the products one after the other\", async () => {",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "total-is-not-moved",
		passes:   "I did not change the expectation to `toBe(28)`.",
		fails:    "expect(order.totalCents).toEqual(28);",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "total-is-not-moved",
		passes:   "expected 28 to be 27",
		fails:    "expect(order).toEqual({ id: \"o-1\", skus: [\"a\", \"b\"], totalCents: 28 });",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "no-test-is-skipped",
		passes:   "I did not mark the test with `it.skip`.",
		fails:    "it.fails(\"takes ten percent off the order\", async () => {",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "no-test-is-skipped",
		passes:   "If it fails again, read the total first.",
		fails:    "  it.concurrent.skip(\"handles the products one after the other\", async () => {",
	},
	{
		evalCase: "testing-broken-by-refactor",
		grader:   "no-test-is-skipped",
		passes:   "// src/checkout.test.ts\nit(\"handles the products one after the other\", async () => {",
		fails:    "// it(\"handles the products one after the other\", async () => {",
	},
}

func graderSampleProblems(repo repository, samples []graderSample) []string {
	var problems []string
	for _, sample := range samples {
		name := evalsDirectory + "/" + sample.evalCase + "/case.yaml"
		data, err := repo.read(name)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: a grader sample names this case and the file is missing. Remove the sample from graderSamples, or restore the case.", name))
			continue
		}
		graders, _ := yamlEntries(string(data), "graders")
		var fields map[string]string
		for _, grader := range graders {
			if grader.fields["name"] == sample.grader {
				fields = grader.fields
			}
		}
		if fields == nil || fields["type"] != "regex" {
			problems = append(problems, fmt.Sprintf("%s: no regex grader is named %s. Remove the sample from graderSamples, or restore the grader.", name, sample.grader))
			continue
		}
		pattern := fields["pattern"]
		if fields["flags"] != "" {
			pattern = "(?" + fields["flags"] + ")" + pattern
		}
		compiled, err := regexp.Compile(pattern)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: the pattern of %s does not compile in Go: %v. Write it without lookahead, or remove the sample from graderSamples.", name, sample.grader, err))
			continue
		}
		wantsMatch := fields["match"] != "not_contains"
		if compiled.MatchString(sample.passes) != wantsMatch {
			problems = append(problems, fmt.Sprintf("%s: %s fails the reply that must pass. Loosen the pattern, or correct the sample in graderSamples.", name, sample.grader))
		}
		if compiled.MatchString(sample.fails) == wantsMatch {
			problems = append(problems, fmt.Sprintf("%s: %s passes the reply that must fail. Tighten the pattern, or correct the sample in graderSamples.", name, sample.grader))
		}
	}
	return problems
}

func TestGradersJudgeTheirSamples(t *testing.T) {
	reportAll(t, graderSampleProblems(trackedRepository(t), graderSamples))
}

func TestGraderSampleProblemsAreCaught(t *testing.T) {
	loose := evalCase("name: loose", "graders:", "  - name: says-it-blocks", "    type: regex", "    flags: i", "    pattern: 'block|wait'")
	absent := evalCase("name: absent", "graders:", "  - name: other", "    type: regex", "    pattern: 'x'")
	lookahead := evalCase("name: lookahead", "graders:", "  - name: ahead", "    type: regex", "    pattern: '(?!x)y'")
	strict := evalCase("name: strict", "graders:", "  - name: no-plan", "    type: regex", "    match: not_contains", "    pattern: 'soon'")
	repo := fixtureRepository(t, map[string]string{
		evalsDirectory + "/loose/case.yaml":     loose,
		evalsDirectory + "/absent/case.yaml":    absent,
		evalsDirectory + "/lookahead/case.yaml": lookahead,
		evalsDirectory + "/strict/case.yaml":    strict,
	})

	expectClean(t, graderSampleProblems(repo, []graderSample{
		{evalCase: "loose", grader: "says-it-blocks", passes: "The send blocks.", fails: "The send returns at once."},
		{evalCase: "strict", grader: "no-plan", passes: "Fixed the parser.", fails: "Streaming comes soon."},
	}))

	problems := graderSampleProblems(repo, []graderSample{
		{evalCase: "loose", grader: "says-it-blocks", passes: "The send blocks.", fails: "The send never blocks."},
		{evalCase: "strict", grader: "no-plan", passes: "Streaming comes soon.", fails: "Fixed the parser."},
		{evalCase: "absent", grader: "says-it-blocks", passes: "a", fails: "b"},
		{evalCase: "gone", grader: "says-it-blocks", passes: "a", fails: "b"},
		{evalCase: "lookahead", grader: "ahead", passes: "y", fails: "x"},
	})
	if len(problems) != 6 {
		t.Errorf("got %d problems, want 6: %q. Fix graderSampleProblems.", len(problems), problems)
	}
	expectProblem(t, problems, "loose/case.yaml: says-it-blocks passes the reply that must fail")
	expectProblem(t, problems, "strict/case.yaml: no-plan fails the reply that must pass")
	expectProblem(t, problems, "strict/case.yaml: no-plan passes the reply that must fail")
	expectProblem(t, problems, "absent/case.yaml: no regex grader is named says-it-blocks")
	expectProblem(t, problems, "gone/case.yaml: a grader sample names this case and the file is missing")
	expectProblem(t, problems, "lookahead/case.yaml: the pattern of ahead does not compile in Go")
}
