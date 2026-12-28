# A parallel split

When a job has parts that can be done apart, several subagents finish it
sooner than one agent working down a list. The aim here is speed. Picking
the best of several approaches is the other mode, in `variants.md`.

Two parts are independent when neither needs the other's result, they
edit no file in common, and they do not have to land in one change. Parts
that depend on each other go in order, or to one agent.

1. List the parts and mark which are independent and which depend on
   which. If the parts do not separate cleanly, do not split.
2. Give each subagent a brief that stands alone: the goal of its part,
   the files it may edit, the shared guardrails, and how it checks its own
   part. A subagent has none of this conversation.
3. Each subagent works in its own git worktree, or on files no other
   agent touches. Two agents never edit the same file.
4. Use as many subagents as there are independent parts worth splitting
   off. Stop splitting when writing the briefs and merging the results
   costs more time than the split saves.
5. When the subagents finish, check each result yourself. A subagent's
   report is not proof. Then merge them one at a time.
6. After the last merge, run the whole test suite and the shared measure
   again. Parts that pass alone can still fail together. Where the change
   reaches what a person sees or does, walk the user flow of
   `user-check.md` again on the merged result.
7. If a subagent fails or a merge conflicts, tell the user which part
   broke and why. Do not redo it quietly or leave it out.

The two modes combine: each competing variant can split its own work.
Then tell the user the total number of agents and the estimated tokens
before anything runs.
