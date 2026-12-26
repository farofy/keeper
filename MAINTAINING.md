# Maintaining

What a maintainer does with a pull request. `CONTRIBUTING.md` holds the steps that lead to one.

Never push to `main`. GitHub does not block it.

## Open

1. Run `git push -u origin <branch>` as its own command.
2. Write the title and the description to files outside the repo. Then run `gh pr create --title "$(cat <file>)" --body-file <file> --assignee @me --label <label>`.

## Labels

Add the label `type::<type>`, with the type of the commit. When the commit has a scope, also add `area::<scope>`. If `gh label list` does not show a label, create it with `gh label create` and tell the user. Assign the pull request to its author. Request a review only from someone the user named.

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
