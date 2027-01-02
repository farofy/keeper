---
name: commit-convention
description: The commit message rules of this repository, built on Conventional Commits 1.0.0. Use before writing a commit message, when a message is rejected, or when choosing a type or a scope.
---

# Commit convention

The format is Conventional Commits 1.0.0
(https://www.conventionalcommits.org/en/v1.0.0/). This file holds the parts
a commit here uses and settles what the specification leaves open.

## The shape

```
<type>(<scope>)[!]: <description>

[body]

[footer(s)]
```

- A scope is optional. A commit that carries one takes it from the scope
  table of the repository's rules file, `AGENTS.md` or `CLAUDE.md`. Where
  the repository has no such table, the commit takes the scope that the
  recent subjects give to the path it changes, and no scope where they
  give none.
- A breaking change carries `!` before the colon and a `BREAKING CHANGE:`
  footer, with what breaks and how to migrate.
- `Initial commit` is an exception, a single line with no body.

## The types

| Type | Use for |
|---|---|
| `feat` | A new capability for users of the code |
| `fix` | A defect fix |
| `refactor` | A code change with no change in behavior |
| `perf` | A change that reduces time or resources. The body states the number |
| `docs` | Documentation only |
| `test` | Tests only, such as a missing test or a test that was wrong |
| `build` | Build system, packaging and dependencies |
| `ci` | CI configuration and scripts |
| `chore` | Maintenance that fits no other type |

`style` is out. A change that leaves behavior alone is a `refactor`, or a
`chore` when it touches no code. `style` would be a third type for the same
kind of change, so someone reading the history later would find those
changes under three names.

`revert` is out. `git revert` writes its own subject, `Revert "..."`, and it
stays as git wrote it.

A change and the tests for it are one commit, typed by the change. `test` is
for a commit that holds tests and nothing else.

## Subject

- At most 72 characters, type and scope included.
- A squash merge on GitHub appends the request number, ` (#56)`. On
  GitLab the suffix is ` (!56)`, where the project's squash template adds
  it. The count leaves that suffix out, because it names the request
  rather than the change.
- Imperative mood: `add`, not `added` or `adds`.
- Starts lowercase, no trailing period. Identifiers and acronyms keep their
  case: `fix(api): handle HTTP 503 from billing`.
- Names the change, not the activity: `fix(auth): reject expired tokens`, not
  `fix(auth): fix bug`.
- The description and the body are written in the language the repository's
  rules file names for commits or for the whole repository. When it names
  none, they are written in the language of the recent subjects, and in
  English when there is no history to read. The type, the scope and
  identifiers stay as they are.
- A marker that turns CI off, such as `[skip ci]`, goes on no commit that
  changes code, also where the recent subjects carry one.

## Body and footer

- The body states why the change was made and what the diff does not show:
  the cause, the constraint, the alternative that was rejected. It is left
  out when the subject says everything.
- No line of the body or the footer is longer than 72 characters. Wrap at
  70, so a count that is one off still fits.
- A trailer in the last paragraph, such as `Signed-off-by: Name <address>`,
  is data a machine reads. It has no width limit.
  `BREAKING CHANGE:` is prose and is wrapped like the body.
- A line that holds only a URL cannot be wrapped, so it has no width limit.
- An issue link uses `Refs: #123`, or `Closes #123`, the closing keyword
  GitHub and GitLab read. A repository whose issues live in another tracker
  writes the issue key, as in `Refs: ABC-123`. A GitLab merge request is
  written `!1201`.

## Attribution

A person who wrote the change with the author takes a `Co-authored-by`
trailer, the form GitHub reads for commits with several authors.

## Author

A machine often holds a personal and a company address, and either can be
right for a given repository. Before the first commit in a repository, read
`git config user.email` and ask the user when they have not said which
address the repository commits under. No address is written into a tracked
file.

## Signature

Every commit is signed, so GitHub and GitLab show it as Verified.
`git commit`, `git commit --amend` and `git rebase` sign on their own when
`commit.gpgsign` is on. After any rewrite,
`git log --format='%G? %h %s' <range>` prints `G` on every line before
anything is pushed.

With an SSH key that line starts with `N` for a signed commit too, until
`gpg.ssh.allowedSignersFile` names a file that lists the key. Without that
file, `git cat-file commit <commit>` shows a `gpgsig` header for a commit
that is signed.

## Steps

1. Run `git status --short`. Stop when there is nothing to commit.
2. Stage the files that belong to the change by name. `git add -A` and
   `git add .` pick up unrelated files and secrets. `git mv` and `git rm`
   stage their own work, so the index holds them before anything is added to
   it.
3. Show the user which files are staged.
4. Read `git diff --staged`. When it mixes unrelated changes, write one
   message for each change and none for the whole diff. One subject
   carries one type.
5. Read the scope table and the language in the rules file, and
   `git log --oneline --no-merges -20` for the language, the scopes and
   the wording the repository already uses. Where the subjects mix
   languages, the language of most of them counts.
6. Write the message and check it against this file.
7. Commit in a command of its own, without `-a` and without paths.
