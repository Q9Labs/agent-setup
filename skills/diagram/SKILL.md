---
name: diagram
description: "Use only when the user asks for diagram or to draw one, or asks to have something explained visually."
---

# Diagrams

A good diagram answers one question at a glance, and its caption states the answer in words. Pick the kind first, then draw.

## 1. Name the questions and pick the kind

Write down who reads it, what they know, and the questions to answer. New readers need a ladder of small figures; experts need one dense map. Review the table below, pick one kind per question (usually 1–4 figures), and note in the brief each kind picked plus the strongest kind rejected and why.

| Kind | The question it answers | Draw it as |
| --- | --- | --- |
| Comparison panels | How do these options differ? | 2–4 side-by-side panels with matching nodes/sizes, title above, consequence below. |
| Before and after | What changes? | Two panels; changed part in accent colour, rest grey. |
| Build-up ladder | How do I get from simple to real? | Series of figures, each adding one node or idea. |
| System map | What parts exist and how do they connect? | Rounded boxes grouped by owner/place, labelled arrows, service logos. |
| Zoom-in | What is inside this box, and which part is mine? | Group box holding parts, colour showing ownership. |
| Data flow | Where does data go and what transforms it? | Left-to-right pipeline; arrows name data, boxes name transforms. |
| Numbered flow | How does one request move through? | System map with numbered circles on arrows. |
| Sequence | Who talks to whom, in what order? | Columns per actor, time running down, phases as bands. |
| Flowchart / decision tree | What happens under which condition? | Diamonds or labelled forks with yes/no edges; one path per outcome. |
| State machine | What states exist and what moves between them? | Rounded states, event-labelled arrows; mark start and end. |
| Swimlane | Who does which step? | Horizontal lane per person/team with their steps inside. |
| Timeline | When does each thing happen and overlap? | Horizontal time axis with bars or dated marks. |
| Fan-out tree | How does it branch, scale out, or cascade? | Root on left, branches right, small circles for anonymous leaves. |
| Layer stack | What sits on top of what? | Stacked horizontal bands, top layer nearest user. |
| Data model | What is stored and how does it relate? | Entity boxes with key fields and cardinality-labelled relations. |
| Deployment | Where does each part run? | Boxes for machines, regions, or providers holding processes. |
| Anatomy | What are the parts of this one thing? | Single drawing with callouts to parts (packet, frame, screen). |
| Cycle | What repeats? | Loop of 3–6 steps with one arrow back to start. |
| Quadrant | How do options trade off on two axes? | 2×2 with labelled axes and options as dots. |
| Quantity sketch | How much more does one option cost? | Count the thing in the drawing (3 arrows = 3 uploads), or a small chart. |

## 2. House style

Two looks:

- **Explain (default):** Teaching figures starting from `references/explain-kit.html` (T3 inline theme variables, no page background/side padding, panels stack on phone). Max ~7 nodes per figure; flat rounded boxes (no shadows, gradients, or icons) with 1–3 word labels; small grey circles for anonymous peers; thin grey arrows with open heads. Consistent colour roles across all figures: purple = reader/their code, teal = system doing work, rust = cost/change/warning, grey = neutral peer/outside party (state colour roles in caption when non-obvious). Panel title names it; 1–2 line caption states the takeaway. Keep horizontal chains to ~5 boxes (T3 frame is 728px desktop / 360px phone).
- **Map:** Dense service maps: warm off-white page, thin-bordered boxes, brand logos, teal result arrows, navy request arrows, grey uncertain, amber partial.
- **Logos & taste:** Use real vendor logos from [svgl](https://svgl.app/docs/api) or the vendor's brand page, and never redraw one. Apply `design-ui`.
- **Client-facing diagrams:** Address client as "you", show only their side (no internal notes or pricing), use flowcharts with arrows (not numbered phases), landscape for decks.

## 3. Roles and delivery

- **Main model** owns meaning: questions, kinds, code-verified facts, nodes, arrows, labels, captions, and prose.
- **A small, fast model** can draw the layout and SVG if your harness has subagents. Give it the complete brief, the kit, output paths and `design-ui`. Otherwise draw it yourself.
- **Check and deliver:** Verify every node, arrow, direction, and caption against the brief and inspect rendered output for clipping/overlap. In T3, run `html_preview` in dark and light at default width and 390px, fix defects, then call `html_render` with `contentHeight` and link the editable HTML path. Outside T3, deliver HTML + PNG. Static diagrams only.
