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
    money.ts             used by several features, no business rule, no IO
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
  for what it does. It holds no business rule and does no IO. A component
  is not shared code, because React is a package.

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
| `shared` | Other files of `shared`, and the packages in `coreAllows` |
| Wiring | Everything |

### What holds it

| Break | Rule of the layout check |
|---|---|
| A feature imports a file of another feature that is not its `index.ts` and not in its `application` folder | `feature-reaches-behind-surface` |
| `domain` or `application` imports a package, also for a type alone | `core-imports-package` |
| `domain` or `application` imports a module of Node | `core-imports-node` |
| `domain` imports its own `application`, adapter or `index.ts` | `domain-leaves-domain` |
| `application` imports a file of its own feature outside `domain` and `application` | `application-leaves-core` |
| `domain` or `application` imports another feature | `core-imports-feature` |
| `shared` imports a feature | `shared-imports-feature` |
| `shared` imports a package, also for a type alone | `shared-imports-package` |
| `shared` imports a module of Node | `shared-imports-node` |
| A feature or `shared` imports the wiring | `feature-imports-wiring` |
| An import of `domain`, `application` or `shared` does not resolve, such as a package that is not installed | `import-not-resolved` |
| An import of a feature or of `shared`, written as a path or an alias, does not resolve, such as `@/features/order` where the tsconfig declares no `@/*` | `alias-not-resolved` |
| A `domain` folder lies one folder below a feature, as in `features/sales/quote/domain` | `layer-below-feature` |
| A file directly under `features/` imports more than the `index.ts` or the `application` folder of a feature | `file-outside-feature` |
| A folder beside `domain` is named `app`, `service`, `services`, `usecase`, `usecases`, `use-case` or `use-cases` | `layer-not-named` |
| Two features import each other | `feature-cycle` |

For the breaks in `domain` and `application`, declare a type in
`application`, implement it in an adapter and build the adapter in the
wiring. For a break in `shared`, move the code that needs the package or
the module into an adapter.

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
  `shared/`, `"src/"` as copied. `"src"` and `"./src/"` name the same
  folder. The rules go by path under it. When
  `features/` under `root` holds no folder, the check stops with
  `so the check would pass every file`. Run `depcruise` at the root of
  the repository, because it reads `root` from there.
- A feature has layers when it has a `domain` or an `application` folder.
  A flat feature gets one rule: other features import its `index.ts`
  alone. A feature is a folder directly under `features/`. The check
  does not read a folder that groups features, and `layer-below-feature`
  fails for one that holds a feature with a `domain` folder. A flat
  feature with a folder named `domain` one folder down fails it too.
  Flat features in a group folder are read as one flat feature, so no
  rule holds what they import from each other.
- The check holds the layer that calls `domain` under the name
  `application` alone. A folder under another name counts as code
  outside the core, as an adapter does.
- `coreAllows` at the top of the file lists the packages that do no IO
  and that `domain`, `application` and `shared` may import, such as
  `"zod"`. An entry covers the types of the package under `@types/`.
- Install the packages before the check runs. An import that does not
  resolve has no path for a rule to match. `import-not-resolved` fails
  for it in `domain`, `application` and `shared`. Elsewhere in a
  feature a package may stay unresolved, such as a virtual module of the
  bundler. `alias-not-resolved` fails for an import that starts with a
  dot, `@/`, `~/` or `#/`, or that names `features/` or `shared/`. When
  the alias sits in another file, such as `tsconfig.app.json`, name that
  file in `options.tsConfig` at the bottom of the config.
- It does not read test files, `*.test.ts` and `*.spec.ts`, with or
  without the `x`. A file in `__tests__` without `.test` or `.spec` in
  its name is read as code of the feature.
- A file under `root` outside `features/` and `shared/` counts as
  wiring, also an image under `assets/`. Put an asset that features
  share under `shared/`.
- It reads imports. A path inside `import.meta.glob` is not one. A
  global such as `fetch` or `localStorage` needs no
  import and gets through. So does JSX, so keep `.tsx` files out of
  `domain` and `application`.
- `feature-cycle` sees two features that import each other through
  `index.ts`, or through `application` on both sides. A circle that
  mixes the two gets through. So does one where an adapter of each
  feature imports the `application` folder of the other.

### A repository that exists

```
depcruise-baseline src
depcruise src --ignore-known --output-type err-long
```

The first command writes `.dependency-cruiser-known-violations.json` with
each break of today. Commit it. The second then fails only on a new
break. When a break is fixed, it prints that the file has a stale line.

Version 18.9 does not apply the file to `feature-cycle`, so a circle
between features stays red. Break the circle first, or set the
`severity` of `feature-cycle` to `"warn"` until it is gone.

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
