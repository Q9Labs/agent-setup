#!/bin/sh
# Makes one scheduled task run in its project's own folder instead of a fresh git worktree.
# T3 reads the row at each run, so the change applies from the next run on.
[ -n "$1" ] || { echo "usage: use-checkout.sh <scheduled-task-id>" >&2; exit 2; }
out=$(sqlite3 "$HOME/.t3/userdata/statev2.sqlite" \
  "PRAGMA busy_timeout=5000;
   UPDATE scheduled_tasks SET workspace_strategy_json='{\"type\":\"root\"}'
   WHERE task_id='$1' RETURNING title, workspace_strategy_json;" | tail -n +2)
[ -n "$out" ] || { echo "no scheduled task with id $1" >&2; exit 1; }
echo "$out"
