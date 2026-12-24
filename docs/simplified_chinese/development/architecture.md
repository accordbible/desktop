# 系统架构

**同心圣经桌面版（AccordBible Desktop）** 结合 **纯 Go 原生后端** 与 **Vue 3 + Quasar + Pinia + TypeScript** 单页前端，承载于 **Wails v3**（`github.com/wailsapp/wails/v3`）原生 WebView 中。

```mermaid
flowchart LR
    UI["Vue 3 + Quasar + Pinia<br/>(frontend/src)"] <-->|"Wails v3 绑定<br/>(bridge/wails.ts)"| App["App (app.go)"]
    App --> Internal["internal/*<br/>(config, db, parser, export, notes, ai,<br/>tts, install, update, mapimg, i18n, deeplink)"]
    Main["main.go"] --> Media["本地媒体服务器与资源中间件"]
    Main --> HTTP["可选本地 HTTP API<br/>(127.0.0.1:33355)"]
    HTTP --> API["internal/api (查询引擎)"]
    Internal --> Data[("~/accordbible/data & data_custom")]
    Internal --> Notes[("~/accordbible/agentic-workspace/notes/*.md")]
```

## 核心支柱
1. **纯 Go 后端**：SQLite 使用 `modernc.org/sqlite`（只读模式 `mode=ro&immutable=1&_pragma=query_only(ON)`）；原生 `.txt`/`.docx`/`.xlsx` 导出（无需 `pandoc`）；`skip2/go-qrcode` 与 `internal/mapimg/` 绘制 PNG 地图。
2. **Wails v3 与 Linux `purego`**：通过 `Taskfile.yml` 与 `wails3 task` 构建。在 Ubuntu 22.04 / Jetson（GTK 4.6）上使用 `CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego`（详见 [故障排除：Ubuntu 22.04 / arm64](troubleshooting_arm64_gtk46.md)）。
3. **本地媒体服务器 (`main.go`)**：提供 `/bhs5_audio/`、`/ognt_audio/`、`/lxx_audio/`、`/lxx_a_audio/`、`/audio/`、`/podcast/`、`/timelines/`、`/bookmedia/` 与 `/dbimage/`。
4. **本地优先笔记与可选 Google Drive 同步 (`internal/notes/`)**：笔记永远先以纯 Markdown 写入 `~/accordbible/agentic-workspace/notes/`；Google Drive 同步详见 [设置与故障排除](../integrations/google_drive_sync.md)。
5. **单实例锁定、深度链接、AI 代理与自动更新**：支持 `accordbible://`、本地 CLI（`agy`、`claude`、`grok`、`codex`）与 GitHub 发布自动更新（`internal/update/`）。
