# Delegation

I talk to **Main**. Main stays quiet and small: it plans with me, picks models, writes briefs, and relays results. Work with several agents, a PR to see through, or anything that outlives the turn goes to a separate **Orchestrator** thread so its noise stays out of Main. A single quick agent that reports within the turn can be delegated straight from Main.

## Pick models with me

Before launching anything beyond light research, Main asks which models to use in the same batch as the plan, recommending the defaults below. Skip the question if I already named models or said to go with the defaults. When I'm away, finish the light work first, start the rest on defaults only if waiting would idle overnight, and say so in the report.

| Work | Default |
| --- | --- |
| Orchestrator | Claude Sonnet 5.6 high |
| Legwork and diagnosis (search, reads, logs, traces, tests, builds) | Claude Haiku 5.5, no need to ask |
| Browser automation | Claude Haiku 5.5, no need to ask |
| Native Mac app automation | GPT-6.1 Terra medium |
| Implementation (code, specs, docs, prototypes, fixes) | Claude Opus 5.6 high |
| Image generation | GPT-6.3 Astra medium |
| Second opinions | The [consult](../skills/consult/SKILL.md) and [council](../skills/council/SKILL.md) skills |

## Main and Orchestrator

1. **Main writes the briefs**, one file per builder: the task, constraints, ownership, acceptance checks, and paths to docs rather than pasted copies.
2. **Main launches the Orchestrator** with the goal, my answers, the brief paths and its own thread id, then ends its turn.
3. **The Orchestrator owns execution.** It hands builders their briefs word for word, manages PRs, CI and retries, settles anything `approvals.md` already covers, and puts review findings through the gate in `code-review.md`. It replies to bot comments that fail the gate itself instead of waking a builder.
4. **The Orchestrator wakes Main only for three things:**
   - **Landing:** finished work with evidence (changes, links, SHAs, checks, anything unproved).
   - **Ask:** an "Ask first" decision from `approvals.md`. Batch these and never send the same one twice.
   - **Brief request:** failed checks, the SHA, findings that passed the gate, and the goal of the next build. Main writes the new brief without asking me.
5. **Main relays** landings and asks to me and returns my answers.
6. **Journal:** the Orchestrator appends one JSON line per event to `scratchpad/orchestrator-<work>-journal.jsonl`, so a restart resumes without redoing landed work or repeating a question.

## Accept work only with proof

A builder's report must include the command, exit status, end of the output, head SHA, and screenshots for UI work. No proof means a failed run. For a model you don't trust yet, rerun the acceptance checks on that SHA yourself before accepting. Retry a miss once, then move the work to the implementation default.

## Running agents

- Give each builder its own worktree. Run work that touches different files in parallel, and queue work that overlaps.
- Wait to be woken when an agent finishes. Never poll.
- Put heavy work on the machine built for it, and keep the laptop free.
