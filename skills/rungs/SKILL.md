---
name: rungs
description: "Use for rungs, architecture walkthroughs and requests to explain how a system or part of it works, including a single component."
---

# Rungs

Start with what the user wants to understand. These are places to look, not sections to fill.

## The ladder, top to bottom

1. **Purpose.** What the system is for, what it refuses to do, who calls it and what it calls.
2. **Topology.** The running parts: processes, machines, stores and queues, and which part talks to which over what protocol.
3. **Journey.** One real request followed hop by hop from the user's action to the final state, with the names the code uses for each call, message and credential.
4. **State.** The core data model, which part owns each piece of state, what survives a restart and what is rebuilt, and the invariants that must hold.
5. **Mechanism.** How the hard part works: the algorithms, control loops and concurrency model (who runs, who waits, what bounds the work), and which library does the heavy lifting versus code written here.
6. **Code map.** Where each rung above lives: entry points, packages, and the few largest or most tangled files.

Move between these levels as the question demands. Start where the user's understanding runs out. Step back when the purpose is unclear. Follow one real request through the code when the explanation sounds abstract. Sometimes one hop is all they're missing.

## The lenses

What else would help them understand what they're looking at?

- **Failure.** What happens when each part dies, stalls or lies, and how the system and its clients recover.
- **Evidence.** What a test, proof or production run has shown, and what is only assumed.
- **Change.** How it is deployed, switched on and rolled back, and which parts are costly to change.
- **Limits.** Capacity, cost, and the first thing that breaks under load.
- **Trust.** Who can call what, with which credential, and what crosses a tenant or network boundary.
- **Decisions.** The choices that shaped it and the options rejected, with the reason.

## Writing it

Check the implementation. Link the code that settles the question and distinguish what you verified from what you're inferring. Draw the parts or the journey when that makes it easier to follow. Can the user now predict what would happen in the situation they care about?
