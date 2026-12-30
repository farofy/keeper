# Maintaining

What a maintainer does with a pull request and before a release. `CONTRIBUTING.md` holds the steps that lead to a pull request and says which version a change takes.

Never push to `main`. GitHub does not block it.

## Labels

`CONTRIBUTING.md` says which labels a pull request takes. When one came without them, add them and assign it to its author. If `gh label list` does not show a label, create it with `gh label create` and tell the user. Request a review only from someone the user named.

A label takes its color from this table, passed to `gh label create` as `--color <hex>`. Every `area::` label has the same color and each `type::` label has its own, so a reviewer tells the two labels of a pull request apart at a glance.

| Label | Color |
|---|---|
| `area::<scope>` | `F57C00` orange |
| `type::feat` | `0052CC` blue |
| `type::fix` | `D73A4A` red |
| `type::docs` | `0E8A16` green |
| `type::refactor` | `6F42C1` purple |
| `type::test` | `00838F` teal |
| `type::perf` | `D4267D` pink |
| `type::chore` | `6E7781` grey |
| `type::ci` | `8B5E34` brown |
| `type::build` | `24292F` black |

## Merge

Merge only when the user asks you to merge this pull request.

GitHub allows a merge commit and a rebase on this repo. Use neither. Squash with the message of the first commit, not the title of the pull request. If later commits made that message inaccurate, correct it first. If the message has no `Refs: <issue key>`, ask the user for the key and add that line at the end. Write the message without its subject line to the file for `--body-file`, then run:

```bash
gh pr merge <number> --squash --match-head-commit <SHA> --subject "<subject of the commit> (#<number>)" --body-file <file>
```

## Release 1.0.0

The merge that moves the version is the public step. Every installed copy takes that version at its next update, a release candidate too.

| Before | What has to be true | Who | Public |
|---|---|---|---|
| `1.0.0-rc.1` | Every skill planned for 1.0.0 is on `main`, and `README.md` and both manifests name what it covers | Maintainer | No |
| `1.0.0-rc.1` | Every eval case ran on one commit of `main`, with `--scaffold` and `--allow-tools Edit Write`, and the scores, the model and the number of runs are written down | Maintainer | No |
| `1.0.0-rc.1` | On that commit `go test ./...` passes without a tag and with `rust`, `java` and `typescript`, and gitleaks finds nothing in the history | Maintainer | No |
| `1.0.0-rc.1` | A pull request sets the version and its entry in `CHANGELOG.md`, and is merged | A person merges | Yes |
| `1.0.0-rc.1` | The merged commit carries the tag `keeper--v1.0.0-rc.1`, from `claude plugin tag plugins/keeper --push` | A person | Yes |
| `1.0.0` | Two weeks of real use have passed without a change of the row Breaking in `CONTRIBUTING.md`. Such a change starts them again, a fix does not | Maintainer | No |
| `1.0.0` | The eval cases of each skill or hook changed since the full run ran again | Maintainer | No |
| `1.0.0` | The version is merged and tagged in the same two steps, as `keeper--v1.0.0` | A person | Yes |
