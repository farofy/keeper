# Helpers

| Need | Helper | Source on GitHub | Present when | Otherwise |
|---|---|---|---|---|
| Large tool output | context-mode | `mksglu/context-mode` | its `ctx_` tools are in the tool list | a file and slices, as in the skill |
| Noisy dev command | `rtk <command>` | `rtk-ai/rtk` | `command -v rtk` finds it | the quiet form of the command |
| Structure of a code base | `graphify query`, `graphify callers` | `Graphify-Labs/graphify` | `graphify-out/graph.json` exists | the folder tree, the entry point and the imports, before any search |
| Plan, test first, review | superpowers | `obra/superpowers` | its skills are in the skill list | run the check that would show the change is wrong before saying work is done, and say what was not checked |

A filter can drop the line that matters. When a filtered result is empty
or disagrees with the exit code, run the command again without the helper.

If a helper fails, use the last column and say so in one line. A helper
that is installed and turned off looks the same as one that is missing.

Install a helper only when the user asks for it, and only from the source
in the table. A package of a similar name elsewhere may be another tool.
Read the install steps of the project before running them, and tell the
user what they add besides the tool, such as hooks, an MCP server or lines
in a rules file.

`helper-review.md` holds what a reading of the four projects found, with
the date and the versions. Read it before an install, and read the
project again when its version has moved.
