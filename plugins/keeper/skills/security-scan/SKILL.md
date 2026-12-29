---
name: security-scan
description: The rules of this repository for the security scanners in CI. They say which scanner finds a leaked secret, insecure code, a vulnerable dependency or a misconfigured Dockerfile or Terraform file, how to pin it, which finding blocks a merge and how to record an exception. Use when adding or changing a security scan in a pipeline, when a scan fails or someone wants to ignore a finding, and when a secret has leaked.
---

# Security scan

A scanner that reads nothing reports no finding, and the build is green.
This file says which scans run, what fails the build, and how to show that
a green scan read the code. `/security-review` reads one change for flaws
that no scanner rule describes. It does not replace a scan, and a scan does
not replace it.

## The scans

| Scan | Tool | Runs when the repository has |
|---|---|---|
| Secrets | gitleaks | Always |
| Insecure code | Semgrep with `p/default` | Code in a language Semgrep reads |
| Dependencies | Trivy `fs` | A lockfile |
| Configuration | Trivy `config` | A Dockerfile, Terraform or Kubernetes files |
| Go calls | govulncheck | A `go.mod` |
| Image | Trivy `image` | A pipeline that builds an image |

Leave out a scan whose condition the repository does not meet. Keep a
scanner the repository already runs for the same question. Ask before
adding a tool the user did not ask for.

`references/commands.md` holds the command of each scan, the versions and
the faults that let a scan pass without reading the code. Read it before
you add or change a scan.

## Rules

- Each scan fails the build with its own exit code. No `allow_failure`,
  `continue-on-error` or `|| true`.
- An image is pinned by version and digest, a GitHub Action by its full
  commit SHA, and a binary by version and checksum. A tag can be pushed
  again. No script is piped from `curl` into a shell.
- A version moves in a change of its own.
- The scans run on every pull request, and every day on the default
  branch. A vulnerability published after the last push fails no pull
  request. Ask the user who receives the daily failure.
- A new scan is proved before it is reported as done. Plant the fault it
  exists to find on a branch that is never pushed, watch the scan fail,
  then take the fault out. Where nothing can be run, give the command and
  the output to expect.

## What blocks a merge

| Finding | Build |
|---|---|
| Any secret | Fails |
| High or Critical in Trivy, `ERROR` in Semgrep, any call govulncheck reports | Fails |
| Any Semgrep finding in Rust code, for which `p/default` has no `ERROR` rule | Fails |
| Medium or Low in Trivy, `WARNING` or `INFO` in Semgrep for other languages | Passes |

A High or Critical finding with no fix yet still fails, so
`--ignore-unfixed` is not used.

## When a scan fails

1. Read the finding. Say whether the project reaches the vulnerable code or
   package, and how you know.
2. Fix it: move the dependency to a fixed version, change the code or
   rebuild on a patched base image.
3. When no fix is possible now, or the finding is wrong, ask the user
   before you record an exception. An exception names a ticket and an end
   date, and covers one finding. Never lower the severity, turn the scan
   off or exclude a folder to get a green build.

| Tool | Where the exception goes |
|---|---|
| Trivy, a vulnerability | `.trivyignore` in the folder the command runs in, with the ticket and the reason on the line above: `CVE-2026-1234 exp:2026-12-31`. The finding fails the build again from that date on, counted in UTC |
| Trivy, a configuration finding | An entry in `.trivyignore.yaml`, as below. A line in `.trivyignore` turns the finding off in every file |
| Semgrep | `nosemgrep: <rule-id>` in a comment on the line, with the ticket. This comment stays in a repository that otherwise carries none |
| gitleaks | The fingerprint of the finding in `.gitleaksignore`, for a false positive or for a secret that its issuer has already revoked |

```yaml
misconfigurations:
  - id: AWS-0028
    paths:
      - runner/instance.tf
    expired_at: 2026-12-31
    statement: ABC-123, the old agent cannot read IMDSv2
```

- `paths` holds the one file, written as the report prints it, with no
  `*`. An entry without `paths`, or with that key misspelled, turns the
  finding off in every file and prints no warning.
- `expired_at` has no quotes. With quotes Trivy stops with an error. The
  finding fails the build again from that date on, counted in UTC.
- Trivy reads this file only with `--ignorefile .trivyignore.yaml`.
- Run the scan again and check that only the finding of that file is gone.

## A leaked secret

A secret that was pushed is public to everyone who fetched it. A new commit
or a rewritten history does not take it back.

1. Tell the user which secret it is and where it sits, never its value. Its
   owner revokes it at the issuer and creates a new one. This comes before
   any change to the code.
2. Take the secret out of the code, and read it from the environment or a
   secret manager.
3. Ask the user to check the issuer's log for use of the secret since the
   push.
4. Record the fingerprint in `.gitleaksignore` once the secret is revoked.
   Rewriting the history is a decision of the user.

The value never appears in a reply, a commit, a pull request or a log,
which is why gitleaks runs with `--redact`.

Trivy has no such flag. In its table and its JSON, `trivy config` prints
the lines of a resource it flags, so a password in that resource reaches
the log of the build. Treat it as a leaked secret, and do not copy those
lines into a reply.
