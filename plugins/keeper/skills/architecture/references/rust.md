# Rust

The compiler and Cargo hold most of the layout. Nothing outside the
toolchain is needed.

## A workspace

A new service starts as a workspace. A crate boundary is what keeps a
core from the database and the network, so a feature is a `core` crate
and one `adapter` crate for each technology.

```
Cargo.toml             [workspace], [workspace.lints], [workspace.metadata.layout]
crates/
  catalog/             a flat feature
  order/               the core of a feature with layers
  order-postgres/      an adapter of order
  order-http/          an adapter of order
  money/               shared by several features
  app/                 the binary
    tests/layout.rs
```

Each crate names its kind in its own `Cargo.toml`:

```toml
[package.metadata.layout]
kind = "core"

[lints]
workspace = true
```

| Kind | Holds | May depend on |
|---|---|---|
| `feature` | A flat feature, its records and its IO together behind a small `pub` surface | `feature`, `core` and `shared` crates, crates outside the workspace |
| `core` | Types, business rules, use cases and the traits they call | `shared` crates, and the outside crates that `core-allows` names |
| `adapter` | One technology behind a trait of a `core` crate | `feature`, `core` and `shared` crates, crates outside the workspace |
| `shared` | Code that several features use and that holds no business rule | `shared` crates, and the outside crates that `core-allows` names |
| `app` | The binary. It builds the adapters and hands them to the use cases | Everything |

`core-allows` sits in the root `Cargo.toml` and lists the outside crates
that do no IO:

```toml
[workspace.metadata.layout]
core-allows = ["thiserror"]
```

### What holds it

| Break | Held by | The message begins |
|---|---|---|
| A `core` crate uses its adapter without naming it as a dependency | The compiler | `error[E0432]: unresolved import` |
| A `core` crate names its adapter as a dependency | Cargo | `error: cyclic package dependency` |
| A `core` crate names a database driver or another outside crate | The layout test | `a core crate depends on a crate outside the workspace` |
| A `core` crate names a `feature` crate | The layout test | `a core crate depends on a flat feature crate` |
| A `core` crate names the `core` crate of another feature | The layout test | `a core crate depends on the core crate of another feature` |
| A `shared` crate names a crate of a feature | The layout test | `a shared crate depends on a crate of a feature` |
| A `shared` crate names an outside crate that `core-allows` does not name | The layout test | `a shared crate depends on a crate outside the workspace` |
| A crate other than `app` names an adapter | The layout test | `only the app crate depends on an adapter` |
| A crate names `app` | The layout test | `a crate depends on the app crate` |
| Features depend on each other in a circle through their adapters | The layout test | `these features depend on each other in a circle` |
| An adapter names several `core` crates and its name starts with none of them | The layout test | `the adapter depends on several core crates` |
| A crate has no kind | The layout test | `the crate has no kind` |
| A `core` crate names a member that has no kind | The layout test | `a core crate depends on a member of the workspace that has no kind` |
| A `shared` crate names a member that has no kind | The layout test | `a shared crate depends on a member of the workspace that has no kind` |
| No member of the workspace is a `feature` or a `core` crate | The layout test | `so the test checked nothing` |
| An item is `pub` and no other crate can reach it | The `unreachable_pub` lint | ``unreachable `pub` item`` |

The compiler suggests `cargo add` for the first break. Do not follow it
in a `core` crate. Declare a trait in the `core` crate, implement it in
the adapter and build the adapter in `app`. That holds for another
feature too: the adapter depends on its crate, and a type both need goes
in a `shared` crate.

### The layout test

Copy `assets/rust/layout.rs` to `crates/app/tests/layout.rs`.
`cargo test --workspace` runs it. It uses the standard library alone. It
runs `cargo metadata --no-deps --offline` and reads the members of the
workspace from the answer, so it sees what cargo sees. Each message of
the test ends with what to do.

- Every member of the workspace is read, wherever its folder lies, so
  `crates/billing/core` and `tools/db` are checked and each needs a
  kind. A crate that is no member counts as outside the workspace. A
  crate of tools, such as `xtask`, takes the kind `app`. No rule holds
  what an `app` crate depends on, and no other crate may depend on it.
- It fails when it finds no `feature` and no `core` crate, because it
  then checked nothing.
- It fails with the message of cargo when cargo refuses a manifest.
- It reads `[dependencies]` and the dependencies of a target. It leaves
  `[dev-dependencies]` and `[build-dependencies]` alone, so the tests of
  a `core` crate may use an adapter.
- A dependency under another name counts by the name of its package,
  also when `[workspace.dependencies]` makes the rename.
- It prints each circle once, by the shortest way round, so a listed
  circle does not hide a new one.
- An adapter belongs to the `core` crate it names. When it names
  several, it belongs to the one its own name starts with, so
  `order-pricing` is an adapter of `order`.
- In a repository that exists, list each break of today in
  `crates/app/tests/layout-baseline.txt`, one `from -> to` a line. A
  circle is one line, as the test prints it. The test then fails only
  on a new break, and on a line that no longer applies.

## One crate

One crate is enough while all of these are true:

- There is one binary or one library.
- Every feature is flat.
- No second binary shares the code.

```
Cargo.toml
src/
  main.rs            wiring
  catalog/
    mod.rs           the surface of the feature
    prices.rs
    store.rs
  note/
    mod.rs
  clock.rs
```

- A feature is a module folder. Its inner modules are private, and
  `mod.rs` exports the surface:

  ```rust
  mod prices;
  mod store;

  pub(crate) use prices::Prices;
  ```

- An item inside is `pub(super)` or `pub(crate)`, never a bare `pub`.

When `note` reaches behind the surface, the build stops:

```
error[E0603]: module `store` is private
 --> src/note/mod.rs:2:21
```

Call what `catalog/mod.rs` exports, or add the function to that surface.
Do not make the module `pub(crate)` to get through.

One crate cannot hold the rest. Every module can use every dependency of
the crate, so nothing stops a business rule from calling the database. A
feature that gains the layers moves to a workspace. So does the code when
the surface of a feature was opened twice to let another feature in.

## Names

- A crate is in kebab-case. An adapter starts with its feature and ends
  with its technology: `order-postgres`.
- Modules and files are in snake_case and types in UpperCamelCase. The
  compiler warns on both.
- A trait is named for its role, `OrderStore`. The type that implements
  it names the technology first, `PgOrderStore`.

## Static analysis

```
cargo fmt --all --check
cargo clippy --workspace --all-targets -- -D warnings
cargo test --workspace
```

```toml
[workspace.lints.rust]
unsafe_code = "forbid"
unreachable_pub = "warn"
```

A rule of the repository about one function or type goes in `clippy.toml`
at the root, with the fix as its reason:

```toml
disallowed-methods = [
    { path = "std::env::var", reason = "read configuration in the app crate and pass it in" },
]
```

A `clippy.toml` inside one crate holds for that crate alone. The layout
test reads manifests, so it cannot see a `core` crate that reads a file
or opens a socket through the standard library. A `clippy.toml` in the
`core` crate holds that, for the functions and types it lists. A
`shared` crate does no IO either and takes the same file:

```toml
disallowed-methods = [
    { path = "std::fs::write", reason = "a core crate does no IO, declare a trait here and write the file in an adapter" },
]
```

`cargo-deny` checks advisories, licenses and banned crates. It is a
separate tool, so ask before adding it.
