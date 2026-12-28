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
- No `utils`, `helpers` or `common`. Code that several features use
  holds no business rule and does no IO. It gets a name that says what it
  does, such as `money`.

## A feature has layers

A new feature has two kinds of parts from its first file:

| Part | Holds | May depend on |
|---|---|---|
| The core | Types, business rules, use cases and the interfaces they call | The standard library and shared code, which holds no business rule and does no IO |
| An adapter | One technology behind one of those interfaces: a database, a route, a client, another feature | The core of its feature, the surface of other features and the libraries of its technology |

The entry point builds each adapter and hands it to the core. A core
never builds its own adapter.

The core reaches a database, the network, the clock and another feature
through an interface that it declares, also when one implementation
exists. Nothing else gets an interface. A use case is a type or a
function.

A part that does not exist yet gets no folder. A feature that stores
nothing has no adapter for a store.

## When a simpler layout is enough

- A script, a library that does one thing, a small command-line tool or
  an experiment keeps the layout it has.
- A feature that only reads and writes records is flat: one module or
  package behind its public surface, with no layers and no interface. It
  gains the layers with its first business rule. Other code reaches it
  through its surface alone, so that move touches few callers.

When unsure whether a feature holds a business rule, give it the layers.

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
