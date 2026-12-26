# Architecture

**AccordBible Desktop** combines a **pure-Go native backend** with a **Vue 3 + Quasar + Pinia + TypeScript** single-page frontend hosted inside a **Wails v3** native WebView (`github.com/wailsapp/wails/v3`).

```mermaid
flowchart LR
    UI["Vue 3 + Quasar + Pinia<br/>(frontend/src)"] <-->|"Wails v3 Bindings<br/>(bridge/wails.ts)"| App["App (app.go)"]
    App --> Config["internal/config<br/>(Settings & Discovery)"]
    App --> DB["internal/db<br/>(SQLite Pool & Tooltips)"]
    App --> Parser["internal/parser<br/>(Ref, HTML, Diff)"]
    App --> Export["internal/export<br/>(.txt, .docx, .xlsx)"]
    App --> Notes["internal/notes<br/>(Markdown & GDrive)"]
    App --> AI["internal/ai<br/>(CLI Runners & Lookups)"]
    App --> TTS["internal/tts<br/>(Platform TTS)"]
    App --> Install["internal/install<br/>(Library & Audio Sync)"]
    App --> Update["internal/update<br/>(Self-Updater)"]
    App --> MapImg["internal/mapimg<br/>(OSM Tile Stitching)"]
    App --> I18n["internal/i18n<br/>(en / tc / sc)"]
    App --> DeepLink["internal/deeplink<br/>(accordbible://)"]
    Main["main.go"] --> Media["Loopback Media Server<br/>& Asset Middleware"]
    Main --> HTTP["Optional Local HTTP API<br/>(127.0.0.1:33355)"]
    HTTP --> API["internal/api<br/>(Triple-Colon Query Engine)"]
    DB --> SQLite[("~/accordbible/data & data_custom")]
    Notes --> LocalMD[("~/accordbible/agentic-workspace/notes/*.md")]
```

---

## Core Architectural Pillars

### 1. Pure-Go Backend (No CGO Required for Core Engine)
- **SQLite (`modernc.org/sqlite`)**: Zero-CGO SQLite driver so cross-compilation to Windows (`amd64` / `arm64`), macOS (`darwin/universal`), and Linux (`amd64` / `arm64`) works seamlessly.
- **Read-Only Pool (`internal/db/pool.go`)**: Databases under `~/accordbible/data/` and `~/accordbible/data_custom/` are opened read-only (`mode=ro&immutable=1&_pragma=query_only(ON)`) for concurrent reads with zero lock contention.
- **Native Exporters (`internal/export/`)**: Generates `.txt`, `.docx`, and `.xlsx` (`xuri/excelize/v2`) directly in Go—no `pandoc` or external binaries required.
- **QR & Map Rendering**: Uses `skip2/go-qrcode` for QR generation and `journey_map.go` + `internal/mapimg/` for server-side OpenStreetMap tile stitching and `.png` export.

### 2. Wails v3 Runtime & Backend Selection
- Builds are orchestrated via `Taskfile.yml` and `wails3 task <platform>:<action>` (`build/config.yml`).
- On **Linux**, the default build uses Wails v3's GTK 4 cgo backend (requires GTK >= 4.10). On older distributions such as **Ubuntu 22.04 / Jetson (GTK 4.6)**, build with `CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego` (see [Troubleshooting: Ubuntu 22.04 / arm64](troubleshooting_arm64_gtk46.md)).
- The frontend communicates with Go exclusively through `frontend/src/bridge/wails.ts`, which wraps the Wails v3 bindings so the **same Vue 3 components** can be reused across **Desktop** (Wails v3 IPC), **Web** (HTTP/WebSocket RPC + `localStorage` + `IndexedDB`), and **Mobile** (Capacitor + loopback Go HTTP server).

