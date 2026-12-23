# Agent setup

The instruction files behind the skills in this repo. They tell coding agents how to work, what they may do without asking, and how to split work between models.

These are cleaned copies of files in daily use. Names, machines, accounts and private projects are gone. Anything in `{{DOUBLE_BRACES}}` is a blank to fill in.

| File | What it's for |
| --- | --- |
| [AGENTS.md](AGENTS.md) | The main file, loaded in every session. How to talk to you, how work runs, and where everything else lives. |
| [approvals.md](approvals.md) | What agents do without asking, and the few things they must ask about. |
| [engineering-principles.md](engineering-principles.md) | How code gets written and checked. |
| [code-review.md](code-review.md) | Which review comments to act on and which to turn down. |
| [delegation.md](delegation.md) | Which model does which job, and how a lead agent runs several others. |
| [tool-accounts.example.md](tool-accounts.example.md) | A blank map of which account each tool uses. |

## Use it

The easy way is to let your agent do it. Paste this in:

```text
Set up https://github.com/Q9Labs/agent-setup for me. Read setup/INSTALL.md in that repo and follow it.
```

By hand, copy the files into `~/.agents/docs/`, fill in the blanks, and link `AGENTS.md` to `~/.claude/CLAUDE.md` for Claude Code and `~/.codex/AGENTS.md` for Codex. If you already have either file, merge them first.

## Two things to know

`approvals.md` lets agents merge, deploy to production and publish packages on their own. That only makes sense if you have backups and a way to roll back. Move anything you're not ready for up to "Ask first".

Keep your filled-in `tool-accounts.md` out of public repos. It should never hold a password or key, only where to find one.
