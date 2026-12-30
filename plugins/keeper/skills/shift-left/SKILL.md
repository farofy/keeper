---
name: shift-left
description: The rules of this repository for editing AGENTS.md, CLAUDE.md, editor rules and skills. They say what to add, what to trim and what becomes a lint rule, a type or a test instead. Use before every edit to one of those files, and when the user repeats a correction or says to remember something next time.
---

# Shift left

Prose is the weakest way to hold a rule. An agent can skip a sentence. The
file that holds it grows until every line in it works less well. A line that
no longer matches the code teaches the wrong thing. A failing lint rule, type
check or test cannot be skipped, so a rule moves to the earliest check that
can hold it. This file says how, and which rules stay in prose.

## When a rule is due

A mistake made once gets a fix and no rule. A mistake that comes back, a
review comment made a second time, or a "remember this next time" is a rule,
and a rule gets a check.

Code that is still an experiment gets no check yet. A check written before
the design settles stands in the way of changing it.

## Where the rule goes

Take the first layer that can hold the rule:

1. The design: an API or a package boundary that leaves no way to write the
   wrong thing.
2. A type.
3. A lint rule.
4. A test.
5. Prose in a rules file, and review by a person.

- Use the linter, the type checker and the test framework the repository
  already runs. Its config and its CI name them. Ask before adding a tool or
  a dependency.
- The check exempts the one place that is allowed to do the thing.
  Otherwise it fails on the code it protects.
- The message of the check names what is wrong and what to write instead.
  The agent that trips the check reads that message and nothing else.
- Run the check on code that breaks the rule and on code that follows it,
  and report both results. Where nothing can be run, give the command and
  the output to expect.
- Read the CI config before saying that the check holds the rule. Where
  CI does not run the check on pull requests, say that it blocks nothing
  yet and keep the sentence until it does. Changing the pipeline is a
  person's decision, so ask first unless they have agreed to it. Where
  you cannot read the config, say so and ask.
- The check replaces the sentence. Do not add the sentence to a rules file
  or a memory note next to it. Once CI runs the check on pull requests,
  take out the sentence that is already there and tell the user that the
  check now holds the rule.

## What stays in prose

- A business rule the code cannot show, such as "the remote-area surcharge
  is never discounted". Keep it short and exact, with its numbers and
  conditions. Once it is gone, no check catches the code an agent writes
  against it.
- A decision that belongs to a person. A change to infrastructure, a
  database schema or a deploy waits for a person's review, whatever checks
  exist.
- A warning about code that must not be copied. An agent imitates what it
  reads, so a workaround, a frozen folder or an outdated pattern is removed
  or named as such.

Where the repository has no rules file yet, such a rule starts one. Tell
the user which file it is and why no check holds the rule.

## Trimming a rules file

A trimmed file is a proposal until it has been measured on real tasks, as
step 3 sets out. Say so in the reply, name the deletions that wait for the
measurement, and say how to run it.

1. List every rule in `AGENTS.md`, `CLAUDE.md`, the editor rules and the
   skills, and give each one class:

   | Class | The rule | What happens |
   |---|---|---|
   | Restated | The code, the config or CI already shows or enforces it, or it is too vague to act on | Delete |
   | Checkable | A machine can decide it | Write the check, then delete the sentence once CI runs it on pull requests |
   | Judgment | A business rule, a person's decision or a warning about code not to copy | Keep, short and exact |
   | Command | A build, test or run command that neither CI, the config nor a script shows | Keep |
   | Contradicted | It says something else than the code, the config or CI does | Correct it or delete it now |

   A contradicted line teaches the wrong thing, so it does not wait for
   step 3.
2. Write the checks for the second class with the tools already there.
3. Measure before a deletion is final. Take a few real tasks from the
   repository and run each at least three times, each run in a fresh
   session, against three versions of the rules: the old file, the file
   that keeps only the third and fourth classes, and an empty one. Name
   the command that starts a run, such as `claude -p` with the task, or
   `claude plugin eval` where the rules are a plugin's. A plugin with a
   SessionStart hook adds its text to every session. Turn it off for all
   three versions, unless its rules are what you measure. Before the
   first run, write down the result at which a sentence stays and the
   result at which it goes. Grade the results without knowing which
   version produced them.
4. Decide by the result and the threshold written in step 3. A sentence
   that does not change the result goes. A sentence whose removal makes
   the result worse comes back. A sentence that no task put to use was
   not measured, so it stays. Show the user the table before anything is
   deleted for good.
