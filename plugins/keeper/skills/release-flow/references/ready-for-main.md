# Before the pull request into main is ready

Do these once QA has passed on UAT.

1. Check that every commit reached UAT. List the commits of the issue
   branch:

   ```bash
   git fetch origin
   git rev-list --no-merges origin/main..SHOP-100
   ```

   For each merged pull request of the issue into `uat`, read
   `gh pr view <number> --json commits` and collect the hashes that follow
   `cherry picked from commit`. A commit of the issue branch that is
   missing from that set goes to UAT and is tested first. `git cherry`
   cannot answer this, because a squash gives the change a new hash on
   `uat`.
2. Merge `origin/main` into the issue branch and run the tests again. If
   there was a conflict, take the merge commit to the next numbered branch
   with `git cherry-pick -x -m 1 <merge commit>` and let QA test it again.
   If Git says that the cherry-pick is empty, UAT already has this code.
   The list in step 1 leaves merge commits out, so nothing there reminds
   you of this one.
3. Run `/security-review` again if the issue branch has new commits since
   the pull request into `uat` was opened.
4. Add the evidence from UAT to the pull request into `main`: test
   results, and screenshots or a video for a change to the interface.
