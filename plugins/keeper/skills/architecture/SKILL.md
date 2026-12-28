---
name: architecture
description: The layout rules of this repository. They say where a new feature, module or crate goes, which way dependencies point, when a simpler layout is enough, and which check fails when code lands in the wrong place. Use when creating a repository, a crate, a module or a feature, when deciding where code belongs, or when adding the check that holds the layout.
---

# Architecture

A layout that code can break without a red build does not last. This file
says where code goes. A check in the repository holds it, and the files
under `references/` say how to build that check for each language.

## Split by feature

- The top level splits by what the product does, one folder for each
  feature: `order`, `payment`. It does not split by technical layer, such
  as `controllers`, `services` and `models`.
- A feature has a small public surface. Other features call that surface
  and nothing behind it.
- Features do not depend on each other in a circle.
- Wiring sits in one place, the entry point. It builds the parts and hands
  them to the features.
- No `utils`, `helpers` or `common`. Code that several features use and
  that holds no business rule gets a name that says what it does, such as
  `clock`.

## A feature starts flat

A new feature is one module or package behind its public surface. It has
no layers and no interface of its own. Its business rules are plain
functions that take values and return values, so their tests need no
database.

It gains layers when one of these is true of the code as it is, not of
what it may become:

- Something it calls has two implementations that both run outside tests.
- A test the feature needs cannot run without the database, the network
  or the clock, even with its rules written as plain functions.

For a feature with no code yet, neither is true unless the user says so.
Start flat when unsure. Other code reaches a feature through its surface
alone, so the move to layers touches few callers and can wait.

A feature that gains layers splits in two kinds of parts:

| Part | Holds | May depend on |
|---|---|---|
| The core | Types, business rules, use cases and the interfaces they call | The standard library and the core of other features |
| An adapter | One technology behind one of those interfaces: a database, a route, a client | The core of its feature and the libraries of its technology |

The entry point builds each adapter and hands it to the core. A core
never builds its own adapter.

An interface with one implementation and no test that needs it is one
more file to read through. Leave it out until the second implementation
exists.

## When a simpler layout is enough

A script, a library that does one thing, a small command-line tool or an
experiment keeps the layout it has. So does a feature that only reads and
writes records. Do not add a folder for a part that does not exist yet.

## A repository that exists

- A repository that works with another layout keeps it. Put new code
  where that layout puts it and say so. Do not start a second layout
  beside the first unless the user asks to move.
- When the user asks to move, these rules apply to each new feature. Old
  code moves when a change touches it, and never in a change of its own
  unless the user asks for that.
- The check then records what the old code breaks today in a baseline and
  fails only on a new break. The baseline only shrinks.

## The check

| Language | File |
|---|---|
| Go | `references/go.md` |
| Java | `references/java.md` |
| Rust | `references/rust.md` |
| TypeScript and React | `references/typescript.md` |

Read the file of the language at hand before you place code, and read
only that one. It holds what this page leaves out: the tree, what each
part may import, the names, the check that holds the layout and the
least static analysis to run. For a language without a file, hold the
same rules with the tools the repository already runs.

A new repository gets the check with its first feature. In a repository
that has none, say so and offer to add it. Do not add it unasked in a
change about something else.

The `shift-left` skill says which kind of check holds a rule, how to try a
check on code that breaks it, and when to ask before adding a tool.
