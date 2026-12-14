# Incident reel creator

Turns radio traffic about one incident into a captioned vertical video (1080×1920). Police, fire, EMS, or any mix. **No database. No product branding required.**

## Sample reel

This is a finished render of the example job: a shots-reported call, the map, word-timed captions, time jumps, and the outcome. Click **reel.mp4** to open the player, then press play for the radio audio.

https://github.com/user-attachments/assets/4baeb3c5-f8ba-47b8-af14-8f798ea1f6e6

The same MP4 is in [`examples/reel.mp4`](examples/reel.mp4).

## What it does

1. Reads an incident JSON file: title, place, transcripts, and audio file paths.
2. Asks an OpenAI model which clips tell the story and writes the captions.
3. Cleans the audio with **ffmpeg**, times the words with **Whisper**, and mutes private names.
4. Optionally geocodes the place and builds a USGS aerial map.
5. Renders the MP4 with **Remotion** (React + headless Chrome).
6. Optionally posts that MP4, a photo, or a text update to a Facebook Page.

## Requirements

- Go 1.22+
- Node 22+
- `ffmpeg` and `ffprobe` on PATH
- `OPENAI_API_KEY` (chat + Whisper)

## Setup

```bash
cd "/path/to/incident reel creator/renderer"
npm install
cd ..
```

## Make a reel

```bash
export OPENAI_API_KEY=...
go run ./cmd/reel make -in examples/incident.example.json -out out/reel.mp4
```

Useful flags:

- `-min-lines 2` — skip if fewer transcribed lines
- `-min-worth 0` — skip if the model rates the video below this (0 = never skip on rating)
- `-require-arrest` — skip unless the radio says someone was in custody
- `-work work` — folder for the job
- `-renderer renderer` — Remotion project
- `-post` — after the MP4 is written, publish it as a Facebook Reel

## Incident JSON

See `examples/incident.example.json`.

| Field | Meaning |
|---|---|
| `title`, `nature`, `category`, `location`, `city` | Shown to the caption model and on screen |
| `timezone` | IANA zone for on-screen clock (default `America/New_York`) |
| `startedAt` | RFC3339 |
| `transmissions[].startedAt` | When that clip started |
| `transmissions[].transcript` | Speech-to-text |
| `transmissions[].audio` | Path relative to the JSON file |
| `brand` | Optional: `name`, `tagline`, `logo` (file in `renderer/public/`), `cta`, `footer` |
| `viewbox` | Optional map search box: `west,north,east,south` |

Replace `renderer/public/logo.png` with your own mark, or omit `brand.logo`.

## Render only

If you already have a job folder with `reel.json` and WAV files:

```bash
go run ./cmd/reel render -job examples/spec -out out/reel.mp4
```

The sample above was rendered from `examples/spec`.

To preview the Remotion layout:

```bash
cd renderer
npx remotion studio src/index.ts
```

The studio loads `public/incidents/example/reel.json`.

## Layout of a job folder

```
work/job/
  reel.json
  000.wav
  001.wav
  map.png          # optional
  out/reel.mp4
```

`reel.json` is the contract with the renderer. You can write it yourself and skip the Go creator.

## Facebook posting

Posting is generic Graph API. This repo does not include a Page ID, token, or app secret. Set your own Page credentials in the environment:

```bash
export FB_PAGE_ID=...
export FB_PAGE_TOKEN=...
```

`FACEBOOK_PAGE_ID` and `FACEBOOK_PAGE_TOKEN` work the same way. The token needs `pages_manage_posts` and `pages_read_engagement` (plus `pages_show_list` if you are exchanging a user token). Do not put the token in a flag or in this repo.

Publish a finished Reel. If `-desc` is omitted, the caption is built from `reel.json` (title, place, summary or outcome, and optional brand footer):

```bash
go run ./cmd/reel post -video out/reel.mp4 -job work/job
```

Or make and post in one step:

```bash
go run ./cmd/reel make -in examples/incident.example.json -out out/reel.mp4 -post
```

Other Page posts:

```bash
go run ./cmd/reel post -message "Units are on scene."
go run ./cmd/reel post -photo scene.jpg -desc "On scene."
go run ./cmd/reel post -video out/reel.mp4 -as-video -title "Shots reported" -desc "..." -at 2026-11-30T19:42:00-05:00
```

Reels publish immediately. `-as-video` posts a Page video, which Facebook can backdate with `-at`. Text and photo posts can be backdated the same way.

## Optional geocoder

By default the map search uses OpenStreetMap Nominatim. Point it at your own Nominatim-compatible `/search`:

```bash
export GEOCODE_URL=http://127.0.0.1:8080/search
export GEOCODE_API_KEY=...
```

## Tests

```bash
go test ./internal/reel/ ./internal/facebook/
```
