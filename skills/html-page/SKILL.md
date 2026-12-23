---
name: html-page
description: "Use only when the user asks for html-page, or asks to see or show something as a page."
---

# HTML page

The user reads a page in a minute or they don't read it. Build one self-contained HTML page in the house style, show it in chat, and keep the written reply to what the page doesn't say.

1. **Say the point first.** Write the one sentence the user should leave with. When something needs them, lead with that decision or action and its deadline; otherwise lead with the answer. Only an ask you have verified goes under "Needs you": work that agents still owe, stale failures and unsure items go lower, labelled as what they are. Done when the sentence is written and you have checked every item under "Needs you".
2. **Pick the visual from the content**, then cut everything that isn't the answer to one question.

   | The content is | Use |
   | --- | --- |
   | A status of many items | Status rows, worst first; bars when one number compares them |
   | Things over time, or who owes what | Timeline with a Today line |
   | A system, pipeline or handoff | Flow of named steps |
   | Options with trade-offs | Table, with your recommendation as its first row |
   | A change | Before and after side by side |
   | A trend or a share | One chart, one question |
   | Too much to read, or the user asks for a video | Short silent scene player |

   When two visuals would fit, build the better one. When a short answer is clearer than any page, give the short answer. Done when you can name the one question the page answers and the visual that answers it.
3. **Write the page** from `references/house-style.md`: paste its CSS block, use its components, one file, no framework, no remote assets. Copy is plain words, sentence case, no em dashes. Every number says what it counts. Done when the page is one file that renders offline with no network requests.
4. **Check it** against the `design-ui` skill: blur it and name the first three things you see, remove each element that doesn't change what the user does, and use every control. In T3 Code call `html_preview` at the chat width (about 730) and at 390: no horizontal scroll, text readable, the first thing you see is the point, console clean. Then `html_render` so the page shows in the thread, with a reply that adds only what the page doesn't say. Outside T3, save the file next to the source work and open it.
5. **When the page is shared by link**, add the preview card from the Sharing section of the reference, deploy only when the user has asked for it, and report local and hosted separately.

Report what you could not see or verify on the page itself, in a meta line, not only in chat.
