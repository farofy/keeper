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
    money/               used by several features, no business rule, no IO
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
  for what it does. It holds no business rule and does no IO.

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
| `shared` | The JDK without the entries of `CORE_BANS`, other packages of `shared` and the libraries in `CORE_ALLOWS` |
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
| `domain`, `application` or `shared` uses a library outside the JDK | The layout test | `uses a library outside the JDK` |
| `domain`, `application` or `shared` uses an entry of `CORE_BANS` | The layout test | `which does IO` |
| `application` uses another package of its own feature, such as `order.rows` | The layout test | `a type of its own feature outside domain and application` |
| `application` uses its own adapter | The layout test | `application uses its own adapter` |
| `domain` uses its own `application` or an adapter | The layout test | `domain uses its own` |
| `domain` or `application` uses another feature | The layout test | `uses another feature` |
| `shared` uses a feature | The layout test | `shared uses a feature` |
| A feature or `shared` uses a class of the base package | The layout test | `a feature uses the application root` |
| A package beside `domain` is named `app`, `service`, `services`, `usecase` or `usecases` | The layout test | `Rename the package to application` |
| The base package of the test holds no feature | The layout test | `so the test checked nothing` |
| The features lie one package below the test | The layout test | `so the test held none of their layers` |
| Every class lies under one package below the test, which looks like a base package and not like a feature | The layout test | `so the test seems to sit above the base package` |

For the breaks in `domain` and `application`, declare an interface in
`application`, implement it in an adapter and build the adapter in
`Application.java`. For a break in `shared`, move the code that needs
the library or the IO into an adapter.

### The layout test

Copy `assets/java/LayoutTest.java` to the base package under
`src/test/java` and change its `package` line. It needs
`com.tngtech.archunit:archunit-junit5` in test scope, beside JUnit 5.
Version 1.5.1 runs on JUnit 5.14. ArchUnit is a tool to add, so ask
first. The file holds a record, so the tests compile with Java 16 or
later. The test task of the build runs it, such as `mvn test`. Each
message of the first rule ends with what to do.

- The base package is the package of the test. A feature has layers when
  it has a `domain` package. The test applies the rules of the table to
  it. To a flat feature it applies one rule: other features use the types
  of its own package alone.
- The test holds the layer that calls `domain` under the name
  `application` alone. `UNHELD_NAMES` lists the other names it fails
  for beside `domain`. A package under another name counts as code
  outside the core, as an adapter does.
- `CORE_ALLOWS` at the top of the file lists the package prefixes of
  libraries that do no IO and that `domain` and `application` may use,
  such as `"org.jspecify.annotations."`. `APPLICATION_ALLOWS` lists the
  ones that `application` alone may use. `CORE_BANS` lists the packages
  and classes of the JDK that they and `shared` may not use. An entry
  that ends with a dot is a package. `CORE_BAN_EXCEPTIONS` lists the
  classes of a banned package that do no IO, such as `java.net.URI`.
- A class counts as part of the JDK when its name starts with `java.` or
  the runtime image holds it, so `javax.crypto.Mac` and
  `org.w3c.dom.Node` are no library. `CORE_BANS` covers `javax.sql`,
  `javax.net`, `javax.naming` and `com.sun.net` too.
- The test fails when its package holds no feature, and when it finds
  `domain` or `application` one package below a feature, because it then
  sits above the base package and held no layer. It also fails when
  every class lies under one package below it, that package has no
  `domain`, and it holds no class of its own or has two packages below
  it. A class in the
  package of the test or a `shared` package beside the feature turns
  that off. Both are a guess from the shape of the packages. One flat
  feature with two packages below it, alone in the application, fails
  until the class that wires it sits in the base package. A test that
  sits higher and still finds two packages beside each other gets
  through.
- It reads compiled classes of `src/main`, not source and not tests. A
  type that only an unused local variable names, a constant the compiler
  copied and an annotation kept in source alone leave no trace. A class
  of the JDK that `CORE_BANS` does not list gets through, such as
  `java.lang.System`, `java.io.PrintStream` and `java.util.Scanner`.
  A cast to a type leaves no trace either, as in `(Row) value`. A call
  on the value does.
- In a build with several modules, the test sees the classes on the test
  classpath of its own module.

### A repository that exists

Wrap the first two rules in `FreezingArchRule.freeze(...)`, so that a
circle of today does not keep the second rule red:

```java
static final ArchRule dependenciesPointInward = FreezingArchRule.freeze(classes().should(pointInward()));
```

Then add `src/test/resources/archunit.properties`:

```
freeze.store.default.path=src/test/resources/layout-baseline
```

Run the test once with
`-Darchunit.freeze.store.default.allowStoreCreation=true`, and commit the
folder it writes. The test then fails only on a new break. When a break
is fixed, the test takes it out of the store, so commit that change too.
Without a store, a frozen rule fails with
`Creating new violation store is disabled`.

The store keeps a circle with every use that forms it. When a use in a
frozen circle is added or removed, the second rule fails with that
circle again. Break the circle, or run the test once with
`-Darchunit.freeze.refreeze=true` and commit the store.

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
