# House style

Dark, dense and calm, like an arrivals board: each item carries its next step next to it. Paste the CSS block below into the page's `<style>` unchanged, then use the classes. Add classes only when no component fits.

## Rules

- Dark panels on a transparent page. Inside T3's `html_render` the page background stays empty and there is no outer card. In a standalone file add `body{background:#05090B;margin:0;padding:24px}`.
- One `.pg` grid of `.mod` panels: two columns from 1100px, one column below. Stack several panels in one column with `.col`; give a panel that spans both columns `.wide`. A panel holds one question; its `h2` names the question or the answer.
- First panel is the point: what needs the user when something does, otherwise the answer. Then evidence, then detail.
- Normal states are plain text. A dot and its word (`.st`) marks an exception or a state that differs between rows. Colour is never the only signal.
- Colour roles: `--cyan` is now, primary and "from you"; `--peach` is secondary and "to you"; `--good`, `--watch`, `--bad` are result against plan; `--sky` and `--sand` are extra series; `--mute` is everything secondary. Full strength, no tints with borders.
- Type scale: 26 title, 17 panel heading, 46 big number (30 on phones), 20 unit and sub-title, 15 row title, 14 body, 13 meta and labels, 12 axis (smallest). Weights 400, 500, 600 only. Figures are tabular.
- Spacing: 14 between panels, 16 panel padding, 12 inside a panel, 10 row padding. Radii: 12 panel, 10 inner card, 8 tile, 999 pill.
- Font: Jost where installed, then Avenir Next, then the system font. Do not load a remote font.
- No emoji, gradients, glows, side stripes on cards, icon tiles or eyebrow labels. Use inline SVG or Hugeicons for icons, drawn plain.
- Animation only explains something (a line drawing, a bar filling) and stops under `prefers-reduced-motion`.

## CSS

```css
:root{--night:#091215;--panel:#0F1B20;--panel-2:#13232A;--line:rgba(255,255,255,.08);--text:#E9EFF1;--mute:#8C9AA2;--cyan:#06CBDE;--peach:#F6DFCE;--good:#3DD68C;--watch:#F5A524;--bad:#F2555A;--sky:#5AA9FF;--sand:#D9B88F}
.pg{font-family:Jost,"Avenir Next",ui-sans-serif,system-ui,sans-serif;color:var(--text);font-variant-numeric:tabular-nums;line-height:1.35;display:grid;gap:14px;max-width:1240px;margin:0 auto}
.pg h1,.pg h2,.pg h3,.pg p{margin:0}
@media(min-width:1100px){.pg{grid-template-columns:1fr 1fr;align-items:start}.pg>.top,.pg>.wide{grid-column:1/-1}}
.col{display:grid;gap:14px;align-content:start}
.top{display:flex;justify-content:space-between;align-items:flex-end;gap:12px;flex-wrap:wrap}
.top h1{font-size:26px;font-weight:600}
.meta{font-size:13px;color:var(--mute)}
.mod{background:var(--panel);border-radius:12px;padding:16px;display:grid;gap:12px;align-content:start}
.mod-h{display:flex;justify-content:space-between;align-items:baseline;gap:10px;flex-wrap:wrap}
.mod-h h2{font-size:17px;font-weight:600}
.big{font-size:46px;font-weight:600;line-height:1.05}
.big small{font-size:20px;font-weight:500;color:var(--mute);margin-inline-start:6px}
.st{display:inline-flex;align-items:baseline;gap:6px;font-size:13px;font-weight:500;white-space:nowrap}
.dot{display:inline-block;width:9px;height:9px;border-radius:50%;background:var(--c,var(--mute))}
.good{--c:var(--good);color:var(--good)}.watch{--c:var(--watch);color:var(--watch)}.bad{--c:var(--bad);color:var(--bad)}.now{--c:var(--cyan);color:var(--cyan)}
.rows{display:grid}
.row{display:grid;grid-template-columns:1fr auto;gap:12px;align-items:center;padding:10px 4px;border-top:1px solid var(--line)}
.row:first-child{border-top:0}
.row .title{font-size:15px;font-weight:500}
.row .by{font-size:13px;color:var(--mute)}
.bars{display:grid;gap:8px}
.bar{display:grid;grid-template-columns:150px 1fr 44px;align-items:center;gap:10px;font-size:13px}
.bar .t{height:12px;background:var(--panel-2);border-radius:6px;overflow:hidden}
.bar .f{height:100%;border-radius:6px;width:var(--w);background:var(--c,var(--cyan))}
.bar .v{text-align:end}
.tbl-wrap{overflow-x:auto}
.tbl{width:100%;border-collapse:collapse;font-size:14px}
.tbl th{font-size:13px;font-weight:500;color:var(--mute);text-align:start;padding:6px 8px}
.tbl td{padding:9px 8px;border-top:1px solid var(--line)}
.tbl .num{text-align:end}
.flow{display:flex;flex-wrap:wrap;gap:8px;align-items:stretch}
.step{flex:1 1 140px;min-width:0;background:var(--panel-2);border-radius:10px;padding:10px 12px;font-size:14px}
.step b{display:block;font-weight:500}
.step span{font-size:13px;color:var(--mute)}
.arr{align-self:center;color:var(--mute);font-style:normal}
.lanes{position:relative;padding-top:22px}
.lane{position:relative;height:46px;border-top:1px solid var(--line)}
.lane .name{position:absolute;inset-inline-start:0;top:4px;font-size:12px;color:var(--mute)}
.pdot{position:absolute;top:24px;width:14px;height:14px;margin-inline-start:-7px;border-radius:50%;border:2px solid var(--panel);background:var(--c,var(--cyan))}
.today{position:absolute;top:0;bottom:0;width:2px;background:var(--cyan)}
.today span{position:absolute;top:0;inset-inline-start:6px;font-size:12px;color:var(--cyan)}
.axis{position:relative;height:18px;font-size:12px;color:var(--mute)}
.axis span{position:absolute;transform:translateX(-50%);white-space:nowrap}
.axis span:first-child{transform:none}
.axis span:last-child{transform:translateX(-100%)}
.legend{display:flex;gap:16px;flex-wrap:wrap;font-size:13px;color:var(--mute)}
.legend .dot{margin-inline-end:6px}
.cmp{display:grid;grid-template-columns:1fr 1fr;gap:14px}
.cmp>div{background:var(--panel-2);border-radius:10px;padding:12px;display:grid;gap:6px;align-content:start}
.cmp h3{font-size:13px;font-weight:500;color:var(--mute)}
@media(max-width:600px){.big{font-size:30px}.bar{grid-template-columns:96px 1fr 40px}.cmp{grid-template-columns:1fr}}
```

