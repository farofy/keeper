---
name: supply-chain
description: The rules of this repository for a scheduled watch over the packages it already ships. It reads the lock files, drops internal names with a script before any lookup, and reports only what is newly disclosed since the last run: a new CVE, a package on the CISA KEV list, or an advisory that a package turned malicious. Use when setting up or running a periodic dependency or advisory review, or when asked what in the shipped dependencies has newly become vulnerable. Not for adding or changing a CI scanner, which is security-scan, and not for adding a dependency.
---

# Supply chain

The CI scanners in `security-scan` read a change as it lands. They do not
tell you that a package you shipped a month ago turned malicious last
night, or that a quiet CVE moved onto the list of what attackers exploit.
This watch does. It runs on a schedule, reads the lock files, and reports
only what is new since the last run, so a daily report that finds nothing
is one empty line, not a wall of what you already know.

## What it reads

- The lock files that pin exact versions: `package-lock.json`,
  `pnpm-lock.yaml`, `yarn.lock`, `go.sum`, `Cargo.lock`, `poetry.lock`,
  `requirements.txt` with hashes, `Gemfile.lock`, `composer.lock`.
- `supply-chain.allow`, the config that names what is internal and must
  never leave the machine.
- The baseline of what was already reported, so a second run is quiet.

## The run

1. Build the list of packages and versions from the lock files.
2. Run the filter from `assets/go` over that list. It drops every internal
   name and keeps the public ones. No name reaches an external service
   until it has passed the filter.
3. Look up the public names for three things: a CVE published since the
   last run, membership of the CISA KEV list, and an advisory that the
   package or a version of it is malicious or was taken over.
4. Report only what is not already in the baseline. Each item links its
   advisory and says whether the project reaches the package or the
   vulnerable call, and how you know, the way `security-scan` does.
5. Write the new items into the baseline, in a commit of their own.
6. Say who receives the report. A watch that no one reads is off.

## Privacy

Only a public package name and a public version leave the machine. An
internal name, a private registry host, the name of the repository and the
identity of the user never do. This is not a sentence to remember, it is
the filter in `assets/go`: the list goes through the code, and only what
the code returns is looked up. A prose rule here was walked past twice,
which is why the gate is code and the code is tested.

## The filter

`assets/go/filter.go` reads `supply-chain.allow` and returns the names that
are safe to send and the names it held back. Copy both it and
`filter_test.go` into the repository that runs the watch. Configure:

- `InternalScopes`, the prefixes of your own packages, such as `@acme/` or
  `acme-`.
- `InternalRegistries`, the hosts that serve them, such as
  `npm.internal.acme.com`.
- `Allow`, the few public names a scope rule would otherwise hold back.

A name is held when it matches a scope or sits on an internal registry,
unless `Allow` lists it. Everything else is sent. The test plants an
internal name and a public one and fails if the internal name is ever
returned as safe to send.

## What to do with a finding

| Finding | Act |
|---|---|
| A package turned malicious, or a version was taken over | Treat it as an incident. Pin away from the bad version now, tell the user, and check whether it was installed or run |
| A CVE on the CISA KEV list | Act on it the same day. It is being exploited in the wild |
| A new CVE not on KEV | Follow `security-scan`: say whether the code is reached, then fix or record an exception |

Never report a package that the filter held back, even to say it has a
finding. The name itself is the thing that must not leave.
