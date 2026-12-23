---
name: checkpoint
user-invocable: true
disable-model-invocation: false
description: "Use to save this thread's state when the user asks for a checkpoint or before a real handoff, compaction or pause in long work, not for a status update."
---

# Checkpoint

Before a handoff, pause or compaction, update the thread's note in `scratchpad/`. Imagine coming back with none of this conversation in memory. What would you be annoyed to have to figure out all over again?

Preserve the user's decisions and holds in their own words where they matter. Keep them distinct from what an agent recommended. Distinguish what was attempted from what you verified. For anything still running or uncertain, leave a way to check the result. Point to the actual artifacts and the next unresolved question. Replace stale state as you go.

Link the note when done.