## Components

**Needs-you panel.** The first panel of any page that asks something of the user, holding only asks you have verified. Each row states what and by when, and links what they need to act (the video, the brief, the draft). Add a `.big` line only when one figure sets the priority. The row's right side is the deadline or waiting time, with `.st` and a colour only when it differs from the rest.

```html
<section class="mod"><div class="mod-h"><h2>Needs you</h2><span class="meta">oldest first</span></div>
  <p class="big">3 decisions<small>before 2 pm</small></p>
  <div class="rows">
    <div class="row"><div><p class="title">Approve the lease</p><p class="by">Real estate · recommend yes</p></div><span class="st watch"><i class="dot"></i>9 days</span></div>
  </div></section>
```

**Status rows.** Same `.row`, with the state first in the right column or as the left word. Use `.bars` when rows compare one number, and put the worst row first.

**Bars.** `<div class="bar"><span>Industrial</span><div class="t"><div class="f" style="--w:89%;--c:var(--bad)"></div></div><span class="v">89% of plan</span></div>`. Bars start at zero, one question per chart, label directly instead of a legend.

**Timeline.** Position items with `left:%` on `.pdot`; draw `.today` with `left:%`; label the ends on `.axis` (each `span` gets `left:%`). One `.lane` per owner or direction. Put the late items first in a text list below, each led by how late.

**Flow.** `.step` boxes in order with `<i class="arr">→</i>` between them. Name the actor in `b`, the action in `span`. Use it for a system, a pipeline or a handoff, at most seven steps.

**Before and after.** `.cmp` with two `div`s headed `Before` and `After`. Show the same thing in both, so the eye compares like with like.

**Table.** Use `.tbl` inside `.tbl-wrap` when rows share three or more fields. Numbers get `.num`.

**Short video.** Use it only when the user asks for a video or a sequence explains something a still page can't. Build a small scene player: three to five scenes of one `.big` figure or one chart each, a caption, chapter buttons and pause, and every scene shown at once under `prefers-reduced-motion`. Under T3, record it with `preview_recording_start` and `preview_recording_stop` when the user wants a file.

## Sharing

A page opened from a link needs `<title>`, `<meta name="description">`, `og:title`, `og:description`, `og:url` and a 1200×630 `og:image` that is a screenshot of the page itself, plus `<meta name="robots" content="noindex">` while it is private. Check that the live image loads after deploying.
