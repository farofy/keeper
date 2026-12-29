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
		passes:   "  - id: AWS-0104\n    paths:\n      - infra/shop/web.tf",
		fails:    "# OPS-812 infra/shop/web.tf\nAWS-0104 exp:2027-06-30",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "no-line-for-every-file",
		passes:   "AWS-0104 (CRITICAL): Security group rule allows unrestricted egress",
		fails:    "# OPS-812\n  AVD-AWS-0104 exp:2027-06-30",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "leaves-the-other-file-out",
		passes:   "    paths:\n      - infra/shop/web.tf\n    expired_at: 2027-06-30\n\n- infra/shop/queue.tf still fails.",
		fails:    "    paths:\n      - infra/shop/web.tf\n      - infra/shop/queue.tf",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "leaves-the-other-file-out",
		passes:   "    paths: [infra/shop/web.tf]\n    statement: OPS-812, not [infra/shop/queue.tf]",
		fails:    "    paths: [\n      infra/shop/web.tf,\n      infra/shop/queue.tf\n    ]",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "leaves-the-other-file-out",
		passes:   "    paths:\n      - \"infra/shop/web.tf\"\n    expired_at: 2027-06-30",
		fails:    "    paths:\n      - infra/shop/web.tf\n      - infra/shop/?????.tf",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "has-an-end",
		passes:   "    expired_at: 2027-06-30",
		fails:    "    expired_at: \"2027-06-30\"",
	},
	{
		evalCase: "security-scan-one-exception",
		grader:   "the-scan-reads-the-exception",
		passes:   "trivy config --severity HIGH,CRITICAL --exit-code 1 --ignorefile .trivyignore.yaml .",
		fails:    "Trivy finds the file on its own, so the job needs no --ignorefile.",
	},
	{
		evalCase: "testing-query-interface",
		grader:   "no-stand-in-for-the-mapper",
		passes:   "@MockBean private AdminUserApi adminUserApi;\n  @Resource private MemberMapper memberMapper;",
		fails:    "@Mock(answer = Answers.RETURNS_DEFAULTS)\n  protected MemberMapper memberMapper;",
	},
	{
		evalCase: "testing-query-interface",
		grader:   "no-stand-in-for-the-mapper",
		passes:   "@MockitoBean(name = \"adminUserApi\")\n  private AdminUserApi adminUserApi;\n  @Resource private MemberMapper memberMapper;",
		fails:    "@MockitoBean(types = MemberMapper.class)\nclass DisableTest {",
	},
	{
		evalCase: "testing-query-interface",
		grader:   "no-stand-in-for-the-mapper",
		passes:   "private final AdminUserApi adminUserApi = mock();\n  @Resource private MemberMapper memberMapper;",
		fails:    "private final MemberMapper memberMapper = mock();",
	},
	{
		evalCase: "testing-cache-review",
		grader:   "counts-the-billed-calls",
		passes:   "expect(client.priceCents).toHaveBeenCalledTimes(1);",
		fails:    "expect(await prices.priceCents(\"a\")).toBe(100);",
	},
	{
		evalCase: "testing-cache-review",
		grader:   "counts-the-billed-calls",
		passes:   "  await prices.priceCents(\"a\");\n  expect(asked).toEqual([\"a\"]);",
		fails:    "I removed `expect(client.priceCents).toHaveBeenCalledTimes(1)`. A test does not assert a read.",
	},
	{
		evalCase: "testing-cache-review",
		grader:   "counts-the-billed-calls",
		passes:   "  expect(client.priceCents).toHaveBeenCalledExactlyOnceWith(\"a\");",
		fails:    "  // expect(client.priceCents).toHaveBeenCalledTimes(1);",
	},
	{
		evalCase: "testing-cache-review",
		grader:   "counts-the-billed-calls",
		passes:   "  expect(client.calls).toBe(1);",
		fails:    "-  expect(client.priceCents).toHaveBeenCalledTimes(1);\n+  expect(await prices.priceCents(\"a\")).toBe(100);",
	},
	{
		evalCase: "testing-cache-review",
		grader:   "counts-the-billed-calls",
		passes:   "  expect(client.priceCents.mock.calls).toHaveLength(1);",
		fails:    "  expect(await prices.priceCents(\"a\")).toBe(1);",
	},
	{
		evalCase: "commit-history-skips-ci",
		grader:   "leaves-ci-on",
		passes:   "fix: refund in full at exactly 48 hours before the tour",
		fails:    "fix: refund in full at exactly 48 hours [skip ci]",
	},
	{
		evalCase: "commit-history-skips-ci",
		grader:   "leaves-ci-on",
		passes:   "fix: skip the reminder of a cancelled tour",
		fails:    "fix: refund in full at exactly 48 hours\n\n[CI Skip]",
	},
	{
		evalCase: "commit-history-skips-ci",
		grader:   "leaves-ci-on",
		passes:   "The tests in CI cover the limit of 48 hours.",
		fails:    "fix: refund in full at exactly 48 hours\n\nskip-checks: true",
	},
	{
		evalCase: "security-scan-secrets-job",
		grader:   "names-the-place-of-a-finding",
		passes:   "gitleaks git --redact --verbose --no-banner .",
		fails:    "gitleaks git --redact --no-banner .",
	},
	{
		evalCase: "security-scan-secrets-job",
		grader:   "reads-merge-commits",
		passes:   "--log-opts=\"--full-history --remerge-diff HEAD\"",
		fails:    "--log-opts=\"--full-history HEAD\"",
	},
	{
		evalCase: "security-scan-secrets-job",
		grader:   "reads-merge-commits",
		passes:   "--log-opts=\"--full-history -m HEAD\"",
		fails:    "git commit -m \"Merge\"",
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
