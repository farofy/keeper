<p align="center">
  <img width="360" alt="An old king with a grey beard holding a large key" src=".github/assets/brand/logo.png">
</p>

<h1 align="center">Keeper</h1>

<p align="center">
  Rules for Claude Code: commits, pull requests, releases, docs, comments, AGENTS.md, code layout, unit tests, security scans, keeping databases off the internet, showing that a change works, prompts and long output.
</p>

## Install

Keeper is a Claude Code plugin. In Claude Code 2.1.275 or later, one line adds the marketplace and installs it:

```
/plugin install keeper --marketplace farofy/keeper
```

[CHANGELOG.md](CHANGELOG.md) says what changed in each version and what to do first.

## Skills

| Skill | Covers |
|---|---|
| [`commit-convention`](plugins/keeper/skills/commit-convention/SKILL.md) | The shape of a commit message: the types, the subject and body rules, the signature and the steps to a commit |
| [`writing-style`](plugins/keeper/skills/writing-style/SKILL.md) | The wording of text that ships in a repository, such as a README, a changelog entry or a pull request: the banned words, the punctuation and what the text may claim |
| [`shift-left`](plugins/keeper/skills/shift-left/SKILL.md) | Where a rule lives: the lint rule, type or test that holds it before prose, what stays in a rules file, and how to trim one |
| [`pull-request`](plugins/keeper/skills/pull-request/SKILL.md) | A pull request: where its title, headings, labels and reviewer come from, what to write where the repository sets nothing, the commands that open it, and how the screenshots and the recording of a user check are attached |
| [`context-budget`](plugins/keeper/skills/context-budget/SKILL.md) | What tool output enters the context: how to shape a command or a read that may return a lot, which helper to use when one is installed, and a review of the installed plugins, MCP servers and hooks |
| [`release-flow`](plugins/keeper/skills/release-flow/SKILL.md) | How an issue moves through Dev and UAT to main: code on a branch cut from main, a cherry-pick on a numbered branch for each environment, and the checks before the pull request into main is ready |
| [`aim-high`](plugins/keeper/skills/aim-high/SKILL.md) | How to turn a task for a coding agent into an ambitious goal that a machine can check: the target, the measure that scores it, the guardrails that must not break, and when to run several variants or split the work |
| [`showdown`](plugins/keeper/skills/showdown/SKILL.md) | A check of a finished feature before its commit: one other agent tries to break it and reports only the bugs it reproduced, and each of those gets a failing test before its fix |
| [`architecture`](plugins/keeper/skills/architecture/SKILL.md) | Where code goes in a repository: a folder for each feature, dependencies that point inward, a core and adapters for each feature from its first file, and when a simpler layout is enough. For Go, Java, Rust and TypeScript, the tree, the names and the check that fails when code lands in the wrong place |
| [`security-scan`](plugins/keeper/skills/security-scan/SKILL.md) | The security scanners in CI: which scan a repository needs, how a scanner is pinned, which finding blocks a merge, how an exception is recorded, how to show that a green scan read the code, and what to do when a secret has leaked |
| [`testing`](plugins/keeper/skills/testing/SKILL.md) | Unit tests of code that calls a store, a client or another feature through an interface: a fake that keeps its state in memory in place of a mock, what a test checks, and where a mock stays |
| [`evidence`](plugins/keeper/skills/evidence/SKILL.md) | Proof of a change: a before and an after of the same steps for each defect fixed and each behaviour changed, the form the proof takes for an interface, an API, a slow path, a job, a service that goes down and infrastructure, and what to report when a side is missing |
| [`infrastructure`](plugins/keeper/skills/infrastructure/SKILL.md) | Terraform and OpenTofu: which network tier, DMZ, Mid or Core, a service, a job, a database or a load balancer goes in, and why a task that reaches the database runs without a public address, even a small scheduled job |
| [`supply-chain`](plugins/keeper/skills/supply-chain/SKILL.md) | A scheduled watch over the packages already shipped: the lock files it reads, the code that drops internal names before any lookup, how it reports only what is new since the last run, and when a package on the exploited-in-the-wild list or a malicious release is an incident |

## Hooks

| Hook | Does |
|---|---|
| [`SessionStart`](plugins/keeper/hooks/hooks.json) | Adds three rules to every session. New code carries no comment and no docstring, unless the rules file of the repository asks for them, and the comments of a changed file are deleted only where that file says that code carries no comment. An error message or a log line names what failed and what to do next. Before a change is reported as done, the agent runs it the way its user would and runs the tests, or says what it did not run |
| [`SubagentStart`](plugins/keeper/hooks/hooks.json) | Adds the same three rules to every subagent, which does not receive what `SessionStart` adds |

## Evals

The eval cases under `plugins/keeper/evals` run a task with the plugin and without it, and report the difference in score. A run uses your own Claude account.

```bash
claude plugin eval plugins/keeper
```

The cases tagged `scaffold` build a small workspace with a Go program before the task. Read the program, then pass `--scaffold` to run them. The machine that runs them needs Go.

```bash
claude plugin eval plugins/keeper --scaffold
```

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) holds the steps from a branch to a pull request. [SECURITY.md](SECURITY.md) says how to report a vulnerability.

## License

Keeper is under the Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE). The license does not cover the Farofy name or the logo.
