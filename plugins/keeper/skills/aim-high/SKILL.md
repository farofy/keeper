---
name: aim-high
description: Rewrites a task for a coding agent into an ambitious goal that a machine can check, with a target far past the request, a measure and guardrails. Use when asked to write or improve a prompt for performance, code cleanup, reliability or a large refactor, when told to go all the way, or when asked to try several approaches side by side. Not for a small, clear change, an urgent hotfix or an early experiment.
---

# Aim high

A modest goal gets a local fix. Asked to make something a little faster,
an agent tunes a few lines and reports done. A goal that sounds almost
unreasonable, 100 times faster or half the code gone with nothing broken,
makes it read the whole structure again and look for another way. Half of
such a goal still beats the small fix.

Ambition alone is not enough. With no measure and no guardrail an agent
can report success while it breaks the code quietly. This file turns a
request into a goal that is ambitious and can be checked.

Leave a small, clear task as it is: a typo, an urgent hotfix, one setting.
Leave an early experiment alone too, where the user is still trying an
idea and a strict measure would slow it down. A bigger goal on a task that
is small by nature is inflation. Say that it needs no rewrite and do the
task as asked.

## Look at the repository first

Guardrails and measures written from habit name tools the repository does
not have. Before writing, find:

- the benchmarks, and the command that runs them
- the test framework, the command that runs the tests, and how much of the
  code in question the tests cover
- the public surface that other code depends on: exported API, file
  formats, command-line flags, stored data

If the repository has no measure for the goal, say so and make building
one the first step. A number that nothing can read ends in a claim.

## Show four things before the rewrite

The user approves the goal, not the wording of the prompt. Put these four
ahead of the prompt as four labelled lines, so the jump can be judged in a
few seconds.

- **Ceiling.** The improvement the request silently settles for.
- **Lever.** A goal on the same axis, one order of magnitude further, and
  why it forces a different approach. The axis moves in one of four ways:
  a jump in quantity, radical removal, the whole system instead of one
  case, or a full proof instead of a few checks.
- **Guardrails.** What must not break whatever the goal costs: public
  behaviour, the API, data, the existing tests.
- **Measure.** What confirms success, and whether the repository already
  has it.

| Goal | Measure |
|---|---|
| Performance | A benchmark, run before and after on the same machine |
| Removing code | The existing test suite, unchanged and passing |
| A bug that was fixed | A property test that generates many inputs |
| An invariant of the system | A formal proof, or a counterexample |

Raise the goal along the axis the request names. Behaviour the code does
not have today, such as a new option or a new exported function, is a
different request. Put it to the user as a question beside the four
lines and keep it out of the prompt until they answer, because an agent
told to add it changes what callers see.

## Write the prompt, then stop

Rewrite the request as one complete prompt that holds all four. Write
the lever into it as a number the measure can read: a time, a ratio, a
count of lines. A goal such as "much shorter" cannot be checked, so the
agent decides for itself when it is done.

Put two rules into the prompt, because the agent that runs it has not
read this file:

- A partial result counts when the report gives the true number.
- Gaming the measure is failure, not success: editing the benchmark to
  look good, deleting a test or weakening one so that it passes.

Then stop and let the user read it. Do not run the new prompt until the
user says so.

## When the user says to run it

- Work on a branch of its own. Leave the main branch alone.
- Ask before deleting data or touching infrastructure, a database or a
  deploy.
- End with a report: the goal that was set, the number reached, whether
  each guardrail still holds with the evidence, and what was not done.

## Two modes that cost more

Both use several agents, so both cost several times the tokens. Before
either one starts, tell the user how many agents will work, how many will
grade, why that number, and the estimated tokens. Then wait for a yes.

- **Independent variants**, to pick the best of several approaches. Read
  `references/variants.md` when the user asks for it, when at least two
  different strategies exist and none is clearly ahead, or when success is
  a quality that has to be scored and not a pass or a fail.
- **A parallel split**, for speed. Read `references/parallel.md` when the
  work has parts that do not need each other.

A task with one obvious way to do it needs neither.
