# 專案結構

完整專案結構對照請參閱英文版 [Project Structure](../../english/development/project_structure.md)。主要目錄分工如下：

- **根目錄 Go 入口**：`main.go`（Wails v3 啟動、媒體伺服器、單實例與本地 HTTP API）、`app.go`（綁定前端方法）、`app_update.go`、`journey_map.go`、`map_tiles.go`、`playlist.go`、`remote_agent.go`、`workspace_files.go`。
- **建置設定**：`Taskfile.yml`、`build/config.yml`、`build/{darwin,linux,windows}/`、`build/bin/`。
- **Go 內部套件 (`internal/`)**：`ai`、`api`、`config`、`db`、`deeplink`、`export`、`i18n`、`install`、`mapimg`、`notes`、`parser`、`staticdata`、`tts`、`update`。
- **Vue 3 前端 (`frontend/src/`)**：`App.vue`、`bridge/wails.ts`、`stores/appStore.ts`、`composables/`、`utils/`、`components/{bibles,ai,layout,search,teachings,common,tools}/`。
