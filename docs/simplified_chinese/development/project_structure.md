# 项目结构

完整项目结构对照请参阅英文版 [Project Structure](../../english/development/project_structure.md)。主要目录分工如下：

- **根目录 Go 入口**：`main.go`（Wails v3 启动、媒体服务器、单实例与本地 HTTP API）、`app.go`（绑定前端方法）、`app_update.go`、`journey_map.go`、`map_tiles.go`、`playlist.go`、`remote_agent.go`、`workspace_files.go`。
- **构建配置**：`Taskfile.yml`、`build/config.yml`、`build/{darwin,linux,windows}/`、`build/bin/`。
- **Go 内部包 (`internal/`)**：`ai`、`api`、`config`、`db`、`deeplink`、`export`、`i18n`、`install`、`mapimg`、`notes`、`parser`、`staticdata`、`tts`、`update`。
- **Vue 3 前端 (`frontend/src/`)**：`App.vue`、`bridge/wails.ts`、`stores/appStore.ts`、`composables/`、`utils/`、`components/{bibles,ai,layout,search,teachings,common,tools}/`。
