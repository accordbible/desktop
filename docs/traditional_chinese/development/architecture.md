# 系統架構

**同心聖經桌面版（AccordBible Desktop）** 結合 **純 Go 原生後端** 與 **Vue 3 + Quasar + Pinia + TypeScript** 單頁前端，承載於 **Wails v3**（`github.com/wailsapp/wails/v3`）原生 WebView 中。

```mermaid
flowchart LR
    UI["Vue 3 + Quasar + Pinia<br/>(frontend/src)"] <-->|"Wails v3 綁定<br/>(bridge/wails.ts)"| App["App (app.go)"]
    App --> Internal["internal/*<br/>(config, db, parser, export, notes, ai,<br/>tts, install, update, mapimg, i18n, deeplink)"]
    Main["main.go"] --> Media["本機媒體伺服器與資產中介軟體"]
    Main --> HTTP["選用本地 HTTP API<br/>(127.0.0.1:33355)"]
    HTTP --> API["internal/api (查詢引擎)"]
    Internal --> Data[("~/accordbible/data & data_custom")]
    Internal --> Notes[("~/accordbible/agentic-workspace/notes/*.md")]
```

## 核心支柱
1. **純 Go 後端**：SQLite 使用 `modernc.org/sqlite`（唯讀模式 `mode=ro&immutable=1&_pragma=query_only(ON)`）；原生 `.txt`/`.docx`/`.xlsx` 匯出（無須 `pandoc`）；`skip2/go-qrcode` 與 `internal/mapimg/` 繪製 PNG 地圖。
2. **Wails v3 與 Linux `purego`**：透過 `Taskfile.yml` 與 `wails3 task` 建置。在 Ubuntu 22.04 / Jetson（GTK 4.6）上使用 `CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego`（詳見 [疑難排解：Ubuntu 22.04 / arm64](troubleshooting_arm64_gtk46.md)）。
3. **本機媒體伺服器 (`main.go`)**：提供 `/bhs5_audio/`、`/ognt_audio/`、`/lxx_audio/`、`/lxx_a_audio/`、`/audio/`、`/podcast/`、`/timelines/`、`/bookmedia/` 與 `/dbimage/`。
4. **本地優先筆記與選用 Google Drive 同步 (`internal/notes/`)**：筆記永遠先以純 Markdown 寫入 `~/accordbible/agentic-workspace/notes/`；Google Drive 同步詳見 [設定與疑難排解](../integrations/google_drive_sync.md)。
5. **單實例鎖定、深層連結、AI 代理與自動更新**：支援 `accordbible://`、本地 CLI（`agy`、`claude`、`grok`、`codex`）與 GitHub 發佈自動更新（`internal/update/`）。
