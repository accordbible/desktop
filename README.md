# AccordBible

[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go)](https://go.dev/)
[![Wails v3](https://img.shields.io/badge/Wails-v3-DF0000)](https://wails.io/)
[![Vue 3 + Quasar](https://img.shields.io/badge/Vue%203-Quasar-1976D2?logo=vuedotjs)](https://quasar.dev/)

**A native, local-first, AI-powered Bible study desktop application built with Go (Wails v3) and Vue 3 + Quasar.**

**AccordBible** (`AccordBible` / `AccordBible.app`) brings together deep biblical scholarship, instant in-memory original-language analysis, local-first study notes, native exports, and agentic AI CLI workflows in a fast, distraction-free two-pane desktop workspace. It directly uses the `~/accordbible/data/` and `~/accordbible/data_custom/` SQLite libraries with **zero database migration**.

<p align="center">
  <img width="1512" height="982" alt="dark_mode" src="https://github.com/user-attachments/assets/4f33f206-37a2-4053-9213-02ce7c547036" />
  <br />
  <em>Dark Mode</em>
</p>

<p align="center">
  <img width="1512" height="982" alt="light_mode" src="https://github.com/user-attachments/assets/b404d924-d3b3-4501-b1b3-cb808005ef57" />
  <br />
  <em>Light Mode</em>
</p>

---

## Key Features

### Native Two-Pane Workspace
- **Resizable Split View**: Drag the divider between the Bible pane and the Study Tools pane; your preferred width is saved automatically. Switch anytime between **Bible Only**, **Split (Both)**, and **Tools Only** layouts.
- **Multiple Bible & Tool Tabs**: Open multiple Bible and Tool tabs in each pane (restored automatically across sessions), reorder tabs, close other tabs, or open a **Multi-Tool Workspace** with 1–5 columns, adjustable pane heights (`0.5x`–`2.5x`), and built-in presets (*Chapter Study*, *Verse Deep Dive*, *Word & Topic Study*, *Study & Notes*) plus custom saved presets.
- **Synchronized Navigation & History**: Back/Forward navigation (`Alt+Left` / `Alt+Right`), synced scrolling between panes and tools, dynamic window title (`[NET] John 3:16 · Commentary`), and full **English**, **Traditional Chinese (繁體中文)**, and **Simplified Chinese (简体中文)** localization.

### 6 Bible Reading Modes & Original Languages
- **Standard & Tagged Translations**: Continuous prose paragraphs, section headings, poetry indentation, red-letter words of Jesus, footnotes, cross-reference links, and translation-specific book lists (including Apocrypha/deuterocanonical books and NT-only texts).
- **5 Original-Language Modes**:
  - `ORB` — Original Reader Bible (BHS5 Hebrew RTL / OGNT Greek LTR)
  - `OIB` — Original Interlinear Bible (word-by-word lexeme, Strong's link, gloss)
  - `OPB` — Original Parallel Bible (original text alongside 2 OT + 2 NT clause translations)
  - `ODB` — Original Discourse Bible (dynamic clause injection, main-verb underlining, speech/quotation styling, 1 OT + 1 NT translation)
  - `OLB` — Original Linguistic Bible (interactive `c1`/`°°` clause highlighting)
- **Instant Hover Tooltips & Audio**: Sub-2ms in-memory lookups for Hebrew/Greek morphology (`morphology.sqlite`), Strong's lexicons, study notes, and BHS5/OGNT word & lexeme pronunciation audio.
- **Mutual Highlighting**: Hovering a Hebrew or Greek word highlights its clause, matching Strong's/lexical occurrences across parallel panes, and the focal word.

### Complete Study Tools & Search
- **Commentaries & Analysis**: 30+ classic commentaries (Barnes, Henry, Clarke, Gill, Calvin, Pulpit, etc.) + AI Commentaries, **Book Analysis** (10 structured sections), and **Chapter Summaries**.
- **Cross-References & Treasury**: ScrollMapper cross-reference expansion with book/chapter distribution bar charts (PNG exportable), filtering, and **Treasury of Scripture Knowledge (TSKe)** with clickable person/place/Strong's links.
- **Morphology & Indexes**: Per-word morphology cards with tag filtering and parsing breakdowns; **Book, Chapter, and Verse Indexes** with People Relationship Graphs, Chapter Maps, and Original/Translation Vocabulary (with `1x` hapax and `2-3x` rare word badges).
- **Comparison**: Sticky **Chapter Comparison** table (Verse-by-Verse with English & Chinese word-diff highlighting, or Side-by-Side) and **Verse Comparison** across up to 6 translations.
- **Search**: Literal, Regular Expression, and **Semantic Search** (via local Ollama `paraphrase-multilingual` embeddings), plus Promises, Parallels, Topics, Characters, Locations, **Bible Names** (2,619+ names), **Relationships** (interactive Family Graph), **Maps** (OpenStreetMap + Leaflet with distance measurement), **Dictionaries**, **Encyclopedias**, **Lexicons**, **Bible Chronology** (138 scholarly events with Scope/Era/Confidence filters, anchor evidence & analysis in EN/TC/SC), **Book-by-Book Timelines** (all 66 books synced with the Bible pane + high-res infographic PNGs + classic Era Overviews), **365-Day Reading Plan**, and **Reference Books** (`.book`).
- **Audio & Podcasts**: Numeric-sorted **Bible Audio** (including BHS5/OGNT word-by-word verse playback, `0.75×`–`2×` speed, loop, and on-demand downloads) and **Bible Podcast** (classic Mac `.m3u` playlist support, chapter 0 overviews, auto-advance).

### Local-First Notes, Native Exports & Deep Links
- **Markdown Notes & Sync**: Verse, chapter, and book notes plus a global **Notepad** saved locally in `~/accordbible/agentic-workspace/notes/`, with live reference linking, note indicators in the Bible text, optional two-way **Google Drive** sync, and `.zip` archive import/export.
- **Pure-Go Native Exports**: Export chapters, search results, cross-references, commentaries, morphology tables, indexes, and timelines as `.txt`, `.docx`, `.xlsx`, or `.png` using native OS Save dialogs—no `pandoc` required.
- **Deep Links & Local HTTP API**: Open and share `accordbible://` links and QR codes, and optionally enable the local REST API (`127.0.0.1:33355/api/data`).

### AccordBible Agents
- Unified **AccordBible Agents** panel supporting both **Local CLI** (**Antigravity (`agy`)**, **Claude Code (`claude`)**, **Grok Build (`grok`)**, and **Codex (`codex`)**) and **Remote Agent Server** ([AccordBible Agents](https://github.com/accordbible/agents) on port `33378` or [Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app) on port `9420`, with Pairing URI import, workspace selector, and Remote/Local file toggle).
- Runs inside `~/accordbible/agentic-workspace/` using each CLI's workspace personas, skills (including `/update-agents`), and `/` slash commands, with live thinking/tool/system-log panels, text/verse quoting, searchable folder/file browser (`studies/`, `preferences/`, `notes/`, `images/`, `export/`, `bibles/`), and instant `/bible`, `/commentary`, `/lexicon`, `/search`, `/summary`, `/analysis`, and `/testimony` lookups.

---

## Download & Install

Prebuilt binaries are available on [GitHub Releases](https://github.com/accordbible/desktop/releases) ([latest release: **v2.1**](https://github.com/accordbible/desktop/releases/tag/v2.1)) and in `build/bin/`:

> **Latest Release (`v2.1` — 2027-01-01):** Rebuilt binaries for all platforms (Windows `amd64`/`arm64`, macOS Universal, Linux `amd64`/`arm64`). Adds custom two-layer **`-Int` Interlinear** language mixing (`EN | 繁 | 简 | Hide`, inline `layers` menu, instant reload on Settings save for `-Int`/`-Par`/`-Dis`), trilingual **Word Study** (menus, EN/ZH candidate lookup, tooltip `insights` button, two-way **Word Study ↔ Lexicon** links, clickable forms & MT/NT/LXX chips), compact LXX morphology search buttons, inline marker stripping for selection search, 2-line wrapping + hover tooltips in entry lists, and splitter/selection-bar reliability fixes.

| Platform | Architecture | Download / Install |
| :--- | :--- | :--- |
| **Windows** | `x86-64` (64-bit) | Download and unzip [`AccordBible-Windows-amd64.exe.zip`](https://github.com/accordbible/desktop/releases/latest/download/AccordBible-Windows-amd64.exe.zip) ([`build/bin`](https://github.com/accordbible/desktop/blob/main/build/bin/Windows/AccordBible.exe.zip)) |
| **Windows (ARM64)** | `arm64` | Download and unzip [`AccordBible-Windows-arm64.exe.zip`](https://github.com/accordbible/desktop/releases/latest/download/AccordBible-Windows-arm64.exe.zip) ([`build/bin`](https://github.com/accordbible/desktop/blob/main/build/bin/Windows-arm/AccordBible.exe.zip)) |
| **macOS** | Universal (`x86_64` Intel + `arm64` Apple Silicon) | Download and unzip [`AccordBible-macOS.zip`](https://github.com/accordbible/desktop/releases/latest/download/AccordBible-macOS.zip) ([`build/bin`](https://github.com/accordbible/desktop/blob/main/build/bin/macOS/AccordBible.zip)) |
| **Linux** | `x86-64` (64-bit) | Run the `x86-64` installer below, or download [`AccordBible-Linux-amd64.zip`](https://github.com/accordbible/desktop/releases/latest/download/AccordBible-Linux-amd64.zip) ([`build/bin`](https://github.com/accordbible/desktop/blob/main/build/bin/Linux/AccordBible.zip)) |
| **Linux (ARM64)** | `arm64` / `aarch64` | Run the ARM64 installer below, or download [`AccordBible-Linux-arm64.zip`](https://github.com/accordbible/desktop/releases/latest/download/AccordBible-Linux-arm64.zip) ([`build/bin`](https://github.com/accordbible/desktop/blob/main/build/bin/Linux-arm/AccordBible.zip)) |

### Linux One-Line Installer (Ubuntu / Desktop)
**`x86-64`:**
```bash
curl -fsSL https://raw.githubusercontent.com/accordbible/desktop/main/build/bin/Linux/install.sh | bash
```

**ARM64 (`aarch64`):**
```bash
curl -fsSL https://raw.githubusercontent.com/accordbible/desktop/main/build/bin/Linux-arm/install.sh | bash
```
This downloads `AccordBible`, installs it to `~/.local/bin/`, and sets up the application icon and `.desktop` launcher entry. See [build/bin/README.md](build/bin/README.md) for manual instructions and macOS Gatekeeper notes.

---

## Quick Start

### 1. First Launch & Automatic Library Setup
When you launch **AccordBible**, it automatically checks `~/accordbible/data/`:
- If libraries are missing or updated on GitHub, the built-in **Library Setup** downloads and unpacks the Bible databases, podcast playlists, default audio (`NET`, `AHGB`, `BHS5`, `OGNT`), and `accordbible-agentic-workspace.zip` into `~/accordbible/agentic-workspace/`.
- Existing libraries are recognized automatically without re-downloading.
- If you are offline and libraries are already present, the app launches immediately using your local files.

### 2. Enable Semantic Search (Optional)
Semantic search across verses, dictionaries, encyclopedias, topics, promises, parallels, and names uses a local [Ollama](https://ollama.com/download) embedding model:

```bash
ollama pull paraphrase-multilingual
```

### 3. Enable AccordBible Agents (Optional)
Install and sign in to at least one supported CLI tool on your system:
- **Antigravity** (`agy`)
- **Claude Code** (`claude`)
- **Grok Build** (`grok`)
- **Codex** (`codex`)

AccordBible automatically detects installed CLIs on `PATH`, `~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, and `~/.nvm`.

---

## Documentation

Read the standalone, comprehensive documentation in **English**, **繁體中文 (Traditional Chinese)**, and **简体中文 (Simplified Chinese)** at [docs/README.md](docs/README.md):

| Section | English | 繁體中文 | 简体中文 |
|---|---|---|---|
| **Documentation Home** | [English](docs/english/README.md) | [繁體中文](docs/traditional_chinese/README.md) | [简体中文](docs/simplified_chinese/README.md) |
| **Basics** | [Basics](docs/english/basics/README.md) | [基礎教學](docs/traditional_chinese/basics/README.md) | [基础教程](docs/simplified_chinese/basics/README.md) |
| **Layout & Workspace** | [Layout](docs/english/layout/README.md) | [介面與工作區](docs/traditional_chinese/layout/README.md) | [界面与工作区](docs/simplified_chinese/layout/README.md) |
| **Bibles & Original Languages** | [Bibles](docs/english/bibles/README.md) | [聖經與原文](docs/traditional_chinese/bibles/README.md) | [圣经与原文](docs/simplified_chinese/bibles/README.md) |
| **Study Tools** | [Study Tools](docs/english/tools/README.md) | [研經工具](docs/traditional_chinese/tools/README.md) | [研经工具](docs/simplified_chinese/tools/README.md) |
| **Search & Reference** | [Search](docs/english/search/README.md) | [搜索與參考](docs/traditional_chinese/search/README.md) | [搜索与参考](docs/simplified_chinese/search/README.md) |
| **AccordBible Agents** | [Agents](docs/english/agents/README.md) | [AccordBible 代理](docs/traditional_chinese/agents/README.md) | [AccordBible 代理](docs/simplified_chinese/agents/README.md) |
| **Integrations & API** | [Integrations](docs/english/integrations/README.md) | [整合與 API](docs/traditional_chinese/integrations/README.md) | [集成与 API](docs/simplified_chinese/integrations/README.md) |
| **Settings Reference** | [Settings](docs/english/settings/README.md) | [設定參考](docs/traditional_chinese/settings/README.md) | [设置参考](docs/simplified_chinese/settings/README.md) |
| **Development & Building** | [Development](docs/english/development/README.md) | [開發指南](docs/traditional_chinese/development/README.md) | [开发指南](docs/simplified_chinese/development/README.md) |

---

## Building from Source

### Prerequisites
- **Go 1.23+** (module targets Go 1.26)
- **Node.js 20+**
- **Wails CLI v3**: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- **Linux only**: `libgtk-4-dev` and `libwebkitgtk-6.0-dev`

### Build Commands

```bash
# Development mode with hot reload
wails3 dev

# macOS (Universal binary for Apple Silicon + Intel -> bin/AccordBible.app)
wails3 task darwin:package:universal

# macOS (current architecture -> bin/AccordBible.app)
wails3 task darwin:package

# Windows (amd64 + NSIS installer)
wails3 task windows:package ARCH=amd64

# Windows (arm64)
wails3 task windows:build ARCH=arm64

# Linux (amd64)
wails3 task linux:build ARCH=amd64

# Linux (arm64)
wails3 task linux:build ARCH=arm64

# Linux (arm64 on Ubuntu 22.04 / Jetson / GTK < 4.10 using purego)
CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego
```

> On Ubuntu 22.04 / arm64 (or any Linux system with GTK 4 < 4.10), see [Troubleshooting: Ubuntu 22.04 / arm64 (GTK 4.6)](docs/english/development/troubleshooting_arm64_gtk46.md).

### Running Tests

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```


## License

<a href="https://github.com/accordbible/desktop">AccordBible Desktop App</a> © 2026 by <a href="https://github.com/accordbible">Eliran Wong</a> is licensed under <a href="https://creativecommons.org/licenses/by-nc-sa/4.0/">Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International</a><img src="https://mirrors.creativecommons.org/presskit/icons/cc.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/by.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/nc.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;"><img src="https://mirrors.creativecommons.org/presskit/icons/sa.svg" alt="" style="max-width: 1em;max-height:1em;margin-left: .2em;">