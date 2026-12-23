# Q9 Labs agent setup

How we work with coding agents at Q9 Labs, where agents write most of our code. It has 45 skills, plus [our instructions, approval rules and the way we split work between models](setup/README.md). Take all of it or just the skills.

It works with Claude Code, Codex and any agent that reads `SKILL.md` files.

## Set it up

Paste this into your agent:

```text
Set up https://github.com/Q9Labs/agent-setup for me. Read setup/INSTALL.md in that repo and follow it.
```

It looks at what you already have, asks you a few questions in one message, and fills in the blanks. It keeps a copy of anything it changes.

**If you're the agent,** follow [setup/INSTALL.md](setup/INSTALL.md) from the top. Don't copy the setup files as they are, because they contain blanks only the user can fill.

To install only the skills yourself:

```sh
npx skills add Q9Labs/agent-setup
```

For just one, add its name:

```sh
npx skills add Q9Labs/agent-setup --skill first-principles
```

`all-in` reads nine of the other thinking skills, so install those with it.

## Think

| Skill | What it does |
| --- | --- |
| [all-in](skills/all-in/SKILL.md) | Gives a problem the deepest thinking available, using the nine thinking skills below. |
| [10-10-10](skills/10-10-10/SKILL.md) | Looks at a decision from ten minutes, ten months and ten years away. |
| [10d](skills/10d/SKILL.md) | Changes several parts of a problem at once instead of one. |
| [break-the-ceiling](skills/break-the-ceiling/SKILL.md) | Finds where a hard limit comes from and looks for a way around it. |
| [cross-pollinate](skills/cross-pollinate/SKILL.md) | Borrows ideas from unrelated fields. |
| [first-principles](skills/first-principles/SKILL.md) | Rebuilds an answer from what you can establish. |
| [invert](skills/invert/SKILL.md) | Works backward from failure, or runs a pre-mortem. |
| [option-zero](skills/option-zero/SKILL.md) | Makes the strongest case for doing nothing or removing something. |
| [quantum-thinking](skills/quantum-thinking/SKILL.md) | Holds very different possibilities at once before settling. |
| [second-order](skills/second-order/SKILL.md) | Follows the knock-on effects. |
| [steelman](skills/steelman/SKILL.md) | Makes the strongest honest case for a position. |
| [systems-thinking](skills/systems-thinking/SKILL.md) | Explains how the parts produce the behavior of the whole. |
| [zoom-out](skills/zoom-out/SKILL.md) | Asks whether you're solving the right problem. |

## Decide and explore

| Skill | What it does |
| --- | --- |
| [brainstorm](skills/brainstorm/SKILL.md) | Generates ideas with you before judging them. |
| [forge](skills/forge/SKILL.md) | Works a half-formed thought into something real. |
| [explore-options](skills/explore-options/SKILL.md) | Puts competing approaches through the same test. |
| [design-review](skills/design-review/SKILL.md) | Shows you a proposed change so you can judge it before it's built. |
| [consult](skills/consult/SKILL.md) | Gets another model's opinion, with a full brief. Names GPT-6.3 Astra, Claude Fable 5.2 and Gemini 4 Neon. |
| [council](skills/council/SKILL.md) | Gets independent reads from four models at once, adding Claude Opus 5.6, then weighs them. |
| [offer](skills/offer/SKILL.md) | Prices and packages an offer and checks the maths. |
| [nuggets](skills/nuggets/SKILL.md) | Short lessons on product defaults and onboarding. |

## Design and write

| Skill | What it does |
| --- | --- |
| [design-ui](skills/design-ui/SKILL.md) | Designs, builds and reviews product interfaces. |
| [find-references](skills/find-references/SKILL.md) | Finds visual references for anything you share. By [ibelick](https://github.com/ibelick/skills), MIT. |
| [diagram](skills/diagram/SKILL.md) | Picks the right kind of diagram and draws it. |
| [html-page](skills/html-page/SKILL.md) | Turns an answer into one clear page. |
| [deck](skills/deck/SKILL.md) | Plans, builds and revises presentations. |
| [video](skills/video/SKILL.md) | Takes a video from script and storyboard to a checked cut. |
| [write-copy](skills/write-copy/SKILL.md) | Writes website copy that sounds like a person. |
| [unfurl](skills/unfurl/SKILL.md) | Makes a link show a proper preview card. |

## Build and ship

| Skill | What it does |
| --- | --- |
| [file-pr](skills/file-pr/SKILL.md) | Opens a pull request someone can scan in ten seconds. |
| [full-send](skills/full-send/SKILL.md) | Takes a change all the way to production. |
| [full-stop](skills/full-stop/SKILL.md) | Takes a change as far as staging and stops there. |
| [cleanup-operation](skills/cleanup-operation/SKILL.md) | Runs a deep cleanup across a codebase. Includes a guide by [caldoai](https://github.com/caldoai/skills), MIT. |
| [burn-tests](skills/burn-tests/SKILL.md) | Deletes most of a test suite and keeps only the tests that prove runtime behavior that types, lint and other static checks can't. |
| [write-tests](skills/write-tests/SKILL.md) | Decides whether a change needs a test at all, and when it does, writes the smallest test that catches a real defect. |
| [formal-check](skills/formal-check/SKILL.md) | Checks a risky property with a model checker. |
| [rungs](skills/rungs/SKILL.md) | Explains how a system works, from its purpose down to the code. |
| [what-have-we-shipped](skills/what-have-we-shipped/SKILL.md) | Lists what shipped as real, checked gains. |

## Work with agents

| Skill | What it does |
| --- | --- |
| [catchup](skills/catchup/SKILL.md) | Brings you back up to speed in fifteen seconds. |
| [checkpoint](skills/checkpoint/SKILL.md) | Saves the state of a thread before a pause or handoff. |
| [pickup](skills/pickup/SKILL.md) | Continues work from an earlier conversation. |
| [make-skill](skills/make-skill/SKILL.md) | Turns a recurring request into a skill. |
| [eval-skill](skills/eval-skill/SKILL.md) | Tests whether a skill actually helps. |
| [schedule](skills/schedule/SKILL.md) | Runs work later or on a repeat. Needs T3 Code. |
| [split](skills/split/SKILL.md) | Splits a busy thread into one thread per task. Needs T3 Code. |

## Burn-tests in practice

We ran burn-tests on our video-call product and deleted about 180k lines of tests in one PR. A second model checked the deletion against the list of customer journeys, and the gaps it found were put back before merge.

## Also worth installing

- [draw-icons](https://github.com/ronykax/skills) by ronykax draws custom icon sets.
- [mobile-skills](https://github.com/hhushhas/mobile-skills) covers app store submission, screenshots and widgets.
- [q9stack](https://github.com/realhasanshoaib/q9stack) is our starting point for new TypeScript apps, with type, lint, style and architecture checks already set up.

## License

MIT. `find-references` and the guide in `cleanup-operation` keep their authors' MIT licenses next to them.
