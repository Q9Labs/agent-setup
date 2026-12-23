---
name: schedule
description: "Use only when the user asks to schedule work, or to run something later, on a repeat, or on a webhook."
---

Each run starts in a fresh thread that carries its own context and links back to this thread, so this thread stays quiet.

1. **Settle the run.** Take each of these from what the user said, and ask only for what you can't infer:
   - The task in one sentence, and what done looks like.
   - When: an interval, a time of day on chosen weekdays, one date (`{type:'once', runAt}`), or a webhook.
   - The model: the one the user names; otherwise a small, cheap one, which is enough for most watching and routine work.
   - When it stops: after one run, after a date, or on a condition. Say what a missed run should do: run late, or skip.

2. **Write the prompt** for an agent with no memory of this thread, in this order:
   - Where things stand and the facts the task needs, in the user's words where you have them. Then: `Source: $pickup <this thread's id>, for context only. Read it only if the facts above are not enough, and continue just the task below.`
   - "This is a scheduled run, not a message from the user." Then what they have already approved, and nothing more.
   - The task, its done condition, and the report: lead with what needs the user.
   - The stop rule, naming the task by ID: "If today in <time zone> is before <date>, reply `Not yet`, settle this thread with `t3_thread_organize`, and stop." and "Then delete scheduled task <TASK_ID> with `delete_scheduled_task`." For a webhook, put the event fields the task needs into the prompt as placeholders, such as `{{body.action}}`.
   - "When nothing needs the user, settle this thread with `t3_thread_organize` as your last step."

3. **Create it disabled** with `schedule_task`, `enabled: false`, `bindToCurrentThread: false`, a title that says what and when, and a stable `clientRequestId`. A run inherits the model of the thread that creates it, so when the chosen model isn't yours, use `delegate_task` (mode `wait`) on that model with one job: call `schedule_task` with your exact arguments and return the result. Then replace `<TASK_ID>` in the prompt with the returned ID using `schedule_task` with `scheduledTaskId`.

   An unbound task made over MCP always gets a fresh git worktree from `origin/main`, so every run fails with "Workspace preparation failed" in a project without that branch, including "No project". There, run `use-checkout.sh <id>` from this skill's folder so it runs in the project folder. Updating with `schedule_task` and `scheduledTaskId` can't change the workspace, and passing `bindToCurrentThread` to it puts the worktree back, so run the script again after that.

   Check it, then enable it with `schedule_task` and `scheduledTaskId` (`enabled: true`). Done when `check.sh <id>` from this skill's folder shows it enabled, with the chosen model, a workspace that can start, the prompt with its own ID, and the intended `next_run_at` in UTC. A webhook has no next run; it is done when `schedule_task` returned its `webhookUrl`.

4. **Tell the user** in one line: the title, when it runs, the next run in their local time, the model, and when it stops. For a webhook, give the URL, or say T3 Connect remote access is needed when there is none.
