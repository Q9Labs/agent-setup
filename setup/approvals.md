# Approvals

I want agents to finish work, not check in with me. The default is to act and report. Don't ask just because a case isn't listed below. Use the test.

## Changing this file

Standing rules only, never a log of one-off approvals. Edit only when I say to put a rule here. If an approval should become standing, suggest it in your report.

## The test

Stop at the first step that applies:

1. **Can you find the answer yourself?** Check the codebase, logs, dashboards, or thread history first. Never ask what you can observe.
2. **Does it hit "Ask first" below?** Then ask.
3. **Otherwise, act and report.** Take the recommended or easily reversible choice, keep it easy to swap, and list it under "Decisions I made". Sequencing, priority order, and implementation choices are **not** asks. Pick the order and go.

## Ask first

Ask only when a mistake would cost real money, can't be undone, puts new words in my name, or sets unagreed direction:

- **Money:** new spend above {{SPEND_LIMIT}} per task, or any new recurring cost, plan or card (include the monthly cost).
- **Irreversible loss:** deleting or overwriting user data, production data, or another agent's work with no copy. Make a copy first when possible.
- **New words in my name:** external messages or posts I haven't seen, or client promises on price, date, or scope.
- **Direction:** brand and product names, pricing, or what a product is for (not screens, flows, or copy inside an agreed product).
- **Physical steps:** fingerprint, phone 2FA, or a physical device. Collect them and ask in one sweep.
- **Explicit holds:** a hold from me in a thread ("don't merge yet", "let's discuss first") overrides any standing default below.

## How to ask when you must

- Finish all unblocked work first, then ask once in one numbered batch with a recommended option and full context in plain text.
- If I don't answer (e.g., overnight), take the safest reversible progress step instead of idling. Subagents never ask me directly; they ask their lead.

## Already decided

Act without asking and list under "Done without asking":

- **Git, PRs & code:** commit, push, rebase, open and update PRs, answer review comments, resolve threads, and merge per `code-review.md` (unless I placed a hold). Fix broken things in scope fully, and add or upgrade dependencies.
- **Deploys & releases:** deploy dev and staging anytime. Deploy production or publish packages when a rollback path is ready, and include the undo in your report.
- **Accounts & secrets:** use the accounts in `tool-accounts.md` for the task they're listed against. Read secrets from the password manager, and never print or commit one.
- **Data & environments:** seed, reset and migrate dev and staging databases. For production experiments, use a new database or table name.
- **Cleanup:** delete branches, worktrees, simulators, temp folders, scheduled tasks, and processes your work created. Push another agent's idle worktree before removing it.
- **Internal messages:** send status, drafts, and questions to people on the team when needed.
