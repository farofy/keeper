---
name: context-budget
description: The rules of this repository for what tool output enters the context. Use before a command or a read that may return a lot, such as tests, a build, logs, git history, a list of pull requests or issues, a large file or long JSON, and when asked why context or tokens run out or to review the installed plugins, MCP servers and hooks.
---

# Context budget

Raw tool output fills a context faster than anything the model writes. One
test run or one list of pull requests can be thousands of lines, and once
they are in, the request that started the work is easier to lose.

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

## Helpers

Four tools of other projects can take over part of this when the machine
has them. Check, do not assume.

- context-mode, `mksglu/context-mode`: its `ctx_` tools are in the tool list.
- rtk, `rtk-ai/rtk`: `command -v rtk` finds it.
- graphify, `Graphify-Labs/graphify`: `graphify-out/graph.json` exists.
- superpowers, `obra/superpowers`: its skills are in the skill list.

When one is present, when one fails, or when the user asks to install
one, read `references/helpers.md` first. When one that fits the task is
missing, carry on as above and say so in one line that names it and its
source, at most once in a session for each. Install none unless the user
asks.

## Reviewing what is installed

When asked why context fills up, or to review plugins, MCP servers, skills
and hooks, read `references/review.md`. Change nothing without asking.
