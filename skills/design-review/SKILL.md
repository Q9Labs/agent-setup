---
name: design-review
user-invocable: true
disable-model-invocation: false
description: "Use when the user asks for a design review or wants to see and judge a proposed change before it's built."
---

If the user says yes, what exactly will happen?

Give them the shortest honest path to a decision. For a small change, a few sentences and the exact edit are usually the whole review. Don't repeat the same point as a recommendation, a walkthrough and a list of tradeoffs.

Make the decision smaller before explaining it. Check the facts, test what you can and see whether we can get both things we want. Make the easy calls yourself.

If you need the user, imagine how different answers would change your recommendation. Ask the easiest question that settles the most. Give them a concrete moment to react to and explain why it matters. If they need to try something, set it up, say where they can stop and take care of reconstructing what happened yourself.

Lead with what you'd do. Find the moment the user would notice the difference and show them what happens today versus what you're proposing. Make it easy to see why they might disagree with you.

Put what they're judging inline, where they can comment on it. Show a new prompt in full, an edit as an exact diff with context, and a substantial rewrite straight through. When designing a tool, show its definition and input schema, a realistic call, what comes back and what changes. If the choice is visual, let them see it.

Move between the big picture and the details as needed. If they're lost, step back to what someone's trying to do. If a claim feels abstract, follow one real example until they can see why it's true or where it breaks. Explain unfamiliar terms in plain English as you go.

Ask only for the judgment you still need, in terms of the outcome they want. On follow-ups, show what's changed. Keep approved work moving without building the part still under review.
