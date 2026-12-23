---
name: full-stop
description: Use when the user requests the full-stop release workflow or asks to take work through non-production without deploying to production, not when “full stop” is punctuation.
disable-model-invocation: false
---

# Full stop

Finish the requested work, verify it, and prepare the PR with `file-pr`. Fix relevant check failures and actionable feedback. Deploy to and verify in dev, staging, or nightly when available.

Merge when the project's workflow makes it clear that merging stays within those non-production environments. Do not merge if it would deploy to production or if you cannot establish what it triggers; leave the PR ready instead. Respect an explicit request not to merge, and disable auto-merge or a queue entry whenever merging isn't allowed. Review in proportion to the change.

Do not deploy to production unless the user explicitly authorizes it. Report the PR, whether it merged, what was deployed and verified, and any unresolved issues.
