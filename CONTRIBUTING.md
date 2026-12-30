# Contributing

The steps from a branch to a pull request. `AGENTS.md` holds the rules of the repo. `MAINTAINING.md` holds what a maintainer does once the pull request is open.

## Branch

Use the issue key as the branch name. A maintainer who does not know the key asks for it. A contributor who has no key names the branch after the change, and a maintainer adds the key at the merge. Never make a key up.

Create the branch from an up-to-date `main`, in your fork or in this repo if you can write to it.

## Commit

The message follows [`commit-convention`](plugins/keeper/skills/commit-convention/SKILL.md): the shape, the types, the 72 characters of the first line, the body, a breaking change and the signature. Its wording follows [`writing-style`](plugins/keeper/skills/writing-style/SKILL.md). Read both before writing a message.

When the change has an issue key, the message ends with `Refs: <issue key>`.

Before a commit, read `git diff --staged`. Check that it holds no account ID, email address, person's name or secret, and run `gitleaks git --staged --redact --verbose`, which names the file and the line of a finding without its value. The tests take a number of 12 digits for an account ID. Write a size in bytes or a time stamp with separators, as in 107,374,182,400 or 2026-12-30T01:52.

Run `go test ./...` at the root. It needs Go 1.23 or later and fails when a tracked file or one of the last 20 commit messages breaks a rule of the repo. Each failure says what to change. After a change to `assets/rust/layout.rs` of the `architecture` skill, run `go test -tags=rust ./...` too. It needs Rust 1.88 or later. After a change to `assets/java/LayoutTest.java` of the `architecture` skill, run `go test -tags=java ./...` too. It needs Maven 3.9 or later and a JDK 21. After a change to `assets/typescript/dependency-cruiser.cjs` of the `architecture` skill, run `go test -tags=typescript ./...` too. It needs Node, and `KEEPER_NODE_MODULES` set to a `node_modules` folder that holds `dependency-cruiser` 18.9, `typescript` and `react`.

If a secret was pushed, stop and tell a maintainer which one it is, without its value, so that its owner can revoke it. A new commit does not remove it from the history.

## Version

An installed copy updates when `version` in `plugins/keeper/.claude-plugin/plugin.json` changes. A change to a skill, a hook or a manifest moves it in the same commit and adds an entry to `CHANGELOG.md`. Take the next number after the one on `main` and skip none. A change to evals, tests, CI or the documents of this repo moves nothing.

Until a breaking change, a person who installs the plugin can rely on:

- the name of each skill.
- the tasks its description names and the ones it rules out. The model decides when to call a skill, so a single run can differ.
- what a skill does where the repository sets no rule of its own.
- the rules a hook adds, and that a hook which is on does not start to block or change anything.
- a file, a command or a setting copied from a skill: an update leaves the copy as it is.

The wording of a skill and the score of an eval case can change in any version.

| Change | Examples | Before 1.0.0 | From 1.0.0 |
|---|---|---|---|
| Breaking | A skill is renamed or removed. Its description drops a task, or takes in one it ruled out. A default turns into another. A hook that is on loses a rule, reverses one, or starts to block or change something | Minor | Major |
| Feature | A new skill, a new language, a new rule in a skill or a hook beside the old ones, a new hook that a person has to turn on, a description that names one more task | Minor | Minor |
| Stricter copy | A check, a command or a setting that a skill gives to copy fails on code that passed, also when that fixes a gap. Nothing fails until a person copies the new one | Minor | Minor |
| Fix | A skill or a hook does what its text already promised, a wrong fact is corrected, a text changes and the rule stays | Patch | Patch |

A breaking change and a stricter copy both carry `!` and the `BREAKING CHANGE:` footer, whatever the type of the commit. The footer of a stricter copy says what to do before copying, and `CHANGELOG.md` names it as breaking for the copied file. Each change after a release candidate makes the next one, as in `1.0.0-rc.2`.

## Pull request

A pull request has one purpose and is small enough to read in one sitting.

Title:

```
[FAROFY] [MAIN] <issue key> <short description>
```

`[MAIN]` is the target branch. Without an issue key, leave the key out of the title.

Use these headings in the description, in this order, and leave out any that do not apply:

- `## Summary`: the problem and why it needs solving, then what changes.
- `## Related issue`: a link, `[<issue key>](https://pm.farofy.com/browse/<issue key>)`.
- `## Test plan`: what ran and its result, what failed, and what was not tested. A change to a skill gives the eval scores of its cases on the branch and on `main`, with the model and the number of runs.
- `## Notes for reviewers`: what to read first, manual steps, and how to undo the change.

No CI runs on this repo. Say in the test plan what you ran by hand.

Open it in two steps:

1. Run `git push -u origin <branch>` as its own command.
2. Write the title and the description to files outside the repo. Then run `gh pr create --title "$(cat <file>)" --body-file <file> --assignee @me --label type::<type>`, with the type of the commit. When the commit has a scope, add `--label area::<scope>`.

Without write access to this repo, leave out `--assignee` and `--label`. A maintainer adds them.

## Review

Answer a comment with a new commit. Do not force-push. Let the person who wrote a comment resolve it.
