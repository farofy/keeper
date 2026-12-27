---
name: context-budget
description: The rules of this repository for what tool output enters the context. Use before a command or a read that may return a lot, such as tests, a build, logs, git history, a list of pull requests or issues, a large file or long JSON, and when asked why context or tokens run out or to review the installed plugins, MCP servers and hooks.
---

# Context budget

Raw tool output fills a context faster than anything the model writes. One
test run or one list of pull requests can be thousands of lines, and once
they are in, the request that started the work is easier to lose. This file
says how to let in only the part the answer needs, and which helper to use
when one is installed.

## Before a call that may return a lot

Estimate what the call prints and name the part you need: the failing
tests, the rows that match, one function. Then shape the call so that only
that part comes back.

- Filter at the source. Use the quiet form of the command: a short log
  format, named fields, a filter on the server, a count.
- When the output cannot be made small, send it to a file outside the
  repository. Search the file, then read the lines around a match.
- Search a large file before reading it. Anchor the pattern to the
  structure of the file, such as a quoted value or a line prefix, so that
  prose which mentions the same word does not come back with it.
- Do not page through a large file from the top. If a search missed the
  part, change the search.

A short command or a small file needs none of this.

## Helpers, when installed

Check what this machine has. Do not assume.

| Need | Helper | Source on GitHub | Present when | Otherwise |
|---|---|---|---|---|
| Large tool output | context-mode | `mksglu/context-mode` | its `ctx_` tools are in the tool list | a file and slices, as above |
| Noisy dev command | `rtk <command>` | `rtk-ai/rtk` | `command -v rtk` finds it | the quiet form of the command |
| Structure of a code base | `graphify query`, `graphify callers` | `Graphify-Labs/graphify` | `graphify-out/graph.json` exists | the folder tree, the entry point and the imports, before any search |
| Plan, test first, review | superpowers | `obra/superpowers` | its skills are in the skill list | run the check that would show the change is wrong before saying work is done, and say what was not checked |

A filter can drop the line that matters. When a filtered result is empty
or disagrees with the exit code, run the command again without the helper.

If a helper fits the task and is not present, or it fails, use the last
column and say so in one line that names the helper and its source. Say
it at most once in a session for each helper. A helper that is installed
and turned off looks the same as one that is missing.

Install a helper only when the user asks for it, and only from the source
in the table. A package of a similar name elsewhere may be another tool.

## Reviewing what is installed

When asked why context fills up, or to review plugins, MCP servers, skills
and hooks, list what is enabled and where it is configured. Estimate what
each adds to every session: the descriptions of skills, the definitions of
tools, the text a hook injects. Point out two that do the same job. Each
one costs context in every session, so one that shows no measured gain is
a candidate to remove. Change nothing. Disabling or removing is the
decision of the user, so ask first.
