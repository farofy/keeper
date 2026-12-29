# Review of the four helpers

Read on 2026-12-27 at the versions below. The advice holds for those
versions.

| Helper | Version read | Advice | What the project says |
|---|---|---|---|
| rtk | 0.49.0 | The binary alone, without `rtk init` | `rtk init` registers a hook for the agent. Telemetry is off until `rtk telemetry enable` (README). |
| superpowers | 7.1.0 | Single skills | Its SessionStart hook adds text to every session (`hooks/session-start`). |
| graphify | 0.9.134, `graphifyy` on PyPI | Not until a code base is too large to read by its tree | Headless `graphify extract` needs the API key of a model provider, and the documents go to that provider (README). |
| context-mode | 2.2.25 | Not on a machine that holds credentials | "Code from `ctx_execute` runs on your host as your user", and "sandbox" there means that the output stays out of the context (README). The licence is Elastic License 2.0. |
