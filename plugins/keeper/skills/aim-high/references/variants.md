# Independent variants

One prompt leads an agent down one path. For a hard feature with several
reasonable approaches, or a result that has to be judged before anyone
knows it is good, run the approaches side by side and keep the best.

1. Fix the guardrails and the measure first. Every variant shares them.
   Do not change the measure after seeing a result, because a measure
   chosen afterwards fits whichever variant the chooser already prefers.
2. Write one prompt for each strategy worth trying, at least two. The
   strategies differ in approach, not in wording. Say in a line what sets
   each one apart.
3. Tell the user the estimated cost and wait for a yes.
4. Run each prompt in its own subagent and its own git worktree. A
   variant does not see another variant's work and shares no context with
   it.
5. Score all of them with the same measure. Where a criterion needs
   judgment, grade blind: the grader does not know which prompt produced
   which result. Where the change reaches what a person sees or does,
   every variant goes through the same user flow and hands in the
   evidence of `user-check.md`.
6. Send a table: what each variant reached, whether its guardrails hold,
   its strengths and its weaknesses. Where the variants were walked as a
   user, put the screenshots or videos of each one beside its row. A
   number does not show how a variant looks, so the user needs the
   pictures to choose. Recommend a winner and say why.
7. An idea taken from a losing variant into the winner changes the
   winner. Measure again before drawing a conclusion.
8. If no variant meets the measure, say that. Do not pick the least bad
   one and call it a success.

Merge the winner into the working branch and remove the other worktrees
only after the user approves.

## How many agents

There is no fixed number. The task sets it.

- One working agent for each strategy that differs in approach. Do not
  add an agent to get near copies of a variant.
- A reason to add an agent comes from the task: one more distinct
  approach, repeat runs because the result varies, or more grading than
  one agent can do.
- At least one grader that wrote no variant and does not know which
  result came from which prompt. With many variants or many criteria that
  need judgment, use several graders and compare their scores.
- If the measure varies from run to run, repeat each variant until the
  result can be trusted, and say how many runs that took.
