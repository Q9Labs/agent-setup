# Code review

The builder reviews and verifies their own work by default. Review changes for consequential defects—incorrect behavior, data loss, security issues, leaks, and regressions—backed by concrete evidence or a repro. Don't turn style preferences into blockers.

## Evaluate findings from first principles

Never blindly implement code review comments (from bots, agents, or reviewers) just to appease them—that's how a clean 300-line change bloats into 5,000 lines of useless churn that hardens nothing. Before acting on any finding or filing a follow-up issue, run the **First-Principles Reality Gate**:

1. **Actually valid & applicable?** Verify the claim against the real code and invariants. Does it even apply here, or did the reviewer misunderstand the contract?
2. **Real path:** Can a real user or real production path actually hit this? Drop impossible DB states, ultra-rare edge cases, and redundant defense-in-depth behind an existing hard boundary.
3. **Living surface:** Is this code staying alive? Never polish or file follow-ups for surfaces or architectures we are actively replacing.
4. **Real hardening:** Does fixing it prevent a real bug, leak, data loss, or daily user friction? Push back and dismiss nits, speculative abstractions, internal renames, and hypothetical future-scale polish in one line without opening a GitHub issue.

A finding blocks a merge only when it passes the gate and is a P0/P1 defect, leak, security bug, or data loss. Fix it once at the root, verify checks are green, and merge. Only non-blocking findings that pass all four checks go to a follow-up issue without another push.

## Automated review bot cap

Automated review bots (such as Devin) get at most **2 review rounds** per PR—and **0 rounds** for Codex (ignore Codex comments unless one proves a concrete P0/P1 defect). On any round, only P0/P1 findings that pass the Reality Gate trigger another code push; everything else gets a one-line reply explaining why it is declined and is resolved immediately—never bounced back to a builder.
