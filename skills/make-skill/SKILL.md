---
name: make-skill
user-invocable: true
disable-model-invocation: false
description: "Use only when the user asks for make-skill, to create, edit or rename a skill, or to turn a recurring request into one."
---

Start with a real request and the difference this skill should make. Look at what happened last time and what the user had to repeat or correct. Check nearby skills before adding another. If one instruction would fix the problem, prefer that to a new workflow.

For a thinking skill, understand what the user wants to be able to see that they're missing now. Try the wording on unrelated problems. Notice what it quietly assumes about the subject or how the answer should look. Keep the parts that open up the kind of thinking they asked for.

For repeatable work, be precise about the steps where a mistake matters and how to verify the result. Cut anything that doesn't change behavior. Keep occasional details in references and automate repeated mechanical work when it pays off.

Let the user read the full wording before installing a new skill or a substantial rewrite, unless they ask to skip that. Show a real example when the effect is hard to judge from the text. Don't ask them to review wording they're already approved.

Choose a short name they can say aloud and a one-sentence description that distinguishes asking for the skill from merely mentioning the topic. Make a skill useful on its own. Add a dependency only if the work actually needs it.

Keep the folder name and the `name` field the same, and update live references when you rename. Try a real request and a nearby request that shouldn't trigger it. Check that the result improves the original problem, not just that the right skill opened. Report what changed, what you tested and any gaps.
