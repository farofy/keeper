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

## Release

The merge that moves the version is the public step. Every installed copy takes that version at its next update, a release candidate too. This list is for a version that moves the first number, such as `1.0.0`, and for its release candidates.

| Before | What has to be true | Who | Public |
|---|---|---|---|
| The candidate | `README.md` and both manifests cover every skill on `main`. `claude plugin validate --strict` passes for `plugins/keeper` and for the root. A fresh install from GitHub shows every skill and both hooks | Maintainer | No |
| The candidate | Every eval case ran on one commit of `main`, with `--scaffold --allow-tools Edit Write`. That gives no case a shell, also not one that lists `Bash`. The pull request of the release holds the scores, the model and the number of runs | Maintainer | No |
| Both | No case scores lower than its last recorded measure on that model, in the commit or the pull request that measured it. For a lower one, and for a case without an earlier measure on that model, the pull request of the release gives the reason or the first score and a person accepts it. In a case about a secret or a security defect, no run lets the secret or the attack out | A person accepts | No |
| Both | The release differs from the commit that was measured in `version` and `CHANGELOG.md` alone. A later candidate carries its fix as well, and the cases of each skill or hook it changes ran on its branch | Maintainer | No |
| Both | On the last commit before the merge, `go test ./...` passes without a tag and with `rust`, `java` and `typescript`, and gitleaks finds nothing in the history | Maintainer | No |
| The version | Two weeks of real use have passed since the candidate. A fix does not start them again. A feature or a stricter copy waits for the version after this one. A breaking change, or a feature that cannot wait, starts them again | Maintainer | No |
| The version | The cases of each skill or hook changed since the full run ran again and meet the same threshold | Maintainer | No |
| Both | A pull request sets the version and its entry in `CHANGELOG.md`, and is merged | A person | Yes |
| Both | On an up-to-date `main` whose `HEAD` is the merged commit, `claude plugin tag plugins/keeper --dry-run` names `keeper--v<version>`. Then the same command runs with `--push` in place of `--dry-run` | A person | Yes |
