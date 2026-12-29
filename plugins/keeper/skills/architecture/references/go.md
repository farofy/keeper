# Go

The compiler holds part of the layout: an `internal` folder, and no
import cycle. A test holds the rest. Nothing outside the standard library
is needed.

## The tree

```
go.mod
cmd/
  shop/
    main.go            wiring
internal/
  order/               a feature
    domain/            types and business rules
    application/       use cases and the interfaces they call
    adapter/
      postgres/        one technology behind one interface
  catalog/             a flat feature, one package
    catalog.go
    catalog_test.go
    internal/
      prices/          only catalog can import it
  shared/
    money/             used by several features, no business rule, no IO
  archtest/
    arch_test.go
```

- Two packages that import each other do not build:
  `import cycle not allowed`.
- A package that several features use sits under `internal/shared/` and
  is named for what it does. It holds no business rule and does no IO.

## A feature with layers

The core of the feature is `domain` and `application`. Another feature
imports `application` and nothing else. The core imports no other
feature. It declares what it needs from one as an interface in
`application`, and an adapter of its own calls the other feature.

| Package | May import |
|---|---|
| `domain` | The standard library without the packages in `coreBans`, and `shared` |
| `application` | The same, and its own `domain` |
| `adapter` | Its own feature, the surface of other features, and any module |
| `shared` | The same as `domain`, and no feature |
| `cmd` | Everything |

### What holds it

| Break | Held by | The message begins |
|---|---|---|
| A feature imports the `domain` or an `adapter` of another feature | The layout test | `a feature reaches into another feature's` |
| A feature imports a package behind a flat feature that is not under `internal/` | The layout test | `a feature reaches behind the surface of another feature` |
| `domain`, `application` or `shared` imports a module outside the standard library | The layout test | `imports a module outside the standard library` |
| `domain`, `application` or `shared` imports a package that `coreBans` covers, such as `database/sql`, `net/http` or `os` | The layout test | `which does IO` |
| `domain`, `application` or `shared` imports a package of the module that is no feature and not under `shared`, such as `pkg/db` | The layout test | `which lies outside the features and internal/shared` |
| `application` imports its own adapter | The layout test | `application imports its own adapter` |
| `domain` imports its own `application` or an adapter | The layout test | `domain imports its own` |
| `domain` or `application` imports another feature | The layout test | `imports another feature` |
| `shared` imports a feature | The layout test | `shared imports a feature` |
| Features import each other in a circle, also through their adapters | The layout test | `these features import each other in a circle` |
| The test finds no feature | The layout test | `so the test checked nothing` |

For the breaks in `domain` and `application`, declare an interface in
`application`, implement it in an adapter and build the adapter in `cmd`.
For the ones in `shared`, move the code that does IO into an adapter.

### The layout test

Copy `assets/go/arch_test.go` to `internal/archtest/arch_test.go`.
`go test ./...` runs it. It reads the imports of every Go file that is
not a test with `go/parser`. Each message of the test ends with what to
do.

- The folder that holds the `internal/` of the test is the root of the
  layout, also when `go.mod` sits above it, as in
  `services/shop/internal/archtest/`. The test fails when it finds no
  feature under that `internal/`.
- A feature has layers when it has a `domain` package. The test applies
  the rules of the table to it. To a flat feature it applies one rule:
  other features import its root package alone.
- `coreAllows` at the top of the file lists the modules that do no IO and
  that `domain`, `application` and `shared` may import. `coreBans` lists
  the packages of the standard library they may not import. An entry
  covers the packages under it, so `net` covers `net/http`.
  `coreBanExceptions` lists the packages under an entry that do no IO,
  such as `net/url`.
- In a repository that exists, list each break of today in
  `internal/archtest/baseline.txt`, one `from -> to` a line. A circle
  is one line, as the test prints it. The test then fails only on a new
  break, and on a line that no longer applies.
- It skips test files, `vendor`, `testdata`, folders that start with a
  dot, and every folder outside `internal/`.
- It reads imports and not calls. A package of the standard library that
  `coreBans` does not cover gets through, such as `time`, `log` and
  `fmt`.

Do not replace the parser with `go list`. The test cache would not see
the files that `go list` reads, and a cached `ok` would hide a new break.

## A flat feature

- A flat feature is one package under `internal/`. Its exported names
  are its surface.
- When the package grows too large, a helper package goes under
  `internal/<feature>/internal/`. Another feature that imports it does
  not build:

  ```
  use of internal package example.com/shop/internal/catalog/internal/prices not allowed
  ```

## Names

- A package is lowercase, singular and one word: `order`, `postgres`.
- Files are in snake_case: `place_order.go`.
- A type does not repeat its package. The technology comes from the
  package name: `postgres.OrderStore`, not `PostgresOrderStore`.
- An interface is named for its role, `OrderStore`, and sits in
  `application` beside the use case that calls it.
- A test sits beside the code it tests.

## Static analysis

```
gofmt -l .
go vet ./...
go test -race ./...
```

`staticcheck` and `golangci-lint` are separate tools. Use them when the
repository already runs them, and ask before adding one.
