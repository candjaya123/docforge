# Hermes Content Factory — Phase 1 Content Research

Local-first, headless YouTube research system operated by the Hermes profile `content-factory`. Workspace: `E:/KONTEN/hermes-content-factory`; profile working directory: `E:/KONTEN`.

## Foundation
- Upstream: [AgriciDaniel/youtube-scout](https://github.com/AgriciDaniel/youtube-scout)
- Pinned: `v0.2.0`, commit `8edb2b66cb2da969d54ece257d0a81047f5f8c8e`
- License: MIT
- Integration: unmodified checkout through `content_research.adapter.ScoutAdapter`

## Research modes
`niche`, `trending`, `competitor`, `outlier`, `deep_dive`, and `monitoring`.

## Offline quick start
```bash
cd E:/KONTEN/hermes-content-factory
bash scripts/setup.sh
.venv/Scripts/python.exe -m content_research.cli doctor --offline
.venv/Scripts/python.exe -m pytest -q
.venv/Scripts/python.exe -m content_research.cli run --config tests/fixtures/offline-run.yaml --offline --run-id demo
```

## Live research
```bash
.venv/Scripts/python.exe -m content_research.cli run \
  --mode niche --niche "Robotika dan teknologi" \
  --keyword "robotika" --keyword "robotika indonesia" \
  --max 20 --since month --storage intelligence/research
```
Add `--comments 20` and `--hooks 15` for public comments, caption hooks, and replay hotspots. `--hooks` needs `yt-dlp`; media downloads need FFmpeg.

## Deep dive and monitoring
```bash
.venv/Scripts/python.exe -m content_research.cli run --mode deep_dive \
  --video "https://www.youtube.com/watch?v=VIDEO_ID" --comments 20 --hooks 15
.venv/Scripts/python.exe -m content_research.cli run --mode monitoring --niche "Robotika dan teknologi"
```

## Output
Each session writes `intelligence/research/<niche>/<YYYYMMDD-HHMM>-<RUNID>/` with `research.xlsx`, `research-config.yaml`, `research-summary.md`, `research-status.json`, `qc-report.md`, plus `raw-data/`, `analysis/`, `transcripts/`, `thumbnails/`, `sources/`, and `logs/`.

Excel exports contain exactly: `00_Ringkasan`, `01_Konten`, `02_Analisis`, `03_Tren_Pola`, `04_Peluang`, `05_Panduan`, and `06_Snapshot`.

## Credentials
Create a YouTube Data API v3 key in Google Cloud, restrict it to that API, then place it locally in the profile `.env` or in a private file named by `SCOUT_ENV_FILE`. The CLI auto-loads the profile `.env`, `~/.config/scout/.env`, and the project `.env` (never printing values). Never commit or paste the key into chat.

## Interfaces
- Natural language or `/content-research <request>` through Hermes.
- CLI: `python -m content_research.cli doctor|run|status|resume|export`.
- Requested `/research-*` operations map to `--mode` flags; separate duplicate skills are unnecessary.

See `docs/INSTALLATION.md`, `docs/RESEARCH_WORKFLOW.md`, and `docs/TEST_REPORT.md`.

## Phase 02 — Content Proposal

Convert existing research into ranked, evidence-based proposals:

```bash
# 1. create a session from the newest research for the niche
.venv/Scripts/python.exe -m content_proposal.cli init \
  --niche "Robotika dan teknologi" --audience "<audience>" --format both --goal reach

# 2. Hermes authors proposals, then validates/scores/exports them
.venv/Scripts/python.exe -m content_proposal.cli submit \
  --session <SESSION-ID> --file proposals/<SESSION-ID>/proposals-input.json

# 3. review and decide
.venv/Scripts/python.exe -m content_proposal.cli compare --session <SESSION-ID>
.venv/Scripts/python.exe -m content_proposal.cli approve --session <SESSION-ID> --ids <PID>
.venv/Scripts/python.exe -m content_proposal.cli handoff --session <SESSION-ID>
```

Sessions live in `proposals/<SESSION-ID>/` with `brief.yaml`, `research-reference.json`, `proposal.md`, `proposals.json`, `proposal-ranking.xlsx`, `decision-log.json`, `revisions/`, and `approved-proposal.json` after approval. See `docs/PROPOSAL_ARCHITECTURE.md` and `docs/PROPOSAL_WORKFLOW.md`.

## Phase 03 — Content Planning

Turn an approved proposal, a direct brief, or a reference video into a production-ready plan:

```bash
# direct brief
.venv/Scripts/python.exe -m content_planning.cli init --mode direct-brief \
  --topic "Cara kerja robot" --format short --duration-seconds 30

# proposal-based (requires an APPROVED proposal)
.venv/Scripts/python.exe -m content_planning.cli init --mode proposal-based \
  --proposal-id 20261208-1130-robotika-P05

# reference video (optional; URL is metadata-only unless --download is passed)
.venv/Scripts/python.exe -m content_planning.cli init --mode reference-based \
  --reference ./references/video.mp4 --topic "Topik baru"
.venv/Scripts/python.exe -m content_planning.cli analyze-references --project <ID>

# author the plan, then validate + QC + export
.venv/Scripts/python.exe -m content_planning.cli submit --project <ID> --file plan.json
```

Outputs per project: `projects/<ID>/03-planning/` with `production-plan.json`, `planning.xlsx` (9 sheets), `script.md`, `style-guide.md`, `qc-report.md`, `reference-analysis.md` (when references exist), `revisions/`, and `production-handoff.json` after handoff. See `docs/PLANNING_ARCHITECTURE.md` and `docs/PLANNING_WORKFLOW.md`.

## Phase 04 — Stickman Production

Turn a completed `production-plan.json` into a vertical MP4 (9:16, H.264, AAC) with no
manual editing. Local only: Remotion + React Three Fiber render the 3D stickman scenes,
Supertonic 3 synthesises Indonesian voice on CPU, Faster Whisper measures word-level
timing, FFmpeg encodes and validates.

### Setup

```bash
# check every dependency at once
.venv/Scripts/python.exe -m stickman_production.cli doctor

# install/verify Node deps and the Python voice stack
.venv/Scripts/python.exe -m stickman_production.cli setup
```

`doctor` must report `status: READY`. Model weights live once in `models/supertonic-3`
and `models/whisper`, shared by all projects.

### Produce a video

```bash
# one command, whole pipeline
.venv/Scripts/python.exe -m stickman_production.cli produce \
  projects/BRIEF-ROBOT-30S/03-planning/production-plan.json --voice M1

# or stage by stage
.venv/Scripts/python.exe -m stickman_production.cli build-scenes <plan.json>
.venv/Scripts/python.exe -m stickman_production.cli prepare-assets <plan.json>
.venv/Scripts/python.exe -m stickman_production.cli generate-voice <plan.json> --voice M1
.venv/Scripts/python.exe -m stickman_production.cli generate-timeline BRIEF-ROBOT-30S
.venv/Scripts/python.exe -m stickman_production.cli render-preview BRIEF-ROBOT-30S
.venv/Scripts/python.exe -m stickman_production.cli render-final BRIEF-ROBOT-30S
```

Project commands accept either `projects/<ID>` or the bare `<ID>`.

### Use Content Planner output

`build-scenes` validates the plan with the existing
`content_planning.schema.validate_plan`, deep-copies it, and never rewrites
`03-planning/`. Adaptation details land in
`04-production/production-assessment.json` and `render-plan.json`. Contract:
`docs/production-plan-contract.md`.

### Preview a single scene

```bash
.venv/Scripts/python.exe -m stickman_production.cli render-scene BRIEF-ROBOT-30S SC003
```

Renders only that scene's frame range from `timeline.json` — never re-render the whole
video to check one pose.

### Replace the voice-over

```bash
.venv/Scripts/python.exe -m stickman_production.cli replace-voice \
  BRIEF-ROBOT-30S my-recording.wav
```

Imports WAV/MP3/M4A, re-transcribes, rebuilds the timeline and captions, rescales
animation cues per scene, and leaves the asset library untouched
(`assets_regenerated: false`). Then `render-preview` → `render-final`.

### Revise a scene

1. Edit the affected fields in `04-production/scene-plan.json` (or the source plan and
   re-run `build-scenes`).
2. `generate-timeline <ID>` if narration or audio changed.
3. `render-scene <ID> <SCENE-ID>` → inspect → `render-final <ID>`.

### Add a character or an action

- Character: append a profile to `library/stickman/characters/default-characters.json`
  and mirror it in `src/characters/profiles.ts`; render `CharacterSheet` to check.
- Action: test first in `tests/actions.test.ts`, implement a pure frame-based evaluator
  in `src/actions/actionLibrary.ts`, then register the name in both `ACTION_NAMES` and
  `stickman_production/sceneplan.ACTION_NAMES`.

See `docs/character-system.md` and `docs/action-system.md`.

### Manage the asset library

```bash
.venv/Scripts/python.exe -m stickman_production.cli list-assets
```

Procedural assets are referenced by id + sha256, never copied per project. Details in
`docs/asset-library.md`.

### Resume after a failure

```bash
.venv/Scripts/python.exe -m stickman_production.cli resume BRIEF-ROBOT-30S
```

Reads `04-production/status.json`, lists completed stages, and reports the next one.

### Clean a project's cache safely

```bash
rm -rf projects/<ID>/04-production/previews projects/<ID>/06-review
```

Never delete `03-planning/`, `scene-plan.json`, `audio/segments/`, or `timeline.json` —
those are what make a deterministic re-render possible.

### Quality control

```bash
.venv/Scripts/python.exe -m stickman_production.cli qc projects/<ID>/06-review/final.mp4 \
  --report projects/<ID>/06-review/qc-report.md \
  --contact-sheet projects/<ID>/06-review/contact-sheet.png
```

Checks codec, exact `yuv420p`, vertical aspect, 30 fps, audio stream, AAC, and
black-frame events via FFprobe/FFmpeg. Subjective audio quality and motion smoothness
are reported as `NOT_TESTED` unless a human inspects them.

### Common errors

See `docs/troubleshooting.md` for `yuvj420p` output, missing audio stream, ignored
`--props`, cut-off framing, TTS slowness, and out-of-memory during render.

Full documentation: `docs/architecture.md`, `docs/production-workflow.md`,
`docs/voice-engine.md`, `docs/dependency-manifest.md`, `docs/benchmark-report.md`,
`docs/acceptance-report.md`. Operating skill: `skills/stickman-production/SKILL.md`.
#   d o c f o r g e  
 