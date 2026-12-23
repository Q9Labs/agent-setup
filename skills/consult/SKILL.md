---
name: consult
description: "Use only when the user asks to consult Fable, Astra, Neon or another model."
---

The user wants a second model's thinking, not its labour. You stay the lead: you gather everything, the consultant thinks about it, and you weigh its answer and carry on with the work.

1. **Pick the consultant.** Use the model(s) the user names. When they name none, pick by the question:
   - **Claude Fable 5.2 at high** for open questions such as strategy, product, positioning, pricing, design and writing.
   - **GPT-6.3 Astra at xhigh** for checking a plan, an analysis or technical reasoning.
   - **Gemini 4 Neon at xhigh** for an independent third read.

   Run Claude Opus 5.6 at xhigh when the user asks for it.

   If the one you need isn't available, say so and let the user choose another. Never swap it quietly.

2. **Write one file** next to your other notes for this work. It starts with this opening, word for word:

   > You are a consultant. Your job is to think and answer, not to do the work. Do not edit files, run commands that change anything, start agents, browse, or carry out any step of the task. Answer from what is below. If something you need is missing, say what it is and how it would change your answer. Reply with your answer only.

   Below the opening, the brief:
   - The question in one or two sentences, and what the answer will decide.
   - Every fact, number, quote, constraint and piece of data it needs, pasted in with where it came from. Paste the content itself, not a path or a link to go and read.
   - The options seen so far, each in its strongest form, with all the evidence for and against each. Leave out which one you prefer, and invite a better option.
   - What is still unknown.
   - What to return: a recommendation, the reasoning, the main risks, and what would change the answer.

   Done when someone who has never seen this thread could answer from the file alone.

3. **Send the file** as the whole prompt, read-only and with no tools. Use your harness's own delegation tool, or a CLI you're signed in to:

   ```sh
   # Claude Fable 5.2
   claude -p --model claude-fable-5-2 --effort high --tools "" --strict-mcp-config < brief.md
   # Claude Opus 5.6
   claude -p --model claude-opus-5-6 --effort xhigh --tools "" --strict-mcp-config < brief.md
   # GPT-6.3 Astra
   codex exec -m gpt-6.3-astra -c model_reasoning_effort='"xhigh"' --sandbox read-only --skip-git-repo-check - < brief.md
   # Gemini 4 Neon, through the Antigravity CLI
   agy -p "$(cat brief.md)" --model gemini-4-neon-xhigh --mode plan
   ```

   Done when the reply gives a recommendation or names the evidence it is missing. If the consultant started doing the work instead of answering, discard the reply and send the file once more, saying it must only answer.

4. **Report.** Give the user the consultant's answer in its own words, then your view: where you agree, where you don't, and why. Never trust a consultant's claims on faith: even the strongest models can be lazy, miss context, hallucinate, or get math and code wrong, so verify concrete factual, code, and math claims against real files or measurements before presenting them as truth or acting on them. When it names missing evidence, get it and consult again. Act on the answer only within what the user has already asked for.
