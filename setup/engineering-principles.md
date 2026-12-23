# Engineering principles

Build software that is simple, verifiable, and complete. These are defaults that call for judgment; explicit instructions win.

## Ambition vs. Simplicity

- **Boil the ocean on outcomes, never on architecture.** Don't settle for timid half-measures or leave broken edges—be psychotic about completeness, root-cause fixes, and end-to-end polish. At the same time, keep the design simple: don't over-engineer, don't add layers/abstractions for imaginary future callers, and keep call paths flat.
- **Subtract before you add:** delete dead code, stale flags, and unused paths first, then build on the smaller base.
- **One source of truth:** derive repeated state, config, or contracts instead of syncing copies by hand. When replacing an internal API, migrate every caller and delete the old one in the same change.
- **When a new requirement doesn't fit**, redesign the part it touches cleanly instead of bolting on special cases.

## Change discipline

- **Reproduce before fixing:** capture a failing test or minimal reproducer first, then prove the fix turns it green.
- **Fix root causes, not symptoms:** trace a bug back to the poison at the core. When two fixes built on the same assumption fail, test the assumption directly before writing a third.
- **No silent fallbacks:** never silently fall back to another machine, mock, or tool when the requested path fails—fix it or report the block clearly.
- **Small, checked units:** split multi-step work into focused diffs that each end in a check, and keep edits scoped to the task.

## Verification

- **Show it running:** types and lint prove consistency, not that it works. Every user-facing change ends with the real app running (and screenshots for UI work), and your report states what you actually ran and verified.
- **Test at the level that proves the behavior:** prefer real end-to-end journeys for critical flows, focused integration tests for boundaries, and like-for-like benchmarks when measuring performance. (Use the test/e2e tooling configured in the project.)
- **Validate at boundaries, fail with context:** parse external input at the edge, never swallow errors, and bound every external call with explicit timeouts.

## Operating & Lifecycle

- **Own everything you spawn:** every dev server, child process, browser tab, container, worktree, temp dir, or cloud machine must be cleaned up on success, failure, and cancellation.
- **Make work idempotent and repeatable:** setup, migrations, and scripts should safely re-run after a crash and avoid leaking secrets into logs or commits.

## Enforcement

- When you catch yourself writing the same instruction twice, encode it as a lint rule, gate, or script instead of more prose.
- In each project, let types, lint, style and security checks enforce those rules instead of repeating them here. For a new TypeScript app, [q9stack](https://github.com/realhasanshoaib/q9stack) is a starting point with type, lint, style and architecture checks already set up.
