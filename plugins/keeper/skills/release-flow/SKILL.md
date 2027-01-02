---
name: release-flow
description: "The rules of this repository for taking an issue to main: by cherry-pick through Dev and UAT where those branches exist, or straight into main where it is the only branch. Use when cherry-picking to develop or uat, fixing a defect QA found, marking a pull request into main ready, releasing, tagging a version or making a hotfix."
---

# Release flow

A repository with environment branches tests a change on `develop` or `uat`
before it reaches `main`. Code is written once, on a branch cut from `main`,
and reaches each environment as a cherry-pick. A branch cut from `develop`
or `uat` would carry every other change waiting there into `main`.

Use this in a repository that has a `develop` or `uat` branch, and skip the
steps for an environment it does not have. With no `uat`, QA tests on
`develop`, so `develop` gets what step 4 asks of `uat`: the security review
comes before its pull request, and another person reviews the change
before it merges. Then check against `develop` in step 5 and sync `main`
straight into `develop` in step 7. A repository with `main` alone skips
all of this and follows **A repository with main alone** below.

## A repository with main alone

Here `main` is the only long-lived branch, so there is no cherry-pick and
no sync. Each issue still gets its own branch and its own pull request.

1. **Start.** Cut the issue branch from `origin/main`, named after the
   issue key. Write the change and its tests. A change to the database
   schema needs a migration script and a script that undoes it.
2. **Review.** Run `/security-review` on the branch and fix its High and
   Critical findings. Open one pull request into `main`, following
   `pull-request`, with the evidence that the change works. Another person
   reviews the whole change.
3. **Merge.** A maintainer squash merges the pull request into `main` once
   CI passes and the review is done.
4. **Release.** A release is a commit on `main` that raises the version.
   Read the version policy of the repository, bump the version where it
   records it, and add a changelog entry under the new number. That commit
   also reaches `main` through a pull request, never through
   `git push origin main`. Tag the merged commit
   `v<MAJOR>.<MINOR>.<PATCH>` and push the tag, then publish the release
   from the tag. Check production, and if it breaks, deploy the previous
   tag before looking for the cause.
5. **Hotfix.** The same, with the smallest change that stops the defect,
   on its own issue branch and its own pull request.

The pull request of the issue can raise the version itself. A release that
gathers several merged issues raises it in a pull request of its own.
Where the version lives and what its numbers mean belong to the
repository, in a file such as `CONTRIBUTING` or a version policy, not to
this skill.

## Rules

- Write code only on the issue branch, cut from `origin/main` and named
  after the issue key. Only this branch merges into `main`, so a fix made
  anywhere else never reaches production.
- Take an issue to Dev or UAT only by cherry-picking with `-x`. It records
  the original commit, which the check in step 5 reads.
- Each cherry-pick branch gets the next number, whatever its environment:
  `SHOP-100_1`, then `SHOP-100_2`. A number is not used twice.
- Squash every pull request into `develop`, `uat` and `main`. Only the
  syncs in step 7 use a merge commit.
- Every pull request of one issue has the same title. Where the repository
  puts the target in the title, only that part differs: `[DEV]`, `[UAT]`,
  `[MAIN]`.

## Steps

1. **Start.** Cut the issue branch from `origin/main`. Write the change and
   its tests. A change to the database schema needs a migration script and
   a script that undoes it.
2. **Open Main as a draft.** Open the pull request into `main` before any
   other of the issue. Each of the others names it under a `## Related PRs`
   heading.
3. **Dev.** Cut the next numbered branch from `origin/develop`,
   cherry-pick, and open the pull request into `develop`. The author merges
   it when CI passes, unless QA tests on `develop`.
4. **UAT.** Run `/security-review` on the issue branch and fix its High and
   Critical findings. Then cut the next numbered branch from `origin/uat`,
   cherry-pick, and open the pull request into `uat`. Another person
   reviews the whole change here.
5. **Main is ready.** When QA passes on UAT, read
   `references/ready-for-main.md` and do its checks. Then mark the pull
   request into `main` ready. The reviewer reads only what differs from the
   pull requests into `uat`.
6. **Release.** A maintainer squash merges the pull request into `main`,
   tags `main` with `v<MAJOR>.<MINOR>.<PATCH>` and checks production. If
   production breaks, deploy the previous tag before looking for the cause.
7. **Sync.** Open a pull request from `main` into `uat`, then one from
   `uat` into `develop`. Merge both with a merge commit. Then delete the
   issue branch and its numbered branches.

The first cherry-pick of an issue, and a later one that takes a single fix:

```bash
git fetch origin
git switch -c SHOP-100_1 origin/uat
git cherry-pick -x --no-merges origin/main..SHOP-100

git switch -c SHOP-100_2 origin/uat
git cherry-pick -x <fix commit>
```

## When QA finds a defect

Fix it on the issue branch, then cherry-pick only the new commits straight
to the environment where QA found the defect. A fix for UAT does not pass
Dev again. The sync in step 7 takes it to `develop`.

| The last pull request of the issue into that environment | Where the fix goes |
|---|---|
| Still open | The same numbered branch |
| Merged | A new branch with the next number, and a new pull request with the same title |

## Hotfix

Follow the same steps without Dev. On UAT, QA tests only the fix and what
it can break. The sync in step 7 takes the fix to `develop`.

## When an issue is dropped after UAT

Revert its commits in `uat` and `develop` with `git revert` on the next
numbered branches, then close the pull request into `main`. Otherwise the
code stays in UAT, and the next issues are tested together with it.

Commit messages follow `commit-convention`, and each pull request follows
`pull-request`.
