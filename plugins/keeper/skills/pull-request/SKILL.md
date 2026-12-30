---
name: pull-request
description: The rules of this repository for a pull request, from where its title, headings, labels and reviewer come to the commands that open it. Use before opening, titling, describing or labelling a pull request or a merge request.
---

# Pull request

A repository sets its own shape for a pull request. A title or a set of
headings written from habit misses it. This file says where to read that
shape, and what to write where the repository sets nothing.

## Read the repository first

Before writing the title or the description, read what the repository
says about pull requests. Do it with your own file tools, before the
first line of the answer:

1. Search for the files below. Do not wait for the user to name them.
2. Open every one that exists.

A search command left in the reply for someone else to run reads nothing,
and the title is then a guess.

- `CONTRIBUTING.md` at the root, in `.github/` or in `docs/`.
- A template: `.github/pull_request_template.md`, a file under
  `.github/PULL_REQUEST_TEMPLATE/`, or one under
  `.gitlab/merge_request_templates/`.
- The rules file, `AGENTS.md` or `CLAUDE.md`, and any file it points to for
  pull requests.

What these files set wins over everything below: the title, the headings
and their order, the labels, the assignee, the reviewer and where the
evidence of a user check may go. Keep the headings of a template as they
are written.

## Where the repository sets nothing

- The title is the subject of the commit when the pull request holds one
  commit. With several commits, write one subject of the same shape for the
  change as a whole.
- The description uses these headings, in this order. A heading that does
  not apply is left out, never filled with "None".

  | Heading | Holds |
  |---|---|
  | `## Summary` | The problem and why it needs solving, then what changes |
  | `## Related issue` | The issue, as one link or one key |
  | `## Test plan` | What ran and its result, what failed, and what was not tested |
  | `## Notes for reviewers` | What to read first, manual steps, and how to undo the change |

- No label is made up. Read `gh label list` and add a label only when the
  list has one that fits.
- The author is the assignee, `--assignee @me`, when the author can write
  to the repository. A contributor from a fork leaves it out.
- A review is requested only from someone the repository's files or the
  user named.

## Attaching evidence

One rule holds whatever the repository sets. The section that says how
the change was tested, `## Test plan` or the heading the template gives
it, carries one row for each defect fixed and each behaviour changed,
with its `before` and its `after`, as the `evidence` skill sets out. A
side that is missing is named with the reason. Where neither side ran,
the section gives no table and says which proof is missing. In a public
repository a security defect gets no row, and the section says only that
its proof is held back.

When the change was checked as a user and screenshots or a recording
exist, read `references/attach.md` before the description is written.
Each `before` file stands beside its `after` file, with one line on what
the two show. The `before` of a security defect stays out of a public
pull request. Read the pull request back, and for a file that could not
be attached or a link that will expire, say so in the test plan, with
the lifetime the rules file states.

## Open it

1. Push the branch in a command of its own, `git push -u origin <branch>`,
   so a push that fails is not hidden behind the next command.
2. Write the title and the description to files outside the repository.
   Then run
   `gh pr create --title "$(cat <file>)" --body-file <file>`
   with the assignee, the labels and the reviewer set out above. In a
   description passed on the command line, the shell runs whatever sits
   between backticks.
3. Read the pull request back with `gh pr view` and check the title, the
   labels and the description against what was written.

One pull request has one purpose. A second change gets its own branch.
The wording follows `writing-style`, and the description carries no line
that says which tool wrote it. Merge a pull request only when the user asks
for that one.
