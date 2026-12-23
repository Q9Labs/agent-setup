---
name: full-send
description: Use only when the user says full send or asks to take a change through merge or release.
disable-model-invocation: false
---

# Full send

Finish the requested work and verify it. When the user says **full send**, take it through production release if the project has one: verify the live result, fix failures, and keep ownership through recovery if needed. Fix failing checks and valid feedback; automated suggestions are not automatically requirements. Follow the project's own rules for review and for what needs approval.

When the work needs a PR, use `file-pr` to prepare it. Once its checks and applicable review are complete, merge it. If the user explicitly says to skip a review that is still pending, you can; actual unresolved findings, requested changes, and branch protection still apply. When checks need time, use the harness's PR watch and continue any other active work as the harness permits.

Merge and deployment are different outcomes. Before production, have an undo ready. If the user asks only to merge, do not infer a separate production deployment.

Report the PR, what was verified, whether it was merged or deployed, and the undo when applicable. If something cannot be completed, say what remains and why.
