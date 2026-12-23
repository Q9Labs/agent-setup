---
name: eval-skill
user-invocable: true
disable-model-invocation: false
description: "Use when the user asks how well an agent skill works, where it falls short or how it compares with an alternative, not for model or product evals."
---

What was this skill supposed to make easier for the user? Where did they still have to do the work themselves?

Search real conversations for the task as well as the skill's name. Include times it helped, got in the way or should have shown up and didn't.

Read the request, inspect what the agent actually did, then see what happened next. Pay attention to comments on individual passages. The user can love one part of an answer and want to throw away the rest.

Suppose they say no to a design. Did the review make a flaw obvious, or did they give up trying to understand the proposal? The same reply could be evidence of success or failure.

A skill can open and be ignored. An agent can follow it perfectly and still give a bad answer. Check what actually ran, including the model and skill version when known. Look at the surrounding instructions and tools before attributing the result to the skill. Say what you couldn't establish.

Show the user the most revealing example and what you'd have done instead. What change would have made that possible? Would it have spoiled a case we liked? Recommend the smallest fix that holds up, even if it belongs somewhere else. If you'd leave the skill alone or retire it, say why.

## Test the difference

Run a controlled comparison as part of the evaluation. Pick a real request that exposed the problem and one the skill already handles well. Decide what would make the result better for the user before you see the answers.

Did the agent choose the right skill, did it get the result right, and how much was left for the user to do? Judge these separately. A good answer without a skill can be the right outcome.

Before the comparison, decide what genuinely needs the user. Then try to use each answer. Count the avoidable steps it leaves them. Show the most costly one if there is one. Could the agent have found the missing fact, done the calculation or delivered the thing it described? Their judgment is valuable. Making them reconstruct the choice is extra work. A short answer can leave more work than a long one.

Give the agent the files and tools it would normally have for the task. If the test blocked a path it needed, fix the test before drawing conclusions about the skill. Check what each tool returned, not just what the agent tried to open.

Try the same request with and without the skill. If you're proposing a rewrite, try that version too. Use fresh sessions with the same model, effort, tools and starting state. Check what each session actually loaded. A second copy of the skill can spoil the comparison.

Keep the agents unaware of the experiment. Simulate actions that would change real accounts or send anything. Judge the work itself, without knowing which version produced it when you can. Repeat close calls. When you tune a skill on a failure, keep a similar request out of the rewrite and try it afterward. For matters of taste, use the user's actual edits and choices. Label your own preferences as yours.

Show what improved, what got worse and any work that moved back to the user. Don't credit a shortcut that hides a material mistake or gives away their decision. Include time, retries, tokens and actual cost where known. Say what you couldn't test and why. Don't mistake a missing measurement for zero.

Start small and stay within the usual approvals. Don't schedule recurring runs unless asked.
