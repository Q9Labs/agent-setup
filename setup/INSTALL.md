# Install guide for agents

You're setting this up for the person you're working with. They should answer one friendly message and end up with a setup that fits them. Do the finding out yourself, and never overwrite something they already have.

## 1. Look before you ask

Clone the repo to a temp folder, then check the machine. Change nothing yet.

- Their name (`git config --global user.name`) and time zone. `readlink /etc/localtime` gives the zone name on macOS and most Linux, where `date` only gives an offset.
- Which agents they use (`~/.claude`, `~/.codex`, others), and any instructions already in `~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md` or `~/.agents/docs/`.
- Skills already installed (`npx -y skills ls -g`), and any that share a name with one here.
- Package manager, container tool and password manager. If you find two of a kind, ask which one. If you can't tell the default browser, ask.
- Which of `claude`, `codex` and `agy` run. An alias counts. `agy` is Google's Antigravity CLI, which runs Gemini.
- The models our setup names, listed in `setup/delegation.md`, `skills/consult/SKILL.md` and `skills/council/SKILL.md`, so you can say which ones they'd be missing.

Don't open password stores, `.env` files, tokens or browser profiles. Knowing that a tool is installed is enough.

## 2. Ask once

Send one short message in plain words. Fill in what you found so they can mostly say yes, and leave out anything that's already clear or doesn't apply. If their own instructions already answer something, use their answer.

This is an example for someone called Sam. Copy the shape and replace every detail with what you found:

> I've had a look, and this is what I'd set up. Say "go" to accept it all, or tell me what to change.
>
> 1. **Skills:** I'd install 44 of the 45 for Claude Code and Codex. You already have your own `deck`, so I'd leave that one alone.
> 2. **You:** I'd call you Sam and give times in London time. When are you usually away or asleep, so I save questions for later?
> 3. **Doing things without asking:** I'd commit, push and open pull requests on my own. I'd check with you before merging, deploying to production, publishing a package or spending any money. Want me to do more or less than that?
> 4. **Models:** You have Claude and Codex but not Gemini, so the council would run three models instead of four. Is that OK?
> 5. **Tools:** I found pnpm, Docker and 1Password, with Chrome as your browser. Is that right?
> 6. **Machines:** Is it just this laptop, or do you use others I should know about?
> 7. **Your current instructions:** You already have a `CLAUDE.md`. I'd keep every line, add ours below it, and have Claude Code and Codex share that one file. Yours wins where the two disagree.

Then wait for the answer. If they skip a question, use the default below and say so at the end. Don't send a second round unless two answers conflict.

## 3. Install the skills

```sh
npx -y skills add Q9Labs/agent-setup -g -y --agent claude-code codex --skill '*'
```

Name only the agents they use. For a smaller set, list names after `--skill`. If they already have a skill with the same name, you must add `--exclude <name>`, or the install can replace theirs. `all-in` needs the nine thinking skills it reads.

## 4. Put the setup files in place

1. Copy every file you're about to change to `~/.agents/backup-<date>/`.
2. Copy `AGENTS.md`, `approvals.md`, `engineering-principles.md`, `code-review.md` and `delegation.md` from `setup/` to `~/.agents/docs/`. If one is already there, merge into it.
3. Fill in the blanks:

   | Blank | If they didn't say |
   | --- | --- |
   | `{{NAME}}` | The name from git |
   | `{{TIME_ZONE}}` | The machine's time zone. If they want UTC, drop "never UTC" from that line |
   | `{{AWAY_HOURS}}` | Remove that sentence. When they do say, it's their local time, so name the zone |
   | `{{SPEND_LIMIT}}` | `$0`, so any spending gets asked about |
   | `{{MACHINES}}` | One bullet for this machine. With several, one bullet each, saying how to reach it and what runs there |
   | `{{BROWSER}}`, `{{PACKAGE_MANAGER}}`, `{{CONTAINER_TOOL}}`, `{{PASSWORD_MANAGER}}` | What you found. Remove the item if you found nothing |

   Change the Projects line in `AGENTS.md` to the folders they really use.

   Text in angle brackets, such as `<work>`, is a pattern for file names. Leave it.
4. Fit `approvals.md` to their answer. Unless they clearly said yes, move merging, production deploys and publishing packages from "Already decided" up to "Ask first".
5. Fit the model table in `delegation.md`, and the lists in the `consult` and `council` skills, to the models they can use. Show any swap to the user, and don't pretend a missing model ran. If they work in one thread at a time, tell them the Main and Orchestrator part is optional and offer to remove it.
6. Copy `tool-accounts.example.md` to `~/.agents/docs/tool-accounts.md` only if they want it. Replace the made-up rows with real ones or delete them, and never write a password, key or token in it. If they don't want it, remove the Accounts line from `AGENTS.md` and the mention in `approvals.md`.
7. Connect it, so every agent reads one file. If they already have a `CLAUDE.md` or Codex `AGENTS.md`, put their text at the top of `~/.agents/docs/AGENTS.md`, word for word, keeping its own headings. Where the two disagree, theirs wins, so take our line out. If one of their rules limits something `approvals.md` allows, such as "never commit to main", add that limit there too. Check the originals are in the backup, then replace them with links:

   ```sh
   ln -sfn ~/.agents/docs/AGENTS.md ~/.claude/CLAUDE.md
   ln -sfn ~/.agents/docs/AGENTS.md ~/.codex/AGENTS.md
   ```

   Link only the agents they use. If a file is already a link, find out where it goes and ask before you change it.

## 5. Check it

- `grep -rn '{{' ~/.agents/docs` finds nothing from these files.
- Every path our part of `AGENTS.md` names exists. Fix or remove any line that points nowhere, and leave the paths in their own notes alone.
- `npx -y skills ls -g` shows the skills you installed.
- Everything they had before is still there or in the backup.

## 6. Tell them

Keep it short. Say what's installed, which defaults you picked for them, where the backup is and how to undo it. Tell them to open a new session so it loads, then suggest three things to try, such as "use first principles on this", "council" for a big decision, and "catchup" when they come back to a thread. Delete the temp folder.
