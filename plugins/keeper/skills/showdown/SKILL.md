---
name: showdown
description: The rule of this repository for a feature with logic that was just written or changed. Before the feature is reported as done or committed, one other agent tries to break it, and each bug it reproduces gets a failing test and then a fix. Use after the last edit of such a feature and before the reply that reports it, even when the request asked for no review, and when asked to attack or break a change. Not for a change to documentation alone, a rename or a change without logic.
---

# Showdown

The agent that built a feature tests the cases it thought of. An agent
that did not build it looks for the other cases, and reports only the bugs
it reproduced.

Skip this when the change holds no logic: documentation, a rename, a moved
file, formatting. There is nothing to run against, so the attack costs
tokens and finds nothing.

## Steps

1. Finish the feature first. The tests and checks of the repository
   pass, apart from those that failed before the change. When they cannot
   run, the attack still goes ahead. Say what stopped them, and never
   write that they passed.
2. Read `references/attack-brief.md` and fill in its four fields. Put
   every rule the user gave into the request, because the attacker calls a
   result a bug only when the request rules it out. Leave out your own
   doubts and the cases you tested. They lead the attacker back to the
   ground you already covered.
3. Start one subagent with the filled brief as its whole prompt. One
   agent runs one round. Do not start a second because the first found
   little.
4. Read the first line of the report. If the attack is incomplete, tell
   the user what was not tried. Do not run it again unless the user asks.
5. Run the input of each bug yourself, then decide:
   - It happens, and the user asked only for a pull request or its
     proof. Report it, change no code and ask whether to fix it.
   - It happens and the request rules it out. Write a test that fails
     for it and watch it fail. Then fix the cause, not only that input,
     and watch the test pass. A fix written before its test leaves no
     proof that the test can catch the bug. When the tests cannot run,
     write the test all the same and report it as not run.
   - The fix would change what the user asked for. Ask the user first.
   - It does not happen, or the request allows the result. Leave the code
     as it is and note why.
6. Run all tests and checks again.
7. Tell the user which bugs were fixed and which test holds each one,
   which reports you rejected and why, what is still open, whether the
   attack was complete and what it replaced. Name the tests that fail or
   were not run. When it found no bug, say that the attack found none,
   not that the feature has none.
