# Check it as a user

Passing tests do not show that a feature works. When a change reaches
what a person sees or does, a screen, a flow or the behaviour of the
running app, run the app and use it as that person would, before the
change and after it. A change with nothing to look at needs the tests
and the benchmark and no more.

## Before the change

1. Start the app, open the browser or the app, and walk the flow the
   change is about.
2. Write the steps down, so that the same steps can be repeated later.
3. Take a screenshot at each step that matters and record a video of
   the whole flow. This is the `before` set. If the goal is performance,
   measure what the user feels too: load time, CPU, dropped frames.

## After the change

4. Repeat the same steps and capture the `after` set.
5. Walk the flows next to it that the change could have touched, not
   the happy path alone. Read the console and the network log for
   errors.
6. If something is wrong, fix it and go back to step 4.

## Evidence

- Save the screenshots and videos in a folder of their own. Each file
  name says `before` or `after` and names the step. Do not commit the
  folder unless the user asks.
- In the final report, list each file and what it shows, the `before`
  beside the `after`.
- If no video could be recorded, say so and give a run of screenshots
  in its place. If the app could not be started, say that the interface
  was not checked. Do not write as if it was.
- Before a step, write down what should follow from it. Capture the
  action and the settled result, plus one check that is not the screen:
  the request and its status, the stored value, or a reload.
- Mark each step verified, not verified or inconclusive. Never report
  an inconclusive step as a pass.

## Limits

- Work on a local, dev or staging environment. Never on production.
- Use the test accounts and test data the project already has. Never
  type a real password or the personal data of a real person.
- Use the browser tool that the session or the repository already has.
  Ask before installing one.
