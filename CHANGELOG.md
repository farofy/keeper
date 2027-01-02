# Changelog

What changed for a person who uses the plugin, newest version first. [CONTRIBUTING.md](CONTRIBUTING.md#version) says which number a change moves.

To update, run `claude plugin marketplace update keeper` and then `claude plugin update keeper@keeper` in your shell. The first command refreshes the list of versions and the second installs the new one, so run both. Then run `/reload-plugins` in Claude Code or start a new session.

An update changes no file of your repository. A layout check that you copied stays as it is until you copy the new one, so an entry that starts with "Breaking for a copied" asks for work only then. Three entries on the security scans ask for work now, because the old command or exception can hide a finding: 0.34.2, 0.34.3 and 0.34.6.

The layout checks belong to the `architecture` skill: `arch_test.go` for Go, `LayoutTest.java` for Java, `layout.rs` for Rust and `dependency-cruiser.cjs` for TypeScript.

## 1.0.0-rc.1 (2027-01-02)

- Release candidate of 1.0.0. No skill and no hook changed since 0.47.0, so an update from there asks for nothing.
- [CONTRIBUTING.md](CONTRIBUTING.md#version) lists what you can rely on until a breaking change.
- From an older version, read what starts with "Breaking:" in each version after yours. 0.16.0, 0.28.1, 0.32.0 and 0.41.0 have such an item.

## 0.47.0 (2027-01-02)

- `release-flow` takes the fix for a defect straight to the environment where QA found it. A fix for UAT no longer passes Dev first.
- In a repository with `main` alone, `release-flow` raises the version in a pull request and never pushes that commit to `main` directly.

## 0.46.0 (2027-01-02)

- `architecture` names a new project, service and app in its description. Claude Haiku 5.5 now calls the skill for a request to start a project, which it left out before.
- `release-flow` has a description that a strict YAML parser reads. Claude Code repaired the old one by itself, other tools could drop the skill.
- `commit-convention` says how to check a commit that is signed with an SSH key. Without a file of allowed signers, `git log` shows such a commit as not signed.

## 0.45.0 (2026-12-31)

- `release-flow` now covers a repository with `main` alone: the issue branch goes straight into `main` with one pull request, and a release bumps the version, adds a changelog entry and tags `main` with `v<MAJOR>.<MINOR>.<PATCH>`. Its description takes in releasing and tagging a version, not only the cherry-pick flow through Dev and UAT.

## 0.44.1 (2026-12-30)

- The description of the plugin names what every skill covers. No skill and no hook changed.

## 0.44.0 (2026-12-30)

- New skill `infrastructure`, for Terraform and OpenTofu. It is meant to run before you add or move anything in a VPC, even a small scheduled job, and before a change to a subnet, a route, a security group or a load balancer.
- A service, a worker or a job that reads or writes a database, a cache or another private store goes into a private subnet without a public address. Where that subnet has no way out to the internet and the task needs one, the agent adds a NAT gateway and its route in the same change. The gateway costs money every month. The reply says at the top how much, and what would make it unnecessary.
- To get a public address all the same, ask for it in so many words. The agent then builds it, lets nothing in and says what it exposes.

## 0.43.1 (2026-12-30)

- `showdown` reports a bug and asks before a fix when you asked only for a pull request or its proof. A request to write a feature still gets a failing test and then a fix.

## 0.43.0 (2026-12-30)

- `evidence` asks for a recording of a flow of two or more steps in an interface, on both sides of the change. It says how to record with Chrome where `ffmpeg` is missing.

## 0.42.0 (2026-12-30)

- `aim-high` writes the before and after of the `evidence` skill into the prompt when a running app fails.

## 0.41.0 (2026-12-30)

- Breaking: where `AGENTS.md` or `CLAUDE.md` names no language, `commit-convention` writes a commit message in the language of the recent subjects. It wrote English before. To keep English, name it in one of those files.
- Without a scope table, the scope comes from the recent subjects too.
- A marker that turns CI off, such as `[skip ci]`, goes on no commit that changes code.
- `writing-style` bans its Vietnamese words in a repository whose commits are in Vietnamese. Before, the rules file had to name the language.

## 0.40.0 (2026-12-30)

- New skill `evidence`: a before and an after of the same steps for each defect fixed and each behaviour changed. It is meant to run after a fix or a feature even when you asked for no proof.
- `pull-request` asks for one row in the test plan for each of them, whatever headings the repository sets.
- In a public repository, both sides of the proof of a security defect stay out of the pull request.

## 0.39.0 (2026-12-30)

- `pull-request` attaches the screenshots and the recording of a user check with `gh pr create --attach`. It opens each file first and holds back one that shows a secret or personal data. It does not ask you before an upload. To be asked before a public one, add a section `## Evidence` with `Public upload: ask` to your rules file.

## 0.38.0 (2026-12-30)

- `shift-left` reads the CI config before it says that a check holds a rule. The sentence stays in the rules file until CI runs the check on pull requests.
- A trim keeps a build, test or run command that neither CI, the config nor a script shows.
- A rule that no check can hold starts a rules file where the repository has none.

## 0.37.0 (2026-12-30)

- A prompt from `aim-high` tells the agent to run the tests once before the first edit, and to stop when tests exist and cannot run.
- `showdown` attacks a feature also when its tests cannot run, and says that they did not.

## 0.36.0 (2026-12-30)

- Breaking for a copied `layout.rs`: a core crate that depends on a workspace member with a missing or misspelled kind fails, also when the baseline lists that member. Give the member its kind, or add the line that the test prints to `layout-baseline.txt`.

## 0.35.0 (2026-12-30)

- Breaking for a copied `dependency-cruiser.cjs`: an unresolved import fails when it puts `@`, `~`, `#` or `$` right before `features/` or `shared/`. Declare the alias in the file that `options.tsConfig` names. A package under an npm scope named `features` or `shared` fails until it is installed.

## 0.34.7 (2026-12-30)

- The hooks ask for no comment in new code unless the rules file of the repository asks for comments. Before, the hook and such a rules file contradicted each other.

## 0.34.6 (2026-12-30)

- Breaking for a copied gitleaks command: the new one of `security-scan` finds a secret that came in with a merge commit, so it can fail on a history that passed. Ask Claude to replace the command in your pipeline now, as the old one lets such a secret through. The new one needs Git 2.36 or later.
- The log of that command names the file and the line of a finding and hides the value.
- `trivy config` prints the lines of a resource it flags, so a password there reaches the log of the build. `security-scan` treats such a password as leaked.

## 0.34.5 (2026-12-30)

- `architecture` says that `LayoutTest.java` needs Java 16 or later.

## 0.34.4 (2026-12-30)

- `testing` lets a test count reads when that number is the rule, as for a cache.
- It asks you before it adds a test database to a project that has none, and keeps tests off a database with real data.

## 0.34.3 (2026-12-30)

- `security-scan` shows a full entry of `.trivyignore.yaml`. An entry without `paths` turns the finding off in every file and prints no warning, so check the ones you have now.

## 0.34.2 (2026-12-30)

- `security-scan` puts an exception for a Trivy configuration finding into `.trivyignore.yaml`, with a path. A line in `.trivyignore` turns that finding off in every file. Move each such line now, and pass `--ignorefile .trivyignore.yaml` to `trivy config` alone. An exception for a vulnerability stays in `.trivyignore`.

## 0.34.1 (2026-12-30)

- `testing` asks for no fake of two kinds of interface. One that holds queries runs on the test database. One with many methods, of which the code calls one or two, gets a mock that returns values.

## 0.34.0 (2026-12-30)

- New skill `testing`: unit tests use a fake that keeps its state in memory, and check the result and that state in place of the calls of a mock.

## 0.33.0 (2026-12-30)

- New skill `security-scan`: which scanners run in CI, how to pin them, which finding blocks a merge, how to record an exception, and what to do with a leaked secret. It covers gitleaks, Semgrep, Trivy and govulncheck.

## 0.32.1 (2026-12-29)

- `showdown` is meant to run after the last edit of a feature that the agent wrote or changed itself, even when you asked for no review. It starts one more agent, which uses more tokens.

## 0.32.0 (2026-12-29)

- Breaking: the hooks delete the comments of a changed file only where `AGENTS.md` or `CLAUDE.md` says that code carries no comment. Before, they asked for that in every repository. To keep the old behaviour, add that sentence to the rules file.

## 0.31.2 (2026-12-29)

- `pull-request` opens `CONTRIBUTING.md` and the templates it finds before it writes a title.

## 0.31.1 (2026-12-29)

- `context-budget` holds a dated review of the four helper tools it names.

## 0.31.0 (2026-12-29)

- When a change alters the logic of a flow, a prompt from `aim-high` asks for that flow before and after in the report.

## 0.30.0 (2026-12-29)

- `shift-left` measures a trimmed rules file with at least three runs of each task and a threshold written down first. A sentence that no task used stays.

## 0.29.0 (2026-12-29)

- `shift-left` corrects or deletes a line of a rules file at once when it contradicts the code, the config or CI.

## 0.28.1 (2026-12-29)

- Breaking: the description of `aim-high` no longer names reliability among its tasks, so the skill may not run for one. Call it by name, `/keeper:aim-high`, to use it there.

## 0.28.0 (2026-12-29)

- Both hooks add a third rule. Before a change is reported as done, the agent runs it the way its user would and runs the tests, or says what it did not run and how to check it.

## 0.27.0 (2026-12-29)

- Breaking for a copied `dependency-cruiser.cjs`. It fails where:
  - a file under `shared` imports a package or a module of Node.
  - an import of `domain`, `application` or `shared` does not resolve, or a feature imports through a path or an alias that does not.
  - a `domain` folder lies one folder below a feature.
  - a folder beside `domain` is named `app`, `service`, `usecase`, `use-case` or a plural of those.
  - a file directly under `features/` imports more than the surface of a feature.
  - `features/` holds no folder.
- Fix the break, add a package that does no IO to `coreAllows`, or record the breaks of today with `depcruise-baseline`. The baseline does not help when `features/` holds no folder: set `root` to the folder that holds `features/` and run `depcruise` at the root of the repository. Install the packages before the check runs. A shared React component moves into a feature, or `react` goes into `coreAllows`.

## 0.26.0 (2026-12-29)

- Breaking for a copied `LayoutTest.java`. It fails where:
  - `shared` uses a library or a class in `CORE_BANS`.
  - `domain` or `application` uses a class that `CORE_BANS` gained, such as `java.io.FileWriter`.
  - `application` uses another package of its own feature.
  - a package beside `domain` is named `app`, `service`, `services`, `usecase` or `usecases`.
  - the test sits above the base package or finds no feature.
- Move the code into an adapter, add a library that does no IO to `CORE_ALLOWS`, or freeze the breaks of today. Freezing does not help when the test finds no feature or sits too high: move `LayoutTest` to the base package, the one that holds the features. Make your own edits of `CORE_BANS` again in the new file.
- `domain` can use classes of the JDK outside the `java` packages, such as `javax.crypto.Mac`.

## 0.25.0 (2026-12-29)

- The user check of `aim-high` asks for one proof besides the screen, such as the stored value, and marks each step as verified, not verified or inconclusive.
- The numbers 0.23.0 and 0.24.0 were never used.

## 0.22.0 (2026-12-29)

- Breaking for a copied `layout.rs`: it reads every member of the workspace through `cargo metadata`, also outside `crates/` and in a group folder. Give each member a kind, and `app` to a crate of tools such as `xtask`. The test fails when it finds no feature and no core crate, and for a circle that the baseline hid. Fix a break or list it in `layout-baseline.txt`. That file does not help when the test finds no feature: run the test in the workspace that holds the features, and give each crate its kind.

## 0.21.0 (2026-12-29)

- Breaking for a copied `arch_test.go`. It fails where:
  - `domain` or `application` imports another package of its own feature, or C.
  - a `domain` package lies below a group folder.
  - a package beside `domain` is named `app`, `service`, `services`, `usecase` or `usecases`.
  - `baseline.txt` hid a second circle.
- Fix the break or list it in `baseline.txt`. Remove a line for a circle that the test names as stale.
- The test skips a file with `//go:build ignore`, and files and folders that start with a dot or an underscore.

## 0.20.0 (2026-12-29)

- Breaking for a copied `tsconfig.json` setting: the TypeScript reference of `architecture` also sets `noImplicitReturns` and `noFallthroughCasesInSwitch`. `tsc` can fail on code that passed once you add them. Give each path a return, and end each case that falls through.

## 0.19.0 (2026-12-29)

- Breaking for a copied `arch_test.go`. It fails where:
  - code under `internal/shared` does IO or imports a module.
  - `domain` or `application` imports a package outside the features and `internal/shared`, or a package that `coreBans` gained, such as `net/smtp`.
  - the test finds no feature.
- Move the code into an adapter, add a module that does no IO to `coreAllows`, or list the breaks of today in `baseline.txt`. The baseline does not help when the test finds no feature: put the test in `internal/archtest`, beside the features. Make your own edits of `coreBans` again in the new file.

## 0.18.0 (2026-12-28)

- When a change reaches what a person sees, a prompt from `aim-high` asks the agent to walk the flow in the running app before and after, with screenshots and a video.

## 0.17.1 (2026-12-28)

- Breaking for a copied `arch_test.go` or `layout.rs`: it fails on features that depend on each other in a circle through their adapters. In Rust it also fails on an adapter of several core crates whose name starts with none of them. Break the circle or list it in the baseline, and name the adapter for its feature.

## 0.17.0 (2026-12-28)

- Breaking for each copied layout check: the core of a feature can no longer import another feature. Declare an interface in the core and call the other feature from an adapter, or list the breaks of today in the baseline.
- Rust gains the kind `shared`. Copy the new `layout.rs` before a crate takes it.

## 0.16.1 (2026-12-28)

- The TypeScript reference of `architecture` says that a route file is wiring.

## 0.16.0 (2026-12-28)

- Breaking: `architecture` gives a new feature a core and adapters from its first file. Before, a feature started flat. A feature that only reads and writes records stays flat, and a repository that works with another layout keeps it. No layout check changed.

## 0.15.0 (2026-12-28)

- Breaking for a copied `dependency-cruiser.cjs`: it fails where a feature or shared code imports a file of the project outside `src/`. Move that file into a feature or into `shared/`, or record the break with `depcruise-baseline`.
- The TypeScript reference of `architecture` covers Next.js.
- `dependency-cruiser.cjs` has a setting `root` for a repository without `src/`.

## 0.14.0 (2026-12-28)

- The Java reference of `architecture` covers Spring Boot. `LayoutTest.java` gains `APPLICATION_ALLOWS`, the libraries that `application` alone can use.

## 0.13.0 (2026-12-28)

- `architecture` covers TypeScript and React, with a layout check for dependency-cruiser.

## 0.12.0 (2026-12-28)

- `architecture` covers Java, with a layout check for ArchUnit.

## 0.11.0 (2026-12-28)

- `architecture` covers Go, with a layout check.

## 0.10.0 (2026-12-28)

- New skill `architecture`: where code goes in a repository, which way dependencies point, and a check that fails when code lands in the wrong place. It covers Rust.

## 0.9.0 (2026-12-28)

- New skill `showdown`: one other agent tries to break a finished feature, and each bug it reproduces gets a failing test and then a fix.

## 0.8.0 (2026-12-28)

- New skill `aim-high`: turns a task for a coding agent into an ambitious goal with a measure and guardrails, and waits for your approval.

## 0.7.1 (2026-12-28)

- `release-flow` keeps the security review and the review by another person in a repository that has `develop` and no `uat`.

## 0.7.0 (2026-12-27)

- New skill `release-flow`: takes an issue through Dev and UAT to main by cherry-pick, in a repository that has a `develop` or `uat` branch.

## 0.6.0 (2026-12-27)

- New skill `context-budget`: limits what tool output enters the context, and reviews the installed plugins, MCP servers and hooks.

## 0.5.1 (2026-12-27)

- The description of the plugin names pull requests and rules files.

## 0.5.0 (2026-12-27)

- New skill `pull-request`: takes the title, headings, labels and reviewer of a pull request from the files of the repository, and gives the commands that open it.

## 0.4.0 (2026-12-27)

- New skill `shift-left`: moves a rule from `AGENTS.md` or `CLAUDE.md` into a type, a lint rule or a test, and trims a rules file.

## 0.3.1 (2026-12-27)

- The rule for error messages is in the hooks alone. `writing-style` no longer repeats it.

## 0.3.0 (2026-12-27)

- A `SubagentStart` hook gives every subagent the rules that a session gets.

## 0.2.0 (2026-12-27)

- New skill `writing-style`: banned words, punctuation and what a text can claim.
- A `SessionStart` hook adds two rules to every session. Code carries no comment, and the comments of a file the agent changes are deleted. An error message or a log line names what failed and what to do next.

## 0.1.0 (2026-12-27)

- New skill `commit-convention`: commit messages after Conventional Commits 1.0.0.
