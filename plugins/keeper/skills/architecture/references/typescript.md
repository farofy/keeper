# TypeScript and React

The compiler holds no part of the layout: a file can import every name
another file exports. `dependency-cruiser` holds the layout, and `tsc`
with `strict` holds the types.

## The tree

```
package.json
tsconfig.json
.dependency-cruiser.cjs
src/
  app.tsx                wiring
  features/
    order/               a feature
      index.ts           the surface
      domain/            types and business rules
      application/       use cases and the types they call through
      adapter/           order-form.tsx, http-order-store.ts
    catalog/             a flat feature
      index.ts           the surface
      prices.ts
      prices.test.ts
      price-tag.tsx      exports PriceTag
  shared/
    money.ts             used by several features, holds no business rule
```

- A feature is one folder under `src/features/`. Its `index.ts` is its
  surface and exports what other code may use. Another feature imports
  the folder, as in `from "../catalog"`, and no file behind it.
- Wiring is every file of `src/` outside `features/` and `shared/`: the
  entry point, the routes and the providers. It builds the parts and
  hands them to the features. A route file calls a feature and holds no
  rule. It is wiring here, though the table of the skill lists a route
  as an adapter.
- A file that several features use sits under `src/shared/` and is named
  for what it does.

## A feature with layers

The core of the feature is `domain` and `application`. The `index.ts`
is the surface, with or without layers, so callers do not change when a
flat feature gains them.
A component or a hook is an adapter, because React is a package.
The core imports no other feature. It declares what it needs from one as
a type in `application`, and an adapter of its own imports the other
feature.

| Folder | May import |
|---|---|
| `domain` | Its own folder, `shared`, and the packages in `coreAllows` |
| `application` | The same, and its own `domain` |
| `adapter` | Its own feature, the `index.ts` or the `application` folder of other features, and any package |
| Wiring | Everything |

### What holds it

| Break | Rule of the layout check |
|---|---|
| A feature imports a file of another feature that is not its `index.ts` and not in its `application` folder | `feature-reaches-behind-surface` |
| `domain` or `application` imports a package, also for a type alone | `core-imports-package` |
| `domain` or `application` imports a module of Node | `core-imports-node` |
| `domain` imports its own `application`, adapter or `index.ts` | `domain-leaves-domain` |
| `application` imports its own adapter or `index.ts` | `application-leaves-core` |
| `domain` or `application` imports another feature | `core-imports-feature` |
| `shared` imports a feature | `shared-imports-feature` |
| A feature or `shared` imports the wiring | `feature-imports-wiring` |
| Two features import each other | `feature-cycle` |

For the breaks in `domain` and `application`, declare a type in
`application`, implement it in an adapter and build the adapter in the
wiring.

### The layout check

Copy `assets/typescript/dependency-cruiser.cjs` to
`.dependency-cruiser.cjs` at the root. It needs `dependency-cruiser` as a
dev dependency. That is a tool to add, so ask first. Version 18.9 reads
TypeScript 7.1 and later, and TypeScript before 7. Add a script that CI
runs:

```
depcruise src --output-type err-long
```

`err-long` prints the comment of the rule, which says what to do.

- `root` at the top of the file is the folder that holds `features/` and
  `shared/`, `"src/"` as copied. The rules go by path under it, so with
  the wrong `root` every file passes.
- A feature has layers when it has a `domain` or an `application` folder.
  A flat feature gets one rule: other features import its `index.ts`
  alone.
- `coreAllows` at the top of the file lists the packages that do no IO
  and that `domain` and `application` may import, such as `"zod"`.
- It does not read test files, `*.test.ts` and `*.spec.ts`, with or
  without the `x`.
- It reads imports. A global such as `fetch` or `localStorage` needs no
  import and gets through. So does JSX, so keep `.tsx` files out of
  `domain` and `application`.
- `feature-cycle` sees two features that import each other through
  `index.ts`, or through `application` on both sides. A circle that
  mixes the two gets through.

### A repository that exists

```
depcruise-baseline src
depcruise src --ignore-known --output-type err-long
```

The first command writes `.dependency-cruiser-known-violations.json` with
each break of today. Commit it. The second then fails only on a new
break. When a break is fixed, it prints that the file has a stale line.

## A flat feature

A flat feature keeps its files in its own folder, beside its `index.ts`,
with no `domain`, `application` or `adapter` folder.

## Next.js

- `src/app/` is wiring. A route file, `proxy.ts` and a file with
  `"use server"` call a feature and hold no rule. The page passes a
  server action to a client component as a prop, because a feature does
  not import the wiring.
- In a repository with `app/` at the root, put `features/` and `shared/`
  beside it, set `root` to `""` and run `depcruise app features shared`.
- `tsc --noEmit` reads the route types under `.next/types`. Run
  `next typegen` before it, or a route that was removed fails the type
  check.

## Names

- Files and folders are in kebab-case: `place-order.ts`. A component file
  too: `order-form.tsx` exports `OrderForm`.
- A feature folder is singular: `order`.
- A use case is named for what it does, `placeOrder`. A type that the
  core calls through is named for its role, `OrderStore`, and sits in
  `application` beside the use case that calls it.
- An adapter is named for its technology: `http-order-store.ts`.
- A test sits beside the file it tests: `place-order.test.ts`.

## Static analysis

```
tsc --noEmit
```

In `tsconfig.json`, set `"strict": true`,
`"noUncheckedIndexedAccess": true`, `"noImplicitReturns": true` and
`"noFallthroughCasesInSwitch": true`.

ESLint and a formatter are separate tools. Use them when the repository
already runs them, and ask before adding one.
