#!/bin/sh
# Prints what step 3 of the schedule skill checks for one task, read-only.
[ -n "$1" ] || { echo "usage: check.sh <scheduled-task-id>" >&2; exit 2; }
sqlite3 -line "file:$HOME/.t3/userdata/statev2.sqlite?mode=ro" \
  "select title, enabled, json_extract(model_selection_json,'\$.model') as model,
          workspace_strategy_json as workspace, next_run_at as next_run_utc, prompt
   from scheduled_tasks where task_id='$1'"
