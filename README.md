# Incident reel creator

Turns radio traffic about one incident into a captioned vertical video (1080×1920). Police, fire, EMS, or any mix. **No database. No posting. No Niles Watch code.**

## What it does

1. Reads an incident JSON file: title, place, transcripts, and audio file paths.
2. Asks an OpenAI model which clips tell the story and writes the captions.
3. Cleans the audio with **ffmpeg**, times the words with **Whisper**, and mutes private names.
4. Optionally geocodes the place and builds a USGS aerial map.
5. Renders the MP4 with **Remotion** (React + headless Chrome).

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
go run ./cmd/reel render -job work/job -out out/reel.mp4
```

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

## Optional geocoder

By default the map search uses OpenStreetMap Nominatim. Point it at your own Nominatim-compatible `/search`:

```bash
export GEOCODE_URL=http://127.0.0.1:8080/search
export GEOCODE_API_KEY=...
```

## Tests

```bash
go test ./internal/reel/
```
