<p align="center">
  <img width="360" alt="An old king with a grey beard holding a large key" src=".github/assets/brand/logo.png">
</p>

<h1 align="center">Keeper</h1>

<p align="center">
  Claude Code rules for commit messages.
</p>

## Install

Keeper is a Claude Code plugin. In Claude Code 2.1.275 or later, one line adds the marketplace and installs it:

```
/plugin install keeper --marketplace farofy/keeper
```

## Skills

| Skill | Covers |
|---|---|
| [`commit-convention`](plugins/keeper/skills/commit-convention/SKILL.md) | The shape of a commit message: the types, the subject and body rules, the signature and the steps to a commit |

## Evals

The eval cases under `plugins/keeper/evals` run a skill with the plugin and without it, and report the difference in score. A run uses your own Claude account.

```bash
claude plugin eval plugins/keeper
```

## License

Keeper is under the Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE). The license does not cover the Farofy name or the logo.
