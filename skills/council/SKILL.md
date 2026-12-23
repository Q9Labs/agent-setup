---
name: council
description: "Use only when the user says council."
---

The user wants independent reads from models of different providers. You stay the lead: you gather the material, the council members judge it read-only, and you weigh what they return.

1. **Pick the members.** Use the models the user names. When they give a number, run only that many. Otherwise run these four in parallel:
   - GPT-6.3 Astra at xhigh
   - Claude Fable 5.2 at high
   - Claude Opus 5.6 at xhigh
   - Gemini 4 Neon at xhigh

   They span three providers on purpose, because models from one family tend to share blind spots.

   A named member that is unavailable is reported, never replaced by another model.

2. **Prepare neutral evidence.** The lead gathers the user's request, relevant data, source excerpts, alternatives, checks, and unknowns before the council starts, directly or with a subagent. Include requirements the user actually set, but do not invent constraints or frame the decision to favor an answer. Represent opposing evidence fairly, label uncertainty, and give every member the same material without the lead's recommendation or other members' views. Give them enough to judge rather than dumping whole repositories or raw logs on them. Put the material in a shared file when useful, or include it in the prompt if a member cannot read that file. For a code change, include the base and exact head SHA.

   Ask members to judge the supplied material read-only, with findings, evidence, and a verdict. They may read the supplied files, but do not edit files, change state, browse, search the repository, run checks, or start agents. If evidence is missing, they should return what they can judge and say exactly what they need and why, without guessing. The brief is ready when a reader who has not seen this thread can judge it or identify the missing evidence.

3. **Send it.** Launch all members in parallel in the same turn with the same brief. Each one gets a fresh, read-only session that knows nothing about this thread. Use your harness's delegation tool, or the CLIs you're signed in to:

   ```sh
   codex exec -m gpt-6.3-astra -c model_reasoning_effort='"xhigh"' --sandbox read-only --skip-git-repo-check - < brief.md > astra.log
   claude -p --model claude-fable-5-2 --effort high --tools "Read" --strict-mcp-config < brief.md > fable.log
   claude -p --model claude-opus-5-6 --effort xhigh --tools "Read" --strict-mcp-config < brief.md > opus.log
   agy -p "$(cat brief.md)" --model gemini-4-neon-xhigh --mode plan > neon.log
   ```

   Wait for all judges to finish before weighing results.

4. **Fill gaps and loop only when needed.** If members request evidence, the lead gathers it or sends a subagent, then adds it to the shared evidence. Send a follow-up to the requesting member's same model as a fresh session, with the original brief, new evidence, and that member's own earlier findings when needed. Keep the lead's and other members' judgments out of the evidence. If the new evidence affects another member's judgment, share it and get their updated judgment before treating their conclusions as agreement. Do not count a request for missing evidence as a review round. Fix substantiated findings; re-run only when a meaningful fix or new evidence warrants it, not to force agreement. Stop after 3 substantive review rounds or when no further review is needed. Report unresolved disagreements and unavailable evidence.

5. **Report.** First the findings all members agree on, then the disagreements with who said what, then your recommendation. Say which members ran and which did not. Never trust any council member's claims on faith: even the strongest models can be lazy, miss context, hallucinate, or get math and code wrong. Verify concrete factual, code, and math claims against real files or measurements before presenting them as truth or acting on them.
