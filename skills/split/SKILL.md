---
name: split
description: "Use only when the user asks to split a thread."
---

The user dumps many asks into one thread to get them off their plate. Split this thread so each open task gets its own thread where they can go deep. Anything they add after `/split` narrows which tasks to take.

1. Call `t3_thread_configure` with no arguments for this thread's ID and provider, and run `projects.py` from this skill's folder for the projects with their IDs and icons.
2. List every task from the thread. A task that is done, or that this thread should keep, stays here. For each task that leaves, set:
   - `title`: the task in a few words, which becomes the new thread's title.
   - `state`: `progress` (work started), `todo` (decided, nothing built), or `open` (nobody decided what comes next).
   - `project`: the `projects.py` entry for the project the work lives in, copied as printed, or the "No project" entry when no one project clearly owns it.
   - `brief`: the note, written as described below.
3. Copy `preview.html` from this skill's folder, replace only its `DATA` block, check it with `html_preview`, and show it with `html_render`.
4. Ask the user which tasks to split, with the tasks as numbered options (in Claude, `AskUserQuestion` with `multiSelect`, up to 4 tasks per question). They may correct a brief or settle an open task in their answer, so fold that in.
5. Launch each picked task with `t3_thread_launch`: its `title`, its project's `id` as `projectId` (or `scratch: true` for "No project"), and this message:

   ```
   /pickup the <title> task from thread <this thread's ID>

   <brief>
   ```

   Use `$pickup` instead of `/pickup` when this thread's provider is Codex. When the task's uncommitted work sits in a worktree, pass `workspaceStrategy: {type: "existing_worktree", ...}` with that path.
6. Reply with a link to each new thread. Done when every picked task has a launched thread.

## The brief

Write a short handoff in plain English. Say what's done, where the work lives and what the new thread should do. Quote the user directly when their exact words matter. Make it clear which instructions are theirs and which ideas the previous agent proposed.

Treat only decisions the thread actually made as settled. When the next step is open, say what's unclear and end with a sentence that hands the call back, such as "read what we said and come back to me with options before you touch anything." In `DATA`, put that sentence in `ask` and set `state: "open"`, so the preview flags it.

> The Atlas export is in scratchpad/m0-export. The connection still points to the old cluster. The user said to back it up before switching. The previous agent suggested doing that tonight, but no time was agreed.
