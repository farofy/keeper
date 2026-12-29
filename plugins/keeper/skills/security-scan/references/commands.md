# Commands of the scans

The commands run in any CI. Each one ends with a code other than 0 when it
finds something that blocks a merge.

## Versions

Read from the registries on 2026-12-29.

| Tool | Version | Pin |
|---|---|---|
| gitleaks | 8.30.1 | `zricethezav/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f` |
| Semgrep | 1.190.0 | `semgrep/semgrep:1.190.0@sha256:7addb2e70ff1a67e571b3b5ace219c6148b3cb0ba533008a6e1cf5d6ef164402` |
| Trivy | 0.77.0 | `aquasec/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36` |
| govulncheck | 1.11.0 | `golang.org/x/vuln/cmd/govulncheck@v1.11.0`. The Go checksum database refuses a version whose content changed |

For a newer version, read its digest with
`docker buildx imagetools inspect <image>:<tag>`. Never write a digest from
memory. Trivy 0.69.4 and the tags of `trivy-action` before 0.35.0 were
replaced with malware (CVE-2026-33634), which is why a tag alone is not a
pin.

The gitleaks and Trivy images start the tool as their entry point. A CI
that runs a shell script in the image needs that entry point cleared, as in
`entrypoint: [""]` on GitLab.

## Secrets

```bash
set -euo pipefail
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "This clone is shallow, so gitleaks would miss older commits. Fetch the whole history, then run the scan again."
  exit 1
fi
scan_log="$(mktemp)"
gitleaks git --redact --verbose --no-banner --no-color --log-opts="--full-history --remerge-diff HEAD" . 2>&1 | tee "$scan_log"
if grep --quiet --fixed-strings "stderr is not empty" "$scan_log"; then
  echo "Git printed an error, so gitleaks did not read the whole history. Fix the error above, then run the scan again."
  exit 1
fi
```

gitleaks 8.30.1 exits 0 when Git fails, with `0 commits scanned` in its log.
It happens when a range names a commit the clone does not hold, and when
the checkout belongs to another user than the job, which is common in a
container. For the second, run
`git config --global --add safe.directory "$PWD"` first.

By default Git prints no diff for a merge commit, so gitleaks passes a
secret that came in while a conflict was fixed by hand. `--remerge-diff`
prints what the person changed in a merge of two commits. It needs Git
2.36 or later, and with an older Git the check above fails the job.

- Git skips a merge of three or more commits. It prints
  `Skipping remerge-diff for octopus merges` in the diff and no error, so
  a secret that came in with such a merge still passes.
  `git rev-list --min-parents=3 HEAD` lists these merges. When it prints
  one, add a run with
  `--log-opts="--full-history --min-parents=3 -m HEAD"`, which reports a
  finding once for each parent.
- Git writes temporary objects under `.git/objects`. In a checkout the
  job cannot write to, such as a read-only mount, Git stops with
  `unable to create temporary object directory` and the check above fails
  the job.
- gitleaks 8.30.1 names a file that had a conflict in the merge
  `b/<path>`, in `File` and in the fingerprint. Copy the fingerprint into
  `.gitleaksignore` as printed. An allowlist path that starts with `^`
  does not match that name.

Without `--log-opts`, gitleaks reads every branch in the clone, and a secret
on one branch fails the pull requests of all others. The daily run on the
default branch reads the history of that branch.

`--verbose` prints the rule, the file, the line and the commit of each
finding. Without it the log says only `leaks found: 1`. Keep `--redact`
beside it in every run, also one made by hand to find the place, because
`--verbose` alone prints the value.

A CI clones a few commits by default. Fetch all of them:

| CI | Setting |
|---|---|
| GitHub Actions | `fetch-depth: 0` on `actions/checkout` |
| GitLab CI | `GIT_DEPTH: "0"` in the variables of the job |
| AWS CodeBuild | Git clone depth `Full` in the source of the project |

## Insecure code

```bash
semgrep scan --config p/default --severity ERROR --error --metrics off .
```

- For a repository with Rust code, add a second run:

  ```bash
  semgrep scan --config p/default --include '*.rs' --error --metrics off .
  ```

  On 2026-12-30 `p/default` held 4 rules for Rust, all of them `WARNING`,
  so the first run never fails on Rust code. They look for certificate
  checks that are turned off and for hidden text direction characters.
  Tell the user that `cargo clippy` and review carry the rest.
- Semgrep leaves out folders such as `tests/` unless the repository has its
  own `.semgrepignore`.
- Without `--error`, Semgrep exits 0 with findings.
- `--severity` takes `INFO`, `WARNING` and `ERROR`.
- `--metrics off` sends no usage data. `--config auto` does not run with it.

## Dependencies and configuration

```bash
trivy fs --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --no-progress .
trivy config --severity HIGH,CRITICAL --exit-code 1 .
```

- Without `--exit-code 1`, Trivy exits 0 with findings.
- `trivy fs` reads lockfiles. A `Cargo.toml`, `package.json` or
  `pyproject.toml` without its lockfile gives no package, no finding and a
  green build. Commit the lockfile.
- It reads `Cargo.lock`, `go.mod`, `pom.xml`, `gradle.lockfile`,
  `package-lock.json`, `pnpm-lock.yaml`, `yarn.lock` and
  `requirements.txt`. For a `pom.xml` it fetches the parents and the
  dependencies of dependencies from the Maven repository.
- It leaves out a crate of `Cargo.lock` that the `Cargo.toml` beside it does
  not reach, or reaches only as a development dependency.
- When you add the scan, list what it reads and check that the packages of
  the project are there, each with its version after the `@`. A package of a
  `pom.xml` has no version when the scan cannot reach the Maven repository.
  Trivy then has no version to compare:

  ```bash
  trivy fs --format cyclonedx --quiet . | grep '"purl"'
  ```

- `trivy config` also exits 0 when it finds no file it knows. Its log then
  says `Detected config files num=0`.
- `trivy config` reads folders that Git ignores, such as worktrees. On a
  developer machine, run it in a clean clone.

## Go calls

```bash
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

Trivy lists each vulnerable module in `go.mod`. govulncheck fails only when
the code reaches the vulnerable function, so the two answer different
questions. With `-format json`, `sarif` or `openvex` it exits 0 whatever it
finds, so the run that blocks a merge uses the default format. It has no
file for exceptions.

## Image

```bash
trivy image --severity HIGH,CRITICAL --exit-code 1 --no-progress "<image>@<digest>"
```

Run it after the image is built and before it is deployed, on the digest
the build produced. A tag may name another image by the time the scan runs.
