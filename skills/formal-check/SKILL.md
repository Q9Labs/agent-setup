---
name: formal-check
user-invocable: true
description: Use only when the user asks for formal-check, to formally verify code or a system, model-check a state machine, or prove a system invariant.
disable-model-invocation: false
---

# Formal check

Check a consequential property where races, retries, or unusual inputs are hard to cover with ordinary tests.

1. Read the relevant code and choose a specific property and failure that would harm users. Name the states, transitions, external boundaries, and assumptions. If the user named an area, start there.
2. Choose the least costly tool that answers the question. A model checker suits event ordering; a code-level verifier or solver may suit properties of actual code. Use generated tests against real code when no suitable verifier exists, and call them tests, not a proof. For TLA+, use everystate (see "TLA+ with everystate" below) unless the model needs something it lacks.
3. Build a reproducible check with pinned tools and one command. Keep the model and check near the covered code when practical. Record which functions and code revision the model describes, the state bounds, atomic steps, fairness assumptions, and omitted behavior.
4. Check the property and translate each counterexample into a short sequence in the system's own terms. Show that each property fails on a deliberately broken model or implementation, then restore it. Keep the broken variant as a second `.cfg` so the failure stays reproducible. Do not weaken a property or model to hide a finding.
5. Connect the model to the implementation through executable conformance or model-based tests where feasible. With TLA+, log the real system's steps from an integration test that exercises retries and failures, and check the log with `everystate conform`. Try a scratch change to real code that breaks the property and confirm the implementation check catches it. If the model cannot detect implementation drift, say so; a passing model is not proof of the code.
6. Run a suitable bounded check in existing CI for relevant changes, with deeper runs on a schedule or before release when warranted. If CI is unavailable, provide the command and report that it runs manually. Keep the model and coverage record current when covered code changes. Add a small project-local skill when maintenance needs project-specific judgment; point it to the covered code and check instead of duplicating them. Report the tool and version, property, result, bounds, assumptions, runtime when measured, counterexamples, and what remains unverified.

## TLA+ with everystate

[everystate](https://github.com/mattzcarey/everystate) is a TLA+ model checker in Rust with no Java. It reads ordinary `.tla` and TLC `.cfg` files and gives TLC's output and exit codes, so TLC specs and docs carry over. It matches TLC on result and exact state counts across the tlaplus/Examples corpus, and its README has the full command reference. Its own agent skill (`skills/formal-verification` in the repo) has a worked retry-and-charge example and the full `conform` trace format, which is worth reading before a first model.

Pin it in the project (`pnpm add -D everystate@<version>`, then `pnpm exec everystate`) or call `pnpm dlx everystate@<version>` in scripts and CI. 0.4.1 is the version last checked here. Plain `npx everystate` has failed with "command not found" where `pnpm dlx` worked, so don't rely on npx.

```sh
pnpm dlx everystate@0.4.1 -json Spec.tla
pnpm dlx everystate@0.4.1 -config SpecBroken.cfg Spec.tla
pnpm dlx everystate@0.4.1 conform -trace run.jsonl Spec.tla
```

- `-json` prints one result object on the last line, with the shortest counterexample trace as `{action, state}` steps. Exit 0 means every reachable state passed, 11 deadlock, 12 invariant, 13 liveness, and 150 or 151 a parse error in the spec or `.cfg`.
- `conform` exits 0 when the logged run is a behaviour of the spec, 20 when it isn't (the report names the first unmatched line), and 12 when the spec allows the run but the run breaks an invariant, which means the model is wrong. Fix missing or repeated logging before reaching for `-hidden` or `-stutter`.
- `-workers auto` searches on every core with the same results. `-simulate num=N -seed S` checks random behaviours of a model too large to enumerate, and a pass there covers only the behaviours generated, so report it as a test. `everystate pcal` translates PlusCal.
- State lives in memory, so a few million distinct states is the practical ceiling. Run long checks on a machine with memory and cores to spare.

Fall back to TLC (pinned `tla2tools.jar`) when a model needs disk-backed state beyond memory, labels or subexpression selectors, or Java module overrides. Use Apalache when a bounded symbolic check suits better than enumeration, and TLAPS for a proof that holds for every size. Say in the report which tool ran and why.
