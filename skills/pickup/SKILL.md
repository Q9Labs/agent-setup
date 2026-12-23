---
name: pickup
description: "Use when the request refers to an attached thread, a previous conversation or another chat, whether to retrieve exact wording, explain a past decision, get context, continue work or start fresh."
---

What does the user want to bring over from the other conversation?

If they ask why we made a decision, find the discussion where we made it. Give them the answer and the evidence behind it. Leave the work where it is.

If they're continuing the work, pick up where they left off. Recover what they want, what they decided, what's still open and anything they asked us not to do. Check what's changed since. Look for messages the last agent never acted on.

If the previous run stopped halfway through, check what finished and what's still running. If you can't tell whether an action took effect, say so rather than risk doing it twice.

A fresh thread doesn't necessarily mean a fresh approach. They may be perfectly happy with the direction and just want a smaller conversation. If they want a rethink, bring over the facts, their constraints and what we've already tried. Give yourself a chance to form your own view before reading the previous agent's recommendation.

If your harness can list or read past threads, use that to find the conversation. Otherwise Claude Code keeps its history under `~/.claude/projects` and Codex under `~/.codex/sessions`. If several could match, ask the user to choose by title and time. For a long history, have a small, fast model read it with the user's current request in mind. Ask for the original passages behind anything that would change what you do. If the wording itself matters, get it verbatim.

If they just says “pickup,” bring them up to speed and stop. Use the same short, self-contained brief as a catchup. A reference alone doesn't transfer ownership. If they name a task to continue, carry on with that task. Move only the responsibilities you're taking over. A fresh start on the approach doesn't mean resetting live work or data.

Resolve what you can before bringing an old question back to them.
