# Rust

The compiler and Cargo hold most of the layout. Nothing outside the
toolchain is needed.

## One crate

A new service starts as one crate. One crate is enough while all of
these are true:

- There is one binary or one library.
- No feature has gained layers.
- No second binary shares the code.

```
Cargo.toml
src/
  main.rs            wiring
  order/
    mod.rs           the surface of the feature
    place_order.rs
    rules.rs         plain functions, tests beside them
    store.rs
  payment/
    mod.rs
  clock.rs
```

- A feature is a module folder. Its inner modules are private, and
  `mod.rs` exports the surface:

  ```rust
  mod place_order;
  mod store;

  pub(crate) use place_order::Orders;
  ```

- An item inside is `pub(super)` or `pub(crate)`, never a bare `pub`.

When `payment` reaches behind the surface, the build stops:

```
error[E0603]: module `store` is private
 --> src/payment/mod.rs:2:19
```

Call what `order/mod.rs` exports, or add the function to that surface. Do
not make the module `pub(crate)` to get through.

One crate cannot hold the rest. Every module can use every dependency of
the crate, so nothing stops a business rule from calling the database.
When that matters, split.

## A workspace

Split into crates when one of these is true:

- A feature has gained layers, and the build must keep its core from
  the database and the network.
- A second binary shares the code.
- The surface of a feature was opened twice to let another feature in.

```
Cargo.toml             [workspace], [workspace.lints], [workspace.metadata.layout]
crates/
  catalog/             a flat feature
  order/               the core of a feature with layers
  order-postgres/      an adapter of order
  order-http/          an adapter of order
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
| `feature` | A flat feature, rules and IO together behind a small `pub` surface | `feature` and `core` crates, crates outside the workspace |
| `core` | Types, business rules, use cases and the traits they call | `core` crates, and the outside crates that `core-allows` names |
| `adapter` | One technology behind a trait of a `core` crate | `feature` and `core` crates, crates outside the workspace |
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
| A crate other than `app` names an adapter | The layout test | `only the app crate depends on an adapter` |
| A crate names `app` | The layout test | `a crate depends on the app crate` |
| A crate has no kind | The layout test | `the crate has no kind` |
| An item is `pub` and no other crate can reach it | The `unreachable_pub` lint | ``unreachable `pub` item`` |

The compiler suggests `cargo add` for the first break. Do not follow it
in a `core` crate. Declare a trait in the `core` crate, implement it in
the adapter and build the adapter in `app`.

### The layout test

Copy `assets/rust/layout.rs` to `crates/app/tests/layout.rs`.
`cargo test --workspace` runs it. It uses the standard library alone and
reads `crates/*/Cargo.toml` as text. Each message of the test ends with
what to do.

- It reads `[dependencies]` and the dependencies of a target. It leaves
  `[dev-dependencies]` and `[build-dependencies]` alone, so the tests of
  a `core` crate may use an adapter.
- It reads a dependency written on one line, as a table and under another
  name with `package`. It does not see a rename made in
  `[workspace.dependencies]`.
- A crate outside `crates/` counts as outside the workspace.
- In a repository that exists, list each break of today in
  `crates/app/tests/layout-baseline.txt`, one `from -> to` a line. The
  test then fails only on a new break, and on a line that no longer
  applies.

## Names

- A crate is in kebab-case. An adapter ends with its technology:
  `order-postgres`.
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
`core` crate holds that, for the functions and types it lists:

```toml
disallowed-methods = [
    { path = "std::fs::write", reason = "a core crate does no IO, declare a trait here and write the file in an adapter" },
]
```

`cargo-deny` checks advisories, licenses and banned crates. It is a
separate tool, so ask before adding it.
