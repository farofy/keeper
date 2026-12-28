# Security

## Report a vulnerability

Report it in private. On the page of the repository, open the Security tab and choose "Report a vulnerability". Do not open a public issue or a pull request for it.

Say what the problem is, which file and which version of the plugin it is in, and how to reproduce it. If you found a secret, name it and leave its value out.

## Scope

The plugin runs on the machine of whoever installs it. The hooks of the plugin add text to every session and to every subagent, and the eval cases tagged `scaffold` run a Go program. A way to make the plugin run or print something that its files do not show is in scope. So is a secret in the history of the repository.

## Versions

A fix goes into the next version of the plugin. Earlier versions get no fix.
