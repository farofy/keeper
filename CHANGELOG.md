# Changelog

What changed for a person who uses the plugin, newest version first. [CONTRIBUTING.md](CONTRIBUTING.md#version) says which number a change moves.

To update, run `/plugin marketplace update keeper` in Claude Code. An update changes no file of your repository. A layout check or a scan command that you copied stays as it is until you copy the new one, so an entry that names a copied file asks for work only then. The layout checks belong to the `architecture` skill: `arch_test.go` for Go, `LayoutTest.java` for Java, `layout.rs` for Rust and `dependency-cruiser.cjs` for TypeScript.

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

- The gitleaks command of `security-scan` finds a secret that came in with a merge commit. Copy the new command from `references/commands.md`, as the old one passes such a secret. It needs Git 2.36 or later and can fail on a history that passed before.
- The log of that command names the file and the line of a finding and hides the value.

## 0.34.5 (2026-12-30)

- `architecture` says that `LayoutTest.java` needs Java 16 or later.

## 0.34.4 (2026-12-30)

- `testing` lets a test count reads when that number is the rule, as for a cache.
- It asks you before it adds a test database to a project that has none, and keeps tests off a database with real data.

## 0.34.3 (2026-12-30)

- `security-scan` shows a full entry of `.trivyignore.yaml`. An entry without `paths` turns the finding off in every file and prints no warning, so check the ones you have.

## 0.34.2 (2026-12-30)

- `security-scan` puts an exception for a Trivy configuration finding into `.trivyignore.yaml`, with a path. A line in `.trivyignore` turns that finding off in every file. Move such lines, and pass `--ignorefile .trivyignore.yaml`.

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

- The description of `aim-high` no longer names reliability among its tasks.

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
- Fix the break, add a package that does no IO to `coreAllows`, or record the breaks of today with `depcruise-baseline`. Install the packages before the check runs. A shared React component moves into a feature, or `react` goes into `coreAllows`.

## 0.26.0 (2026-12-29)

- Breaking for a copied `LayoutTest.java`. It fails where:
  - `shared` uses a library or a class in `CORE_BANS`.
  - `domain` or `application` uses a class that `CORE_BANS` gained, such as `java.io.FileWriter`.
  - `application` uses another package of its own feature.
  - a package beside `domain` is named `app`, `service`, `services`, `usecase` or `usecases`.
  - the test sits above the base package or finds no feature.
- Move the code into an adapter, add a library that does no IO to `CORE_ALLOWS`, or freeze the breaks of today. Make your own edits of `CORE_BANS` again in the new file.
- `domain` can use classes of the JDK outside the `java` packages, such as `javax.crypto.Mac`.

## 0.25.0 (2026-12-29)

- The user check of `aim-high` asks for one proof besides the screen, such as the stored value, and marks each step as verified, not verified or inconclusive.
- The numbers 0.23.0 and 0.24.0 were never used.

## 0.22.0 (2026-12-29)

- Breaking for a copied `layout.rs`: it reads every member of the workspace through `cargo metadata`, also outside `crates/` and in a group folder. Give each member a kind, and `app` to a crate of tools such as `xtask`. The test fails when it finds no feature and no core crate, and for a circle that the baseline hid.

## 0.21.0 (2026-12-29)

- Breaking for a copied `arch_test.go`. It fails where:
  - `domain` or `application` imports another package of its own feature, or C.
  - a `domain` package lies below a group folder.
  - a package beside `domain` is named `app`, `service`, `services`, `usecase` or `usecases`.
  - `baseline.txt` hid a second circle.
- Fix the break or list it in `baseline.txt`. Remove a line for a circle that the test names as stale.
- The test skips a file with `//go:build ignore`, and files and folders that start with a dot or an underscore.

## 0.20.0 (2026-12-29)

- The TypeScript reference of `architecture` also sets `noImplicitReturns` and `noFallthroughCasesInSwitch`. `tsc` can report code that passed before you add them.

## 0.19.0 (2026-12-29)

- Breaking for a copied `arch_test.go`. It fails where:
  - code under `internal/shared` does IO or imports a module.
  - `domain` or `application` imports a package outside the features and `internal/shared`, or a package that `coreBans` gained, such as `net/smtp`.
  - the test finds no feature.
- Move the code into an adapter, add a module that does no IO to `coreAllows`, or list the breaks of today in `baseline.txt`. Make your own edits of `coreBans` again in the new file.

## 0.18.0 (2026-12-28)

- When a change reaches what a person sees, a prompt from `aim-high` asks the agent to walk the flow in the running app before and after, with screenshots and a video.

## 0.17.1 (2026-12-28)

- A copied `arch_test.go` or `layout.rs` fails on features that depend on each other in a circle through their adapters. In Rust it also fails on an adapter of several core crates whose name starts with none of them. Break the circle or list it in the baseline, and name the adapter for its feature. This version was released as a fix, and it can fail code that passed.

## 0.17.0 (2026-12-28)

- Breaking for each copied layout check: the core of a feature can no longer import another feature. Declare an interface in the core and call the other feature from an adapter, or list the breaks of today in the baseline.
- Rust gains the kind `shared`. Copy the new `layout.rs` before a crate takes it.

## 0.16.1 (2026-12-28)

- The TypeScript reference of `architecture` says that a route file is wiring.

## 0.16.0 (2026-12-28)

- `architecture` gives a new feature a core and adapters from its first file. Before, a feature started flat. A feature that only reads and writes records stays flat. No layout check changed.

## 0.15.0 (2026-12-28)

- The TypeScript reference of `architecture` covers Next.js.
- `dependency-cruiser.cjs` has a setting `root` for a repository without `src/`. A copied file also fails where a feature or shared code imports a file of the project outside `src/`.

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
- A `SessionStart` hook adds two rules to every session. Code carries no comment, and an error message or a log line names what failed and what to do next.

## 0.1.0 (2026-12-27)

- New skill `commit-convention`: commit messages after Conventional Commits 1.0.0.
