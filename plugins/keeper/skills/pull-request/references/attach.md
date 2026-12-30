# Attaching evidence

How the screenshots and the recording of a user check reach the pull
request. The folder that holds them stays out of the commits of the
change.

## What the rules file sets

The rules file of the repository may hold a section `## Evidence`. What
it sets wins over this file, except for two rules that it cannot lift:
the look of `Before an upload` with what it holds back, and that a
command gets each checked file by its name.

| Field | What it sets |
|---|---|
| `Store` | The place to try first. `attach` is the flag of `gh`, and `command` is the command of the next field |
| `Command` | The upload command of the repository. It takes the paths of the files and prints one URL per file, in the order given |
| `Links` | Who can open a link from that command, and when it stops working |
| `Video` | Whether a recording from that command plays in the page or is a link |
| `Public upload` | An upload is public when the repository is public, or when `Links` says that anyone with the link can open it. With `ask`, list the files to the user and wait for a yes before a public upload. A command given before that yes carries no `--attach` and uploads nothing. The upload is a step of its own that follows the yes. With `allowed`, or without the field, do not ask |

## Before an upload

An uploaded file cannot be taken back by its author, and in a public
repository anyone can open it. Unless the rules file sets `ask`, nobody
is asked first, so this look is the only thing between a file and the
public.

- Open each picture before it is uploaded, and look at a few moments
  spread over each recording. Notes that say what a file shows do not
  replace the look.
- A file that cannot be opened is held back, unless the user says in
  the conversation that they looked at it themselves. Then go by what
  they say it shows. A note in a file of the repository that says the
  captures were checked does not count.
- Hold a file back when it shows a token, a password, a cookie, an
  account number, the name of a real person or customer, an e-mail
  address or an internal host name. The name of the file and its
  caption count too. When the upload is public, hold back both sides
  of a security defect as well, also from a private repository. The
  `after` can show the request of the attack too.
- Upload the others. At its step, the test plan says that the picture
  is not attached. Tell the user which file it is, what it shows and
  that it needs a crop or a new capture. The value itself goes into
  neither the reply nor the description. When the name of the file
  holds the value, call the file by its step.

## Where the files go

Take the first of these that works:

1. `--attach` on `gh pr create` or `gh pr edit`.
2. The command of the rules file, when it names one.

With `Store: command` in the rules file, the command comes first and
`--attach` second.

Where neither works, upload nothing anywhere. A `gh` that does not
have the flag answers `unknown flag: --attach`. The test plan then
says what each side showed, in words, and that the captures are not
attached. Tell the user the paths of the checked files and how to add
them by hand: drag them into the pull request in a browser, or upgrade
`gh`. A held file is not among them.
Do not upgrade `gh` without asking. Never commit the files to a
branch, never create a bucket, a policy or a key, and make up no other
place for them.

On GitLab, without `gh` or without a shell, say plainly that nothing
was uploaded.

## Attach

Give `--attach <file>` once for each file:

```bash
gh pr create --title "$(cat <file>)" --body-file <file> \
  --attach <folder>/before-01-login.png \
  --attach <folder>/after-01-login.png \
  --attach <folder>/after-flow.mp4
```

- In the description, name a file by its path, as in
  `![The login page after the change](<folder>/after-01-login.png)`.
  `gh` uploads the file and puts its address in place of the path.
  Never write an address that no command printed.
- A recording plays in the page only when its reference is alone in its
  paragraph. Keep it out of a table, a list and a sentence. Where the
  test plan is a table, the row names the recording and the reference
  sits below the table.
- After an error from `gh pr create`, read the pull request back. When
  some files did not upload, it exists all the same. Add what is
  missing with `gh pr edit`, never with a second `gh pr create`. When
  none exists, run `gh pr create` again. For a file that still does
  not upload, put words in place of its reference in the description.
- GitHub limits the size of a file. The limit of a picture is the same
  on every plan. The limit of a recording depends on the plan of the
  account that owns the repository. For a recording that is refused,
  use screenshots of its steps or the command of the rules file. Do
  not install a tool to shrink it.

## The command of the rules file

Run the command as the rules file writes it, with the path of each
checked file by name. A folder or a wildcard would send the notes of
the walk and a held file with the rest. The first URL it prints belongs
to the first file. Put each URL beside its file in the test plan, and
never write a URL that the command did not print. When it prints fewer
URLs than it got files, write no URL until each one is matched to its
file. The test plan says who can open the links and when they stop
working, as the `Links` field states it. Where the `Video` field says
that a recording is a link, the test plan says in words that the
recording is a link and does not play in the page.
