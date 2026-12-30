---
name: evidence
description: The rule of this repository for proof of a change. Each defect that was fixed and each behaviour that changed gets a before and an after of the same steps, as screenshots or a video for an interface, as requests and stored data for an API, as numbers for a slow path, as logs for a service that went down. Use after a fix, a new feature or any other change of behaviour and before the reply that reports it or the pull request for it, even when the request asked for no proof, and when asked for proof, a recording or a before and after. Not for a change to documentation alone or a rename that changes no behaviour.
---

# Evidence

A reviewer cannot see from a diff that a fix works. Each defect that
was fixed and each behaviour that changed gets a pair: what the old
code did and what the new code does, for the same steps.

Skip this when no behaviour changed: documentation, a rename, a moved
file, formatting, a cleanup. There is nothing to compare, and a pair
made up for such a change misleads the reviewer.

## The pair

- The `before` is the last version that still has the defect. The
  `after` is the code as it will be reviewed. Both run the same steps
  on the same data and, for a defect, meet the same failure, made the
  same way.
- Gather the pair after `showdown`, because a fix made there leaves an
  earlier `after` stale. For a bug that `showdown` found, the run that
  reproduced it is the `before`.
- The `before` does not have to be captured before the first edit.
  Check out its commit in a temporary `git worktree` and run it beside
  the new code on another port, or one after the other. Git leaves
  dependencies and local settings out of a worktree, so install them
  there. Give each side a data store of its own, because the new code
  may have migrated the one they would share. At the end, stop only
  the servers you started and remove only the worktree you made.
- Write down the commit of each side, or `uncommitted`. Before each
  run, confirm which version is answering, from the log or from an
  endpoint that names it. A server of the old version that is still up
  answers for the new one.
- Read what was stored straight from the store, not through the API
  under test. An API can answer 201 for an order it lost.
- Where the pair holds requests or stored data, add one control row:
  a behaviour that must not change, the same on both sides, compared
  by its content and not by its status alone.
- A new feature has no old behaviour to show. Its `before` is what the
  old code answers to the same action, such as a 404 or a page without
  the button.
- A defect that was fixed also gets a test that fails on the `before`
  and passes on the `after`. The pair is for the reviewer. The test
  keeps the defect from coming back.

## The form

The kind of change decides the form. Take the smallest form that shows
the difference. For a small fix with no screen that stores nothing,
the test run on both sides is the pair. A changed label needs one
screenshot a side. An API needs no video.

| The change | The pair holds |
|---|---|
| An interface | Screenshots of the same step on both sides, for a flow of two or more steps also a recording, and the console. `aim-high` holds the walk in `references/user-check.md` |
| An API | The request, its status and its body, and what was stored |
| A library or a command | The command and its output |
| A slow path | Several runs under the same load on both sides: the median, the slowest group and the share of errors |
| A defect that comes and goes | How many of many runs fail, on both sides |
| A job or a queue | The records processed, the ones missed and the ones handled twice |
| A migration | The row counts, and old data read before it and after it |
| A service that goes down, such as a database, a cache or a queue | Whether it was stopped or left hanging, proof that it was down at the start and at the end, the health check, the time to recover, and the records received against the records stored |
| The configuration of infrastructure | The difference between the two plans, and which ports are open and which are closed |

When the change is about a flow of two or more steps in an interface,
record that flow once on each side, beside the screenshots. The other
flows need screenshots alone. A missing `ffmpeg` is no reason to leave
the video out, because Chrome can record: take the frames of
`Page.startScreencast` over DevTools, answer each one with
`Page.screencastFrameAck` because Chrome stops sending them otherwise,
draw them on a canvas in a page of the same browser, and record the
canvas with `MediaRecorder`, as MP4 where `isTypeSupported` allows it
and as WebM otherwise. Before you list the file, play it to its end and
check that every step of the flow is in it.

Where the fix has a price, such as a slower answer, the pair shows it.

## When a side is missing

- If the `before` cannot be run, say that it is missing and why. The
  `after` goes into the report alone, and the change is not reported
  as verified.
- If neither side can be run, give no table. Say for each side which
  proof is missing, by the name of its form, such as a screenshot or a
  video for an interface, and why. Then give the steps with which a
  person captures the `before` and the `after`.
- If the `before` does not show the failure, the `after` proves
  nothing. Say so, and report the fix as not verified.
- Never fill a missing side from memory, from reading the old code or
  from what the code should do. A label that says where it came from
  does not make it proof.

## The report

Give one table, a row for each defect and each changed behaviour: the
steps, the `before` and the `after`. Paste the lines that decide into
the table, because a reviewer cannot open a file on your machine. List
each picture and each video by its name, with its step and what it
shows. A pull request carries this table in its test plan.

Before anything goes into a pull request, mask tokens, cookies,
personal data and account numbers in requests, logs, plans and
pictures. A recording that shows one of them is made again without it
or held back.

For a security defect the pair is an attack that works, and so are its
steps, its requests on both sides and the test that repeats it. In a
public repository none of them goes into the pull request or a commit.
Send them through the private channel the repository names, or ask the
user where they go. The test plan says that a proof is held back and
not what it shows.

## Limits

- Run the pair only on a local environment or on a dev environment of
  your own: the requests, the load, the job, the migration and the
  failure. Ask before running any of them on a staging environment
  that others share. Never on production.
- Use the test accounts and test data the project already has.
- For infrastructure, compare plans. Applying one is a person's
  decision.
