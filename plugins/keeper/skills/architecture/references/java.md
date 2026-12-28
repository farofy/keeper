# Java

The compiler holds one part of the layout: a class that is not `public`
cannot be used from another package. A test with ArchUnit holds the rest.

## The tree

```
pom.xml
src/main/java/com/example/shop/
  Application.java       wiring
  order/                 a feature
    domain/              types and business rules
    application/         use cases and the interfaces they call
    adapter/
      postgres/          one technology behind one interface
  catalog/               a flat feature, one package
    Catalog.java         public, the surface
    Prices.java          not public, only catalog can use it
  shared/
    clock/               used by several features, holds no business rule
src/test/java/com/example/shop/
  LayoutTest.java
  catalog/
    CatalogTest.java
```

- The compiler does not stop two features that use each other. The layout
  test does.
- Wiring sits in the base package, in `Application.java`. It builds the
  parts and hands them to the features.
- A package that several features use sits under `shared` and is named
  for what it does.

## A feature with layers

The core of the feature is `domain` and `application`. Another feature
uses types of `application` and nothing else, so a result that another
feature needs is a type in `application`. The core uses no other
feature. It declares what it needs from one as an interface in
`application`, and an adapter of its own uses the other feature.

| Package | May use |
|---|---|
| `domain` | The JDK without the entries of `CORE_BANS`, and `shared` |
| `application` | The same, and its own `domain` |
| `adapter` | Its own feature, the surface of other features, and any library |
| The base package | Everything |

A class that carries an annotation of a framework, such as a web
controller, a persistence entity or a configuration class, is an adapter.
The type in `domain` and the persistence entity are two classes.

### What holds it

| Break | Held by | The message has |
|---|---|---|
| Another feature uses a type that is not `public` | The compiler | `is not public in` |
| Two features use each other | The layout test | `Cycle detected` |
| A feature uses the `domain` or an `adapter` of another feature | The layout test | `a feature reaches into the` |
| A feature uses a package behind a flat feature | The layout test | `a feature reaches behind the surface of another feature` |
| `domain` or `application` uses a library outside the JDK | The layout test | `uses a library outside the JDK` |
| `domain` or `application` uses an entry of `CORE_BANS` | The layout test | `which does IO` |
| `application` uses its own adapter | The layout test | `application uses its own adapter` |
| `domain` uses its own `application` or an adapter | The layout test | `domain uses its own` |
| `domain` or `application` uses another feature | The layout test | `uses another feature` |
| `shared` uses a feature | The layout test | `shared uses a feature` |
| A feature or `shared` uses a class of the base package | The layout test | `a feature uses the application root` |

For the breaks in `domain` and `application`, declare an interface in
`application`, implement it in an adapter and build the adapter in
`Application.java`.

### The layout test

Copy `assets/java/LayoutTest.java` to the base package under
`src/test/java` and change its `package` line. It needs
`com.tngtech.archunit:archunit-junit5` in test scope, beside JUnit 5.
Version 1.5.1 runs on JUnit 5.14. ArchUnit is a tool to add, so ask
first. The test task of the build runs it, such as `mvn test`. Each
message of the first rule ends with what to do.

- The base package is the package of the test. A feature has layers when
  it has a `domain` package. The test applies the rules of the table to
  it. To a flat feature it applies one rule: other features use the types
  of its own package alone.
- `CORE_ALLOWS` at the top of the file lists the package prefixes of
  libraries that do no IO and that `domain` and `application` may use,
  such as `"org.jspecify.annotations."`. `APPLICATION_ALLOWS` lists the
  ones that `application` alone may use. `CORE_BANS` lists the packages
  and classes of the JDK they may not use. An entry that ends with a dot
  is a package.
- It reads compiled classes of `src/main`, not source and not tests. A
  type that only an unused local variable names, a constant the compiler
  copied and an annotation kept in source alone leave no trace. A class
  of the JDK that `CORE_BANS` does not list gets through.
- In a build with several modules, the test sees the classes on the test
  classpath of its own module.

### A repository that exists

Wrap the first rule in `FreezingArchRule.freeze(...)`, and add
`src/test/resources/archunit.properties`:

```
freeze.store.default.path=src/test/resources/layout-baseline
```

Run the test once with
`-Darchunit.freeze.store.default.allowStoreCreation=true`, and commit the
folder it writes. The test then fails only on a new break. When a break
is fixed, the test takes it out of the store, so commit that change too.
Without a store, a frozen rule fails with
`Creating new violation store is disabled`.

## A flat feature

A flat feature is one package under the base package. Its `public` types
are its surface. Every other type has no modifier, so another feature
that uses it does not compile:

```
Prices is not public in com.example.shop.catalog; cannot be accessed from outside package
```

## Spring Boot

- Spring finds a bean, an entity and a repository interface that are not
  `public`, so the surface rule holds as it is. The class with
  `@SpringBootApplication` sits in the base package.
- `domain` carries no annotation. `application` may carry `@Service` and
  `@Transactional`, and nothing else of Spring. That is the one exception
  to the rule on annotations above. Set it in the layout test, and leave
  `CORE_ALLOWS` and the classes as they are:

  ```java
  static final List<String> APPLICATION_ALLOWS =
          List.of("org.springframework.stereotype.", "org.springframework.transaction.annotation.");
  ```

- An adapter with `@Component` implements an interface of `application`,
  and Spring passes it in.
- ArchUnit 1.5.1 runs on the JUnit 6.1 that Spring Boot 4.2 brings.

## Names

- A package is lowercase, singular and one word: `order`, `postgres`.
- One top-level type a file, named for the type: `PlaceOrder.java`.
- A use case is named for what it does, `PlaceOrder`. An interface is
  named for its role, `OrderStore`, and sits in `application` beside the
  use case that calls it.
- An adapter is named for its technology: `PostgresOrderStore` in
  `adapter.postgres`.
- A test is named for its class, `PlaceOrderTest`, and sits in the same
  package under `src/test/java`.

## Static analysis

```
mvn verify
```

Turn on the warnings of `javac` and let one fail the build: `-Xlint:all`
in `compilerArgs` and `failOnWarning` set to `true` for
`maven-compiler-plugin`, or `-Xlint:all -Werror` in another build.

A formatter, Error Prone, Checkstyle and SpotBugs are separate tools. Use
them when the repository already runs them, and ask before adding one.
