---
name: file-pr
user-invocable: true
disable-model-invocation: false
description: Use when opening a pull request or rewriting a PR body, or when the user asks for file-pr.
---

# File PR

Open a ready-for-review PR (not draft) against the default branch unless told otherwise. Check no PR already exists for the branch and read the real diff against base first.

Write for the user scanning the PR in 10 seconds: natural, plain everyday English, short sentences, no em-dashes, and zero process narration (no review rounds, retries, agent chatter, or stale "Do not merge" banners). Honor repo PR templates or `AGENTS.md` rules when present.

## Body

Small fixes skip headings: 1 to 2 sentences on what broke and what changed, a screenshot/clip if visible, `Proof:`, `Undo:`, and the footer.

For larger changes, keep it clean and scannable (omit anything empty):

````markdown
<1 to 3 crisp sentences: what changed, why it matters, and real numbers if known. Link issues (`Fixes #47`) here.>

<!-- For ANY UI, layout, interaction, audio/video, or flow change, put Before/After screenshots (labeled inside the image) or a short recording right here. If a user can see or feel it, show it; don't make the user picture it from prose. -->

## What changed
- <Short plain-English bullet per user-visible or architectural part, plus any real limits.>
- **Untouched:** <Only if a reviewer might worry an area was hit (DB, API, mobile, deps).>

## Proof
- <Real product run and observed result, or Before/After table with measurement method for perf claims.>
- <Tests (confirming failure before the fix), lint, and typecheck on one line.>
- **Not checked:** <Genuine gap and why; omit if nothing was skipped.>

## Needs you
- <Product call, trade-off, or manual pre/post-merge step. Omit if empty.>

**Undo:** <One sentence on how to revert cleanly; flag plainly if a migration or outbound side effect makes it hard.>

Created with <model> in <harness>.
````

- **Title:** Conventional Commit (`feat`, `fix`, `perf`, `refactor`, `docs`, `test`, `chore`, `ci`, `build`, `revert`) + optional scope + plain-English outcome.
- **Footer:** Actual harness/model plus any subagent model that authored code.

## Risk

When the repo labels pull requests by risk, set the label. Otherwise say it in the body when it isn't low.
- **low:** copy, docs, internal tools, CI/settings, or behind an off flag; easy to undo.
- **medium:** ordinary product change.
- **high:** stored data, money, sign-in, native build, or hard to undo. Pick higher when unsure.

## Open, check, and merge

1. Write the body to a file, scrub secrets/emails/internal URLs/customer data, and open or edit the PR with `gh pr create --body-file` or `gh pr edit --body-file`.
2. Open the PR page and check that every image and video loads, Mermaid renders, and the body matches the diff. Look again after every push that changes the diff.
3. Merge only when asked, once checks pass and review threads are resolved. Use the repo's merge queue if it has one, and take the PR out of the queue before pushing to it again.
