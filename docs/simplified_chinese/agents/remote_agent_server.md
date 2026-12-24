# 远程代理服务器设置指南

AccordBible Desktop 可在本地运行 AI CLI（**本机 CLI** 模式），也可连接至 **远程代理服务器**，让多台电脑、手机与浏览器共用同一台代理主机。

AccordBible Desktop 通过统一的 REST + WebSocket 协议连接至以下任一兼容服务器：

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *（推荐 — 默认端口 `33378`）*：
   - 独立 Go 服务器（`accordbible-agent-server`），内置 AccordBible 工作区与圣经数据库自动配置（`~/accordbible/agentic-workspace/` 与 `~/accordbible/data/`）、即时 `/api/workspaces/:ws/lookup` 斜杠查询端点，以及内嵌 Web/PWA 界面。
   - 使用独立的 `ACCORDBIBLE_AGENT_SERVER_*` 环境变量，不会与同机的 `remote-agent-server-client-app` 冲突。
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *（默认端口 `9420`）*：
   - 若您已架设 `agent-server`，只需将 `~/accordbible/agentic-workspace` 加入现有服务器的工作区列表即可，无需额外架设第二台服务器。

---

## 第一步：启动 AccordBible Agent Server

在您的 Mac、Linux 电脑或云端 VM 上（已安装 Go 1.23+ 与至少一个已登录的 AI CLI：`agy`、`claude`、`grok` 或 `codex`）：

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

或使用固定 Token 与自定义端口：

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

首次启动时，`accordbible-agent-server` 会自动初始化 `~/accordbible/agentic-workspace/`（包含 `.agents/`、`.claude/`、`.codex/`、`.grok/`、`.cursor/`、`preferences/`、`studies/`、`images/`、`notes/`、`export/` 与 `bibles/`）并同步圣经数据库至 `~/accordbible/data/`，终端亦会输出 **`Pairing URI:`**（`agentapp://connect?...`）。

---

## 第二步：连接 AccordBible Desktop

1. 打开 **AccordBible Desktop → 设置（齿轮图标）→ AccordBible Agents**。
2. 将模式由 **本机 CLI** 切换为 **远程代理服务器**。
3. **快速配对：** 将终端输出的 **`Pairing URI:`**（`agentapp://connect?url=...&token=...`）粘贴至 **Paste Pairing URI**，点击 **Import URI**。
4. **手动配置：**
   - **Remote Agent Server URL：** 例如 `http://192.168.1.50:33378`（局域网）、`http://100.x.y.z:33378`（Tailscale）或 `https://agent.yourdomain.com`
   - **Remote Agent Token：** 对应 `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - 点击 **Test & Load** 验证连接并选择 **Remote Workspace**（默认自动选择 `accordbible`）。
5. 点击 **保存**，然后打开 **AccordBible Agents** 标签页即可使用。

---

## 工作原理

| 功能 | 执行位置 | 说明 |
|---|---|---|
| **离线研经与工具** | **桌面版 App** | `~/accordbible/data/` 本地 SQLite 数据库完全离线可用。 |
| **AI CLI 代理**（`agy`、`claude`、`grok`、`codex`） | **远程代理服务器** | 通过 `/events` WebSocket 与 `POST /api/workspaces/:ws/chat/stream` 实时流式传输思考过程、工具调用与回复，支持进程组中止（`POST /chat/cancel`）。 |
| **快速 `/` 查询**（`/bible`、`/commentary` 等） | **远程代理服务器** | 调用 `accordbible-agent-server` 的 `POST /api/workspaces/:ws/lookup`（若连接至不含 `/lookup` 的通用服务器则自动改由远程 CLI 执行）。 |
| **工作区文件（`studies/`、`preferences/`、`images/` 等）** | **Remote / Local 切换** | 文件抽屉可直接浏览、编辑、重命名、删除与导出远程工作区文件，并可通过顶部 **Remote / Local** 按钮随时切回本地 `~/accordbible/agentic-workspace/`。 |
| **智能链接点击** | **混合模式** | 点击经文链接直接跳转至本地圣经窗口；点击 `.md` 研经报告或图片则直接从远程工作区打开查看。 |
