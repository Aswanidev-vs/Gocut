

<div align="center">

<img src="frontend/src/assets/images/logo-universal.png" alt="Gocut logo" width="180" />

**Open-source, offline desktop video editor — a privacy-respecting CapCut alternative.**

A native cross-platform app built with Go + Wails v3 and a Vue 3 frontend.
Powered by FFmpeg, with zero cloud, zero telemetry, and zero account required.

[![Status](https://img.shields.io/badge/status-v0.8.0-00D4FF?style=flat-square)](#-roadmap)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v3.2-FF7043?style=flat-square)](https://wails.io)
[![Vue](https://img.shields.io/badge/Vue-3.5-42B883?style=flat-square&logo=vuedotjs)](https://vuejs.org)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue?style=flat-square)](./LICENSE)
[![Platforms](https://img.shields.io/badge/platforms-Win%20%7C%20macOS%20%7C%20Linux-lightgrey?style=flat-square)](#-platforms)

</div>

<div align="center">

<video src="./assets/gocut-promo.mp4" controls width="860" poster="./assets/gocut-promo-poster.png"></video>

**[▶ Watch the Gocut promo](./assets/gocut-promo.mp4)** — 36 seconds, 1080p, music by Kevin MacLeod (CC BY 4.0). No account required to watch either.

</div>

---

## ✨ What is Gocut?

**Gocut** is a fast, lightweight, **fully offline** video editor for the desktop.
It targets short-form creators, indie YouTubers, educators, Linux users, and
anyone who wants a capable editor without uploading their footage to someone
else's server.

-  **Multi-track timeline** — video, audio, text, and stickers on dedicated tracks
-  **Live preview** — frame-accurate scrubbing via FFmpeg with a low-latency mode during playback
-  **Four workspaces** — Edit, Design, Color, and Audio, switchable from the bottom bar without losing your place
-  **DaVinci Resolve Fusion-style Node Compositor (Design)** — build graphics and animations in a full node graph with a live viewer and spline editor:
   - Drag wires or click-to-connect nodes with color-coded sockets and port tooltips
   - Auto-connect nodes inline upon creation when a parent node is selected
   - Insert nodes in-between connections by hovering and dropping onto the line
   - Detach nodes and heal/reconnect the remaining path automatically by holding **Left Shift** + dragging
   - Animate nodes (Text, Rectangles, Ellipses, Stars, Polygons, Gradients) with custom easing curves and keyframes
-  **Dedicated Color page** — per-clip grading with color wheels (lift/gamma/gain), primaries, curves, looks, LUTs, chroma key, and live waveform / vectorscope / histogram scopes
-  **Text overlays** — full styling (font, size, weight, color, stroke, shadow, background)
-  **Stickers & overlays** — image-based overlays with transform, rotation, and opacity
-  **Transitions** — 11 built-in `xfade` transitions (fade, dissolve, wipe, slide, zoom, …) with **live CSS preview** during playback
-  **Visual clip indicators** — timeline clips show icons when transitions (↔) or color effects (🎨) are applied
-  **Audio engine** — per-clip volume, muting, loudness normalization, noise reduction, ducking, and waveform visualization
-  **Background export** — render MP4 (H.264 + AAC) or audio-only MP3 in a Go goroutine, with progress and cancel
-  **Portable `.Gocut` projects** — save, load, and share your project as a single JSON file directly from the editor
-  **Auto-assign FilePath** — auto-configures project file location to the first imported media asset's directory for seamless background autosaves
-  **Auto-save** — transparently saves draft history to SQLite every 60 s, writing directly to the `.gocut` file once it is defined on disk
-  **Manage Recents** — clean recent projects list on the Home screen showing readable file paths, with options to remove individual items or clear all projects from history
-  **Native desktop shell (Wails v3)** — system tray, native menus (macOS/Linux), OS file drag-and-drop import, native notifications, `.gocut` file associations, single-instance handling, global show/hide shortcut, and an in-app updater backed by GitHub Releases
-  **2D color wheels** — lift/gamma/gain wheels with pointer + keyboard control; keyboard-accessible timeline clips (nudge, delete, seek)

> Gocut is currently at **v0.8.0**, built on Wails v3. See the [Roadmap](#-roadmap) below.

---

## 📑 Table of Contents

- [Why Gocut?](#-why-gocut)
- [Screenshots](#-screenshots)
- [Platforms](#-platforms)
- [Quick Start](#-quick-start)
- [Live Development](#-live-development)
- [Building](#-building)
- [Project Structure](#-project-structure)
- [Architecture](#-architecture)
- [Tech Stack](#-tech-stack)
- [Supported Formats](#-supported-formats)
- [Keyboard Shortcuts](#-keyboard-shortcuts)
- [Data & Storage](#-data--storage)
- [Roadmap](#-roadmap)
- [Contributing](#-contributing)
- [License](#-license)
- [Acknowledgements](#-acknowledgements)

---

## 🤔 Why Gocut?

CapCut is the dominant tool for short-form video editing, but it is:

-  Cloud-dependent and privacy-invasive (uploads footage to servers)
- Not open source
- 🐧 Not a first-class desktop experience on Linux
-  Monetized through AI upsells behind paywalls

Gocut exists to be a **credible, local, open-source alternative** that respects
your data, runs anywhere.

---

## 📸 Screenshots

<p align="center">
  <img src="./assets/screenshot-home.png" alt="Gocut home screen" width="860" />
</p>

The home screen — create or open a project, everything else happens locally.

The editor follows a familiar layout: a top bar, a left panel for assets &
effects, a centered preview canvas with transport controls, a resizable
timeline at the bottom, and a right-side inspector. Design and Color each
open their own full-page workspace (node graph / scopes + grade controls).

**Design tokens** (see `frontend/tailwind.config.js`):

| Token        | Value                                    |
| ------------ | ---------------------------------------- |
| `surface-app` | `#161617` — main background             |
| `surface-panel` | `#1D1D1F` — panels, cards             |
| `surface-well` | `#0C0C0D` — wells, scopes             |
| `accent`     | `#00D4FF` — primary cyan                 |
| `signal`     | `#F0B429` — amber timecode / playhead    |
| `text`       | `#E6E6E3` / `#B0B0AB` / `#8A8A86`        |
| `font-ui`    | `IBM Plex Sans` (bundled, offline)       |
| `font-mono`  | `IBM Plex Mono` (timecode, figures)       |

---

## 🖥️ Platforms

| OS            | Status                            |
| ------------- | --------------------------------- |
| Windows 10+   | ✅ Primary dev target              |
| macOS 12+     | ✅ Wails-supported                 |
| Linux (Ubuntu 20.04+) | ✅ GTK4 / WebKitGTK 6.0 via Wails v3 |

> **FFmpeg is required at runtime** for all media processing. Gocut auto-detects
> `ffmpeg` and `ffprobe` on `PATH`. See [FFmpeg installation](#-ffmpeg-installation).

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.26+**
- **Bun 1.1+** (https://bun.sh) — replaces Node.js/npm for the frontend
- **Wails v3 CLI** — `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`
- **Task** (https://taskfile.dev) — used by the Wails v3 Taskfile build
- **FFmpeg** and **ffprobe** on your `PATH` (see below)

### FFmpeg installation

```bash
# macOS
brew install ffmpeg

# Ubuntu / Debian
sudo apt update && sudo apt install -y ffmpeg

# Windows (winget)
winget install Gyan.FFmpeg

# Or download a static build from https://ffmpeg.org/download.html
```

Verify it's discoverable:

```bash
ffmpeg -version
ffprobe -version
```

### Clone & run

```bash
git clone https://github.com/Aswanidev-vs/Gocut.git
cd Gocut
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
cd frontend && bun install && cd ..
wails3 dev
```

That's it — `wails3 dev` builds the frontend + Go bindings and launches the
desktop app with hot-reload for the Vue frontend (via `Taskfile.yml` and
`build/config.yml`).

---

## 🛠️ Live Development

To run in **live development mode**, run `wails3 dev` in the `Gocut/` directory
(this is the directory containing `Taskfile.yml` and `build/config.yml`).

This runs a Vite development server on `127.0.0.1:9245` that Wails proxies to
the app for fast hot-reload. For browser-based testing, the server build
(`wails3 task run:server`) exposes the full app on **http://127.0.0.1:8080**.

### Frontend-only dev

```bash
cd Gocut/frontend
bun install
bun run dev      # Vite on http://127.0.0.1:9245 (proxied by wails3 dev)
```

> ⚠️ Frontend-only mode works for UI tweaks, but Wails bindings
> (`frontend/bindings/...`, regenerated by `wails3 generate bindings`) return
> errors until you run the app through `wails3 dev` or `wails3 build`.

---

## 📦 Building

To build a redistributable, production-mode package, use `wails3 build`:

```bash
cd Gocut
wails3 build
```

To publish a tagged release automatically, push a version tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

The GitHub Actions workflow in `.github/workflows/release.yml` will build the latest Windows binary and attach it to the release.

The compiled binary is written to `build/bin/`:

| Platform | Output                  |
| -------- | ----------------------- |
| Windows  | `build/bin/Gocut.exe`   |
| macOS    | `build/bin/Gocut.app`   |
| Linux    | `build/bin/Gocut`       |

### Cross-platform builds

`wails3 build` targets the host OS by default. Cross-platform builds use the
Taskfile (`wails3 task build GOOS=...`); see the Wails v3 build docs.

### Linux note

Wails v3 on Linux uses GTK4 and WebKitGTK 6.0 by default. Make sure the
required packages are installed on Ubuntu / Debian (see the Wails v3 Linux
prerequisites); the legacy GTK3 stack remains available with `-tags gtk3`.

## 🏗️ Architecture

```
┌───────────────────────────────────────────────────────────────┐
│                   Wails Desktop Shell                         │
│                                                               │
│   ┌──────────────────┐     ┌──────────────────────────────┐   │
│   │   Vue Frontend   │ ◄─► │      Go Backend (RPC)        │   │
│   │                  │     │                              │   │
│   │  Timeline UI     │     │  - App (Wails bindings)      │   │
│   │  Preview Canvas  │     │  - FFmpeg executor           │   │
│   │  Asset Pool      │     │  - Project manager + SQLite  │   │
│   │  Properties      │     │  - Render queue (goroutines) │   │
│   │  Export Dialog   │     │  - Thumbnail / Frame caches  │   │
│   │                  │     │  - Waveform analyzer         │   │
│   │                  │     │  - Auto-saver (60s ticker)   │   │
│   │                  │     │  - In-app media HTTP server  │   │
│   └──────────────────┘     └──────────────┬───────────────┘   │
│                                           │                   │
│                            ┌──────────────▼──────────────┐    │
│                            │  SQLite (project DB)        │    │
│                            │  Disk cache (thumb/audio)   │    │
│                            │  FFmpeg child processes     │    │
│                            └─────────────────────────────┘    │
└───────────────────────────────────────────────────────────────┘
```

### Communication patterns

- **Frontend → Backend:** Wails v3 bindings (generated under `frontend/bindings/`).
  The full surface lives on `app.App` — see [`frontend/src/lib/wails.js`](frontend/src/lib/wails.js).
- **Backend → Frontend:** `app.Event.Emit` pushes async events (wrapped by
  `frontend/src/lib/wailsEvents.js`):
  - `render:progress` — percent, current/total time, FPS, status
  - `project:autosaved` — timestamp of the last auto-save tick
  - `asset:thumbnailReady` / `asset:waveformReady` — async asset enrichment
  - `ffmpeg:notFound` — emitted when FFmpeg is not on `PATH`

### Why Wails?

Wails lets us ship a **single binary** desktop app with a real web UI, while
keeping the heavy lifting (FFmpeg, SQLite, file system) in Go where it
belongs. No Electron, no Chromium-on-CI, ~10× smaller binaries.

---

## 🧰 Tech Stack

### Backend (Go)

| Concern                | Library / Approach                            |
| ---------------------- | --------------------------------------------- |
| Desktop shell          | [`wailsapp/wails/v3`](https://wails.io) v3.2.0 |
| Media processing       | FFmpeg via `os/exec`, with a typed arg builder |
| Project storage        | [`ncruces/go-sqlite3`](https://github.com/ncruces/go-sqlite3) (WASM-backed, no CGo required) |
| Thumbnail cache        | Custom disk-based LRU (~500 MB cap)            |
| Frame cache            | In-memory ring buffer (120 entries, 30 s TTL) |
| Background jobs        | Goroutines + buffered channels + `context`     |
| Audio extraction       | `ffmpeg -vn -c:a libmp3lame` on demand, cached to disk |
| Media file serving     | In-process `http.ServeMux` on `127.0.0.1:<random>` |

### Frontend (Vue + JavaScript)

| Concern                | Library                                       |
| ---------------------- | --------------------------------------------- |
| Build tool             | [Vite](https://vitejs.dev) 8 + Bun            |
| Framework              | [Vue 3](https://vuejs.org) 5 (`<script setup>`) |
| State                  | [Pinia](https://pinia.vuejs.org) 2            |
| Styling                | [Tailwind CSS](https://tailwindcss.com) 3.4  |
| Canvas overlays        | [`vue-konva`](https://github.com/konvajs) + Konva 9 |
| Waveforms              | [`wavesurfer.js`](https://wavesurfer.xyz) 7   |
| Animations             | [GSAP](https://gsap.com) 3                    |
| Icons                  | [Lucide](https://lucide.dev) (vue-next)        |

---

## 📂 Supported Formats

### Video
`mp4`, `mov`, `avi`, `mkv`, `webm`

### Audio
`mp3`, `wav`, `aac`, `flac`

### Image
`png`, `jpg`, `jpeg`, `gif`, `webp`

### Project files
- Native: `.Gocut` (single JSON file)
- Legacy import: `.json` (compatible with the same schema)

### Export
- `mp4` (H.264 + AAC) — primary format
- `mp3` (MP3 audio-only) — supported with the `libmp3lame` encoder
- `webm` (VP9, `libvpx-vp9`) — supported with `libopus` audio
- `gif` — supported via FFmpeg `palettegen`/`paletteuse` optimization
- `aac` (audio-only, ADTS) — supported with the native `aac` encoder

> **Note:** Removing a video clip from the timeline invalidates in-flight and
> cached preview frames, so the removed source is not reused by the preview.

---

## ⌨️ Keyboard Shortcuts

| Shortcut               | Action                       |
| ---------------------- | ---------------------------- |
| `Space`                | Play / pause                 |
| `←` / `→`              | Step one frame back / forward |
| `Delete` / `Backspace` | Delete selected clip         |
| `S`                    | Toggle snap-to-edges         |
| `Ctrl/Cmd + S`         | Save project                 |
| `Ctrl/Cmd + E`         | Open export dialog           |

> _More J/K/L shuttle and full transport shortcuts are planned for v1.0._

---

## 💾 Data & Storage

Everything Gocut writes at runtime lives under **`~/.gocut/`**:

```
~/.gocut/
├── gocut.db                  # SQLite project database (projects, assets)
├── thumbnails/               # Cached per-asset thumbnails (PNG)
├── audio_cache/              # On-demand MP3 extractions (md5(path).mp3)
└── preview/                  # Preview frame cache keys
```

The in-process media server runs on a random free port on `127.0.0.1` and is
exposed to the JS side via `GetMediaServerPort()`. It refuses to serve any
path that is not part of the current project's asset list.

---

## 🗺️ Roadmap

The full product spec lives in [`prd.md`](../prd.md) at the repo root.

### ✅ v0.8.0 (current)

- [x] Project create / save / load (`.Gocut` JSON files)
- [x] Media import (video / audio / image) with format validation
- [x] Async thumbnail + waveform generation
- [x] Multi-track timeline (video, audio, text, sticker) with drag, trim, split, delete
- [x] Frame-accurate preview (paused) + low-latency playback mode
- [x] Text overlays with full styling
- [x] Stickers & image overlays with transform
- [ ] Stickers export to video (renders correctly in preview; export blocked — see `features.md` §2 #27)
- [x] Color grading (brightness, contrast, saturation, hue, sharpness, vignette, grain, blur)
- [x] Dedicated Color page — wheels, primaries, curves, looks, LUT import, chroma key, live scopes
- [x] Design workspace — node graph compositor with keyframes, easing spline editor, and live viewer
- [x] 11 transitions via FFmpeg `xfade`
- [x] **Live CSS transition preview** — fade, dissolve, wipe, slide, zoom, flip, circle, pixelize, and blur transitions animate in real-time during playback (no FFmpeg round-trip needed)
- [x] **Visual clip indicators** — timeline clips display transition (↔) and effect (🎨) icons so users can see at a glance which clips have modifications applied
- [x] Export to MP4 (H.264 + AAC) with background render, progress events, and cancel
- [x] Export audio-only MP3 with background render, progress events, and cancel
- [x] Export to WebM (VP9, `libvpx-vp9`) with background render, progress events, and cancel
- [x] Export to GIF via `palettegen`/`paletteuse` with background render, progress events, and cancel
- [x] Export audio-only AAC (ADTS) with background render, progress events, and cancel
- [x] Audio controls — per-clip volume, mute, loudness normalization (`loudnorm`), noise reduction (`afftdn`), BGM loop, and ducking
- [x] System font picker (`GetSystemFonts()` binding)
- [x] Auto-save every 60 s
- [x] Cross-platform: Windows, macOS, Linux
- [x] In-app media HTTP server (audio extraction on demand, cached)
- [x] Recent projects on home screen
- [x] Wails v3 desktop shell — native menus (macOS/Linux), tray, file drop, notifications, file associations, single instance, global shortcut, updater
- [x] 2D color wheel control + keyboard timeline editing

### 🚧 Known gaps (being worked on)

- Live transition preview uses CSS approximations (clip-path, opacity, transform). The final exported video uses FFmpeg's native `xfade` filter for pixel-accurate transitions.
- True cross-fade transitions (overlapping two clips) require complex filter graph chaining — currently transitions apply as intro animations on the incoming clip.
- Render queue is single-worker by design (avoids CPU contention with FFmpeg).
- Some PRD features (multi-cam, plugin marketplace, AI effects)
  are intentionally **out of scope** for v1.0.

### 🛣️ v1.0 (planned)

- [ ] All timeline niceties — snap, ripple delete, multi-select, razor tool
- [ ] Full keyframe animation system (transform / opacity / volume) on the timeline
- [ ] Text animations (12 presets)
- [ ] Built-in sticker library / asset pack
- [ ] Audio waveform rendering in the timeline
- [ ] Audio fade-out handles + per-clip volume keyframe envelope drawing (inspector UI)
- [ ] Multiple video + audio tracks
- [ ] Multi-job render queue
- [ ] Performance pass & cross-platform QA

---

## 🤝 Contributing

Gocut is an early-stage project and **every contribution helps** — code,
issues, documentation, design, and testing are all welcome.

### Ground rules

- **Format:** `gofmt` for Go, ESLint for the frontend (`bun run lint`).
- **Commits:** small, focused, with a clear subject line.
- **Pull requests:** open a draft PR early if you want design feedback.
- **Issues:** please use the issue templates and include OS, Gocut version
  (`GetAppVersion()` returns it), and reproduction steps.

### Local development loop

```bash
# 1. Make sure FFmpeg is on PATH
ffmpeg -version

# 2. Run with hot-reload
cd Gocut
wails3 dev

# 3. Build the host-platform binary
wails3 build

# 4. Create a tagged release (optional)
git tag v0.1.0
git push origin v0.1.0
```

### Good first issues

A few candidates right now:

- Add a built-in sticker library / asset pack
- Add unit tests for `internal/ffmpeg/builder.go` filter chain output
- Implement true cross-fade overlap logic between adjacent clips
- Add transition duration slider to the Transitions panel

### Project structure pointers

- All RPC methods live on `internal/app/app.go` — add a new method there and
  run `wails3 generate bindings` (or `wails3 dev`) to regenerate the bindings.
- Frontend stores (`stores/`) are the source of truth for the UI; the Go side
  treats the project as an opaque JSON document passed through `SaveProject`
  / `LoadProject`.
- Heavy work belongs in Go goroutines; the frontend listens for progress via
  Wails events.

---

## 📄 License

Gocut is released under the **Apache License 2.0**. See [`LICENSE`](./LICENSE)
for the full text.

> ⚖️ **FFmpeg note:** Gocut does **not** statically link FFmpeg. It calls
> `ffmpeg` / `ffprobe` from your system `PATH` at runtime, which keeps the
> binary LGPL-friendly. If you ship a static FFmpeg alongside Gocut (e.g. via
> a Windows installer), make sure the FFmpeg licensing terms are respected
> and that proper attribution is included with your distribution.

---

## 🙏 Acknowledgements

Gocut stands on the shoulders of giants:

- [Wails](https://wails.io) — for the Go + Web desktop bridge
- [FFmpeg](https://ffmpeg.org) — for every pixel that gets decoded, filtered, and rendered
- [Vue 3](https://vuejs.org) + [Vite](https://vitejs.dev) + [Pinia](https://pinia.vuejs.org)
- [Tailwind CSS](https://tailwindcss.com), [Konva.js](https://konvajs.org),
  [WaveSurfer.js](https://wavesurfer.xyz), [GSAP](https://gsap.com), [Lucide](https://lucide.dev)
- [ncruces/go-sqlite3](https://github.com/ncruces/go-strftime) — pure-Go SQLite via WASM

And, of course, the open-source video editor community that proved this kind
of project is worth building.

The promo video's music bed was synthesized locally with FFmpeg for this
release — royalty-free, generated in-project, no third-party track to license.

---

<div align="center">

**Gocut** — _Build fast. Edit local. Ship open._

Made with ❤️ using Go, Wails, and Vue.

</div>
