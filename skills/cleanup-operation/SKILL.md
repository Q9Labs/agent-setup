---
name: cleanup-operation
description: "Use only when the user asks for cleanup-operation, or to run a big cleanup, untangle or weeding operation across a codebase."
disable-model-invocation: false
---

Run a deep garden-weeding pass across a codebase: delete dead weight, simplify high-churn paths, drive static counts to zero, and prune or add CI gates based on data.

## 1. Scope and setup

Take the target repo(s), any out-of-scope area, and any deadline from the user's message. Ask only if the target repo is genuinely unclear; default to the full repo with no deadline. When several repos are named, run one lead thread per repo.

- Branch from a fresh default branch in a worktree.
- Delegate read-only audits to small, cheap models and changes to a strong one. Ask the user which models to use if they haven't said.
- Keep a session log and decision log in a gitignored folder so you can recover after a compaction.

## 2. Cleanup checklist

Treat added mid-run asks as additions, not pivots.

1. **Untangle:** Run [untangle-codebase.md](references/untangle-codebase.md) with read-only audit lanes per area first, then implementation lanes. Comments and Tests are already in scope. Skip the guide's opening question and leave its test pruning to the pass below.
2. **Tests:** Every full cleanup includes [burn-tests](../burn-tests/SKILL.md). Run it once in its own worktree after verifying the refactors with the existing suite. Use the cleanup's decision log to carry over any test findings.
3. **Static checks to zero:** Drive dead code, complexity, duplicated blocks, Fallow, React Doctor, and repo linters to zero (or a documented exception).
4. **Deep simplification:** Think freely from first principles *first* on each candidate before reaching for edits (the bullets below are non-exhaustive guides, not a closed checklist). Apply a reality gate to each one: does it sit on a real path that people use today, and does the change make something that matters better? Focus on internal weight rather than redoing Step 1's coupling pass:
   - *Pick targets with data:* intersect complexity, fan-in/fan-out, and size with git churn and bug-fix/revert history (last 3-6 months). Skip cold, working code unless it is strictly dead or risky.
   - *Start with Option 0 and question the premise:* steelman doing nothing or deleting the whole module/abstraction outright so every line of code (and every refactor) earns its rent. Ask what the simplest design would be if built today for today's real requirements, and apply the reality gate.
   - *Trace second-order effects and door type:* ask "and then what?" so a cleanup does not shift complexity or create worse coupling elsewhere. Execute clean two-way-door simplifications directly; pull out one-way doors (data models, public contracts, applied migrations) for `/design-review` or `/council`.
   - *Cut real weight, not arbitrary line counts:* collapse shallow wrappers, single-implementation adapters, and pass-through layers; flatten nested control flow; prune unused feature flags, env vars, legacy half-migrated paths, overlapping dependencies, and dead migrations (verify applied production migration state first; never rewrite applied history blindly). Split a large file only when it holds unrelated change reasons and produces deeper, cleaner boundaries.
   - *Require a thesis before editing:* log in one line what concept, layer, or branch disappears and why the next reader benefits. Skip cosmetic reshuffling that adds indirection without net-removing complexity. Keep simplification PRs behavior-preserving and verify at the boundary; split real bug fixes into Step 6.
5. **Docs:** Cut agent-facing prose (instructions, rules, skills, architecture and specs) down to what changes an agent's behavior. For kept human-facing docs (READMEs, runbooks), delete anything that repeats code and verify the rest against current code.
6. **State and bugs:** Model risky implicit state machines with `/formal-check` and fix real bugs in focused PRs.
7. **Issues and slow gates:** Close in-scope GitHub issues and speed up or cut checks whose runtime exceeds their signal.
8. **Ratchets and lint rules:** Use real data (git/PR history, CI run logs and durations, incident/bug history, and inline suppression counts) to both **cut low-value** rules and **add high-quality** ones:
   - *Cut* rules and ratchets that never catch real bugs, carry heavy false-positive or suppression churn, duplicate a stronger gate (types, compiler, tests, or shared config defaults), or cost disproportionate CI time.
   - *Add* high-signal rules or ratchets where the data shows a recurring real bug, regression, or weed class that cannot be eliminated by deleting the footgun or tightening types. Verify the new rule catches a real historical violation with low noise and prints an actionable error message naming the replacement. Note whether a cut or addition belongs repo-local or upstream in a shared config.

## 3. PRs, proof, and endgame

- Open small, focused PRs per area using `/file-pr` and link every PR to the thread.
- On each PR, the builder reviews and verifies their own work, filters bot comments through the reality gate (no per-PR council or review loop), and proves user-facing changes end to end in the running app.
- Run `/council` once at the end on neutral, combined before/after evidence (merged PR summaries, metrics, high-risk changes, and open trade-offs) for an independent verdict on whether the cleanup materially improved the codebase and what risks or cuts were missed. Use `/council` mid-run only for irreversible or high-stakes calls (for example dropping a core abstraction, migration, or contested gate).
- If a deadline was given: 75m before, merge/queue green PRs and rebase the rest; 30m before, stop new merges so post-merge CI finishes; 20m before, push everything, add a "Status at handoff" note to open PRs, stop lanes, and clean worktrees.

## 4. Report

Assume the user has no context from the run. Show measurable before/after metrics (lines deleted, complexity, dead code, duplicates, bugs fixed, gates removed/added, test/CI runtime) in a compact chart or `html-page`, include the `/council` verdict, link any open PRs or handoff notes, and end with only numbered decisions that need them.

If the run also landed concrete, verified runtime, cost, reliability, or CI-speed wins, lead with a short `/what-have-we-shipped`-style "Overall combined gains" block (real numbers only, no fake multipliers); keep the full engineering metrics and links below rather than replacing this report with `/what-have-we-shipped`.