### 3. Local Media Server & Asset Middleware (`main.go`)
`main.go` runs both an asset-server middleware and a local loopback media server (`127.0.0.1:<ephemeral>`), serving large binary assets efficiently with HTTP range support (required for smooth HTML5 audio seeking):
- `/bhs5_audio/`, `/ognt_audio/`, `/lxx_audio/`, `/lxx_a_audio/` — Original-language word & lexeme audio (Hebrew, Greek NT, Septuagint)
- `/audio/` — Chapter audio from `data/audio` and `data_custom/audio`
- `/podcast/` — Podcast `.mp3` files referenced by `.m3u` playlists
- `/timelines/books/{en,tc,sc}/` — Localized 66-book timeline infographic PNGs (`~/accordbible/data/timelines/books/{en,tc,sc}/`)
- `/timelines/` — Classic era-level timeline PNGs (`~/accordbible/data/books/Timelines/`)
- `/bookmedia/` — Reference book media assets (with path-traversal guards)
- `/dbimage/` — Image blobs extracted on demand from `images.sqlite`

### 4. Local-First Notes & Optional Google Drive Sync (`internal/notes/`)
- Notes are **always** written immediately as plain Markdown (`.md`) files under `~/accordbible/agentic-workspace/notes/` — completely functional offline and with zero cloud setup.
- Optional two-way Google Drive sync (`drive.go`, `drive_google.go`) layers on top using the user's own OAuth 2.0 credentials and Drive's hidden `appDataFolder` (`drive.appdata` scope).
- Conflicts never overwrite data: the newer copy becomes active and the losing version is saved in `~/accordbible/agentic-workspace/notes/conflicts/`. See [Google Drive Notes Sync](../integrations/google_drive_sync.md).

### 5. Single-Instance Lock, Deep Links & Local HTTP API
- `main.go` enforces single-instance routing and handles OS URL opens for `accordbible://` links, forwarding them to the active window via `AcceptDeepLink` / `AcceptDeepLinkArgs`.
- When enabled in Settings, the optional local HTTP API listens on `127.0.0.1:33355` (`/api/data`, `/api`) and delegates to `internal/api/query_engine.go`.

### 6. Library Setup & On-Demand Audio/Data Sync (`internal/install/`)
- On startup, AccordBible checks `~/accordbible/data/` against the `accordbible/data` manifest on GitHub.
- Supports selective/on-demand module and audio repository downloads (`audio_catalog.json`), plus optional private `accordbible/data_custom` sync via a read-only GitHub Fine-grained PAT (`developer_data_token`).

### 7. Agentic AI Integration (`internal/ai/` & `workspace_files.go`)
- Detects and invokes locally installed AI CLIs (`agy`, `claude`, `grok`, `codex`) inside `~/accordbible`.
- Streams structured thinking, tool calls, and responses back to `AiChatView.vue` via Wails events.
- Includes zero-latency local `/` lookups (`/bible`, `/commentary`, `/lexicon`, `/search`, `/summary`, `/analysis`, `/testimony`) powered directly by `internal/db/`.

### 8. In-App Auto-Updater (`app_update.go`, `internal/update/`)
Checks the latest GitHub release zip for the current OS/architecture, verifies and downloads it, and swaps the binary safely (`swap_unix.go` / `swap_windows.go`) before restarting.

---

## On-Disk Directory Layout (`~/accordbible/`)

```text
~/accordbible/
├── accordbible.json          # UserSettings (UI prefs, tabs, bookmarks, highlights, OAuth keys)
├── data/                     # Core libraries downloaded from accordbible/data
│   ├── bibles/               # .bible SQLite modules
│   ├── commentaries/         # .commentary SQLite modules
│   ├── books/                # .book reference libraries
│   ├── timelines/books/      # Localized 66-book timeline PNGs ({en,tc,sc})
│   ├── chronology.sqlite     # 138 scholarly events & 66 book timelines (EN/TC/SC)
│   ├── audio/                # Downloaded chapter & word audio
│   └── vectors/              # Optional semantic-search embeddings
├── data_custom/              # Optional private/user-added resources (never overwritten by core sync)
└── notes/                    # Local-first Markdown notes
    ├── <b>_<c>_<v>.md       # Verse (v>0), chapter (v=0), or book (c=0,v=0) notes
    ├── notepad.md            # Global Notepad
    ├── topics/*.md           # Multiple named topic notes
    ├── conflicts/            # Preserved conflict copies (never synced)
    ├── .drive-token.json     # Cached Google Drive OAuth token (safe to delete to re-login)
    └── .drive-sync.json      # Content hashes & last sync timestamp
```
