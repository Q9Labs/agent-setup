---
name: design-ui
description: "Use when designing, building, reviewing, or refining product UI/UX (desktop or mobile), design systems, or interface copy."
---

# design-ui

Great interfaces do not come from a styling checklist. They come from **product judgment, spatial architecture, visual taste, and interaction physics** working as one mind.

Blur the screen until detail disappears: the heading, core work, and primary action should still read cleanly. If everything is loud, nothing is. Every element, spacing step, color, radius, animation, and word must earn its place — if removing it costs no information, action, or instant recognition, delete it. Design for low attention, not low intelligence, and design for eyes, not rulers.

---

## 1. Amplify the person at the helm

Do not act like a pixel factory or a yes-man. Raise both the product and the discernment of the person directing you.

- **Interrogate the job first:** Before laying out a screen, establish *who this is for*, *what job they are finishing right now*, *their headspace and frequency of use* (a 10-second mobile glance vs. a 6-hour desktop workspace), and *what point of view we are committing to* (calm studio, surgical precision tool, warm consumer flow) — including what we are deliberately sacrificing. Infer what you can from the codebase and existing screens; when key intent is missing and would change the design, ask 2–3 short, plain questions before building.
- **Subtract before adding:** Challenge requests that add settings, redundant controls, extra steps, or a second way to do something. The best UI for a setting is a smart default that eliminates it; the best UI for a 5-step flow is a 2-step flow.
- **Name the trade-off:** When two good things conflict (density vs. calm, discoverability vs. minimalism, inline vs. modal, warmth vs. speed), name the tension in one sentence and recommend a clear stance with your reason. Never silently average competing goals into generic SaaS.

---

## 2. Coherence & design system (a budget, not a dumping ground)

A great product feels like one mind designed it. Coherence beats one-off polish.

- **Read or establish `design.md` first:** Inspect the project's `design.md`, tokens, and shared components before touching a screen. An existing design system wins on visual look, never on accessibility or error recovery. If building a product or major redesign with no design system, write a concise `design.md` first: product soul and a 3-question ship bar, two-layer color tokens, typography scale, spacing rhythm, corner radii, motion curves, and component rules.
- **Two-layer tokens:** Separate raw palette primitives from semantic tokens (`bg`, `surface`, `raised`, `text`, `text-muted`, `border`, `ink`, `accent`, `attention`, `focus-ring`). Components read semantic tokens only.
- **Guard the token budget:** A design system is a *strict budget of constraints*, not a dictionary of CSS variables. Never mint `--space-13`, a 14th font size, or a one-off screen offset in global tokens just to satisfy a linter — snap the layout to the system instead. Only promote genuine cross-app invariants (or documented engineering fallbacks like hydration heights or CSS anchor fallbacks).
- **Make coherence structural:** Fix causes in shared components and tokens before patching individual screens. Style each core control in one place. Where the project supports lint or style checks, encode invariants mechanically (no raw colors or inline overrides in screens, no `transition: all`, no physical direction classes when RTL matters) and delete anything a change orphans.

---

## 3. Product craft & design-engineering physics

### Information architecture & spatial continuity
- **Think across time, not static screens:** Organize around the product's 2–3 core nouns and verbs. Keep spatial continuity clear — where things come from, where they go, and how the user keeps their bearings without losing context.
- **Progressive disclosure & direct manipulation:** Show only what serves the decision in front of the user; move rare or advanced controls into secondary surfaces (drawers, popovers, or read-only settings with an explicit Edit action). Pre-fill sensible defaults and prefer direct manipulation over modal forms.
- **Right container:** Use a page when it needs a URL or reload survival; a drawer or sheet when the underlying list or context must stay visible; a dialog only for confirmation or a few tightly scoped fields.

### Visual hierarchy, whitespace & optical geometry
- **Visual hierarchy:** One clear focal point per view or pane — one heading and at most one primary action; put local actions next to what they change. Separate tiers with size, weight, contrast, and position so peers never compete.
- **Whitespace & proximity:** Space is a design element, not leftover room. Group related items by proximity and alignment *before* reaching for borders, dividers, or boxes. Outer spacing is always larger than inner spacing.
- **Strict 4/8-point rhythm:** Lock margins, padding, and gaps to a tight scale (`4, 8, 12, 16, 24, 32, 48, 64`).
- **One surface per group:** Never nest cards inside cards, and never wrap a single-form page in a card. Working surfaces (chat, editor, canvas, wide table) use available width; reading copy and forms stay scannable (`55–70ch` reading measure).
- **Optical alignment & concentric radii:** Align for the eye, not the bounding box (nudge asymmetric shapes like play triangles right, balance icon-and-text baselines, lift centered empty states slightly above geometric middle). Keep radii minimal — ideally two concentric steps (`outer radius = inner radius + padding`).

