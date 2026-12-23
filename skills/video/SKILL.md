---
name: video
description: "Use only when the user asks for video, or to make, edit or review one."
---

First write the script and make a high fidelity storyboard and get it approved before making the actual video. Clarify which platform(s) the video will be ran and suggest which kind of video the user wants. Before the user sees the storyboard, ask a second strong model to improve the script and the scenes, and fold in its advice.

If super urgent, make a silent animated walkthrough of the prospect's journey: an HTML animation captured frame by frame with headless Chromium, then encoded with ffmpeg.

Write the project's names, brands and acronyms as they should sound.

## Storyboard panels

Whoever makes the panels opens each one at full size before reporting, one image at a time. Look for hands that don't join a body, wrong finger counts, props facing the wrong way and garbled text, and redraw any panel that has one. Put at most six panels on a contact sheet, so each panel stays big enough to judge.

## Rendering with Seedance

Render every Seedance take with the Go tool in this skill's `seedance/` folder, never with a script of your own. Build it once with `go build -o seedance .` in that folder and set `OPENROUTER_API_KEY`. It spends real money on OpenRouter, and it uploads local audio references to tmpfiles.org, a public file host, unless you set `SEEDANCE_UPLOAD_URL`. Put all the shots in one `shots.json` in the production folder, set `budget_usd` to the approved cap, and run `seedance plan shots.json` before `seedance run shots.json`. A rerun never pays twice: it skips finished takes, resumes jobs that are still rendering, and refuses to start a run that could pass the budget. Ask for another take by raising the shot's `takes`, and make test takes at 480p. Run it in the background and wait for its `FINISHED` line. `seedance --help` lists the rest.

Video models garble text, so draw captions, maths, screens and logos in code and composite them over the take. When the voices come from TTS, render the takes with `"audio": false` and cut each shot to the measured length of its voice clip.

## Before you show it

Make a contact sheet for each aspect ratio and make sure no logo, face or line of text is covered or cut off, and captions sit clear of the platform's own buttons and captions.

Transcribe each cut's final audio with a speech-to-text tool and compare it with the script. Bring every cut to about -14 LUFS with true peaks under -1 dBTP, because feeds play ads near that level and a quieter cut sounds weak next to them.
