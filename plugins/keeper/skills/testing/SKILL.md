---
name: testing
description: The rule of this repository for unit tests of code that calls a store, a client or another feature through an interface. It says to check the result and the state a fake holds, and not which methods were called. Use before writing or reviewing unit tests in a language with a mock library, such as Mockito, Vitest, Jest or Sinon, and when a refactor breaks tests although the behavior is the same.
---

# Testing

A test holds what the code does for its caller. A test that asserts which
methods were called, how often or in which order holds how the code does
it. It breaks on a refactor that changes nothing for the caller, and people
learn to edit the test until it is green again.

## A fake in place of a mock

For an interface with a few methods that the code under test calls, write a
fake: a small class in the test file that keeps its state in memory. The
next section names the interfaces that get no fake.

```ts
class MemoryAccounts implements Accounts {
  constructor(readonly cents: Map<string, number>) {}
  async balance(id: string) {
    return this.cents.get(id) ?? 0;
  }
  async withdraw(id: string, amount: number) {
    this.cents.set(id, (await this.balance(id)) - amount);
  }
}

await payOut.run("account-1", 300);
expect(accounts.cents.get("account-1")).toBe(700);
```

- Check the value returned, the error, and the state the fake holds
  afterwards.
- Do not assert that a read was called or was not called, such as
  `balance` or `find`. A read leaves nothing behind for the caller.
- For an effect that leaves no state, such as an email, the fake keeps a
  list of what was sent. Check the list.
- For a failure, the fake throws. Then check what is left: a withdrawal
  that fails sends no payment. This also holds an order of steps that
  matters, without a check on the order of the calls.
- Assert a number of calls only when the number is the rule, such as a
  retry that stops after 4 attempts. This holds for a read too, when the
  code under test is there to keep that number down: a cache asks the
  store once for a key. That a client bills each call is no reason to
  count its calls in the tests of every caller.

## Where a fake does not fit

- An interface that holds queries to a database, such as a MyBatis mapper
  or a Spring Data repository, is used as it is, on the test database the
  project already has. A fake or a mock of it skips the query, and the
  fault often sits there. When the project has no test database, say so
  and ask before you add one. Never run a test on a database that holds
  real data.
- An interface with many methods, of which the code calls one or two, gets
  a mock that only returns values. Do not write out methods the code never
  calls. When the code changes something through it, check the argument of
  that one call.

## Where a mock stays

- A test file that already works with mocks keeps them. New tests in it
  leave out the asserts on reads, on counts and on order, except a count
  that is the rule.
- A class of a library that has no interface and no test double of its own
  may be mocked. Keep that in the test of the adapter that uses it.