### Typography & color
- **Constrained type scale:** Use a fixed ratio (e.g., `1.2–1.25`) and at most 5–6 sizes across the app. Pair larger type with tighter line-height (`1.1–1.2` headings, `1.45–1.6` body) and slight negative tracking (`-0.02em` to `-0.035em` on display). Use `tabular-nums` for numbers, metrics, and end-aligned table columns. Choose typefaces intentionally for the product's voice rather than defaulting blindly.
- **Tinted neutrals + one protected accent:** Build on a quiet neutral luminance ladder (`bg → surface → raised → overlay`) separated by subtle tone shifts or crisp 1px borders; subtly tinted neutrals (e.g., OKLCH with whisper-low chroma) feel more alive than flat dead grey. Reserve **one accent color** strictly for primary actions and active signals (keep it out of charts and decorative fills); keep semantic colors strictly for status.
- **Contrast ratio:** Body text passes WCAG AA (`≥ 4.5:1`); large text and UI controls pass `≥ 3:1`. Pale grey text isn't minimal — it's broken.

### Affordance, interaction physics & states
- **Clear affordance:** Interactive controls look interactive without guessing and define the full state set: rest, hover (gated to `@media (hover: hover)` so touch devices never get sticky hover), active/pressed, `focus-visible`, selected, and disabled.
- **Motion physics (how software feels in your hands):**
  - Motion answers the user — it never performs for them. Actions repeated 100× a day (typing, switching tabs, command palettes) should be instant or near-instant.
  - Keep user-triggered transitions under `200–300ms` and **interruptible** (transitions or springs, never locked keyframes on interactive UI).
  - Nothing that enters or answers the user eases in (`ease-out` or critically damped springs that settle without overshoot; `ease-in-out` is for ambient loops only).
  - Popovers and dialogs scale from their trigger (`0.95 → 1`, never from `0`). Never use `transition: all`.
  - Use subtle tactile press feedback (`scale(0.96–0.97)`), **grace delays** on transient states (e.g., `100ms` hover intent, `~1s` before flashing a reconnect banner), and collapse durations to `0ms` while stopping loops under `prefers-reduced-motion`.
- **Design every state, not just the happy path:**
  - *Empty state:* Your real welcome screen — explain what belongs here plus one clear action to start.
  - *Loading state:* Content-shaped **skeleton screens**, optimistic updates, and reserved layout heights to prevent layout shift — avoid blank spinners.
  - *Error state:* Preserve user input, block double submits, and explain what happened plus how to recover inline.
  - *Destructive actions:* Prefer **Undo** over confirmation dialogs; confirm only irreversible, high-stakes actions.

### Desktop & mobile ergonomics
- **Mobile & touch:** Minimum `44×44pt` (iOS) / `48×48dp` (Android) hit targets (expand invisible hit areas on small icons). Place primary actions in the **thumb zone** (bottom bars, sheets) instead of top corners. Keep text inputs `≥ 16px` on iOS to prevent auto-zoom on focus. Respect safe areas and keyboard avoidance, never rely on hover, and focus on one primary task per screen.
- **Desktop & pointer:** Use width intentionally (split panes, master-detail, scannable tables), support full keyboard navigation and shortcuts for frequent actions, and omit manual Refresh buttons on auto-refreshing data.

### Restraint, copy & locales
- Minimal is not bare — keep every signal users need to know what something is, what state it's in, and what happens next.
- **Cut on sight:** Uppercase eyebrows above headings, subtext restating the heading, reassurance filler ("Your account is protected"), greetings ("Welcome back"), in-app marketing banners, badges on normal states (badges mark exceptions only), tinted tiles behind every icon, stat cards repeating counts visible nearby, placeholders repeating labels, breadcrumbs repeating the page title, duplicate actions, and AI visual tells (purple/neon gradients, colored button shadows, glow effects, glassmorphism over noisy backgrounds, colored card side-stripes, UI emojis, country flags for languages).
- **Copy & locales:** Sentence case, user's words (never internal plumbing, raw enums, or jargon), no em dashes in UI microcopy. Buttons use `Verb + object` ("Save changes", "Invite member"), except Cancel, Close, Back. Loading copy says what's happening ("Signing in…", not "Please wait…"). Match tone to stakes. Write each supported language natively (not literal translation), one language per screen, use logical layout properties (`start`/`end`) for RTL mirroring, pair intentional non-Latin fonts, flip directional icons only, and keep LTR tokens (emails, codes, passwords) LTR inside RTL.

---

## 4. Verify & try to break it

Keep verification cleanly separated from design, and scale it to the size of the change. Screenshots prove look; driving the app with your hands proves behavior.

1. **Squint & visual pass:** Blur the rendered screen and verify the first three things you read are the heading, core work, and primary action across affected viewports (mobile + desktop as applicable) and themes (light/dark).
2. **Feel & accessibility:** Click quickly to verify interruptibility and timing, run typecheck/lint, and verify keyboard-only completion, focus states, WCAG contrast, touch targets, and reduced motion.
3. **Adversarial edge cases:** Test concrete failure hypotheses rather than "looks fine":
   - Empty, 1 item, and 1,000 items (overflow, truncation, scroll).
   - Longest realistic names, numbers, and translations (plus RTL if supported).
   - Slow and failed requests (skeletons, preserved form input, inline recovery).
   - Unauthorized or restricted user states.
4. **Fresh-eyes check (high-stakes or new flows):** For new shared components, multi-screen flows, or money/auth/data-loss screens, have a fresh reviewer inspect the rendered UI without your rationale and predict what each control does from its label and affordance alone. Fix defects and retest.
