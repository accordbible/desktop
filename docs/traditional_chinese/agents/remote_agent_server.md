# 遠端代理伺服器設定指南

AccordBible Desktop 可於本機執行 AI CLI（**本機 CLI** 模式），亦可連線至 **遠端代理伺服器**，讓多部電腦、手機與瀏覽器共用同一台代理主機。

AccordBible Desktop 透過統一的 REST + WebSocket 協定連線至以下任一相容伺服器：

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *（建議 — 預設連接埠 `33378`）*：
   - 獨立 Go 伺服器（`accordbible-agent-server`），內建 AccordBible 工作區與聖經資料庫自動設定（`~/accordbible/agentic-workspace/` 與 `~/accordbible/data/`）、即時 `/api/workspaces/:ws/lookup` 斜線查詢端點，以及內嵌 Web/PWA 介面。
   - 使用獨立的 `ACCORDBIBLE_AGENT_SERVER_*` 環境變數，不會與同機的 `remote-agent-server-client-app` 衝突。
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *（預設連接埠 `9420`）*：
   - 若您已架設 `agent-server`，只需將 `~/accordbible/agentic-workspace` 加入現有伺服器的工作區列表即可，無需額外架設第二台伺服器。

---

## 第一步：啟動 AccordBible Agent Server

在您的 Mac、Linux 電腦或雲端 VM 上（已安裝 Go 1.23+ 與至少一個已登入的 AI CLI：`agy`、`claude`、`grok` 或 `codex`）：

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

或使用固定 Token 與自訂連接埠：

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

首次啟動時，`accordbible-agent-server` 會自動初始化 `~/accordbible/agentic-workspace/`（包含 `.agents/`、`.claude/`、`.codex/`、`.grok/`、`.cursor/`、`preferences/`、`studies/`、`images/`、`notes/`、`export/` 與 `bibles/`）並同步聖經資料庫至 `~/accordbible/data/`，終端機亦會印出 **`Pairing URI:`**（`agentapp://connect?...`）。

---

## 第二步：連線 AccordBible Desktop

1. 開啟 **AccordBible Desktop → 設定（齒輪圖示）→ AccordBible Agents**。
2. 將模式由 **本機 CLI** 切換為 **遠端代理伺服器**。
3. **快速配對：** 將終端機印出的 **`Pairing URI:`**（`agentapp://connect?url=...&token=...`）貼入 **Paste Pairing URI**，點擊 **Import URI**。
4. **手動設定：**
   - **Remote Agent Server URL：** 例如 `http://192.168.1.50:33378`（區域網路）、`http://100.x.y.z:33378`（Tailscale）或 `https://agent.yourdomain.com`
   - **Remote Agent Token：** 對應 `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - 點擊 **Test & Load** 驗證連線並選擇 **Remote Workspace**（預設自動選擇 `accordbible`）。
5. 點擊 **儲存**，然後開啟 **AccordBible Agents** 分頁即可使用。

---

## 運作方式

| 功能 | 執行位置 | 說明 |
|---|---|---|
| **離線研經與工具** | **桌面版 App** | `~/accordbible/data/` 本機 SQLite 資料庫完全離線可用。 |
| **AI CLI 代理**（`agy`、`claude`、`grok`、`codex`） | **遠端代理伺服器** | 透過 `/events` WebSocket 與 `POST /api/workspaces/:ws/chat/stream` 即時串流思考過程、工具呼叫與回覆，支援行程群組中止（`POST /chat/cancel`）。 |
| **快速 `/` 查詢**（`/bible`、`/commentary` 等） | **遠端代理伺服器** | 呼叫 `accordbible-agent-server` 的 `POST /api/workspaces/:ws/lookup`（若連線至不含 `/lookup` 的通用伺服器則自動改由遠端 CLI 執行）。 |
| **工作區檔案（`studies/`、`preferences/`、`images/` 等）** | **Remote / Local 切換** | 檔案抽屜可直接瀏覽、編輯、重新命名、刪除與匯出遠端工作區檔案，並可透過頂部 **Remote / Local** 按鈕隨時切回本機 `~/accordbible/agentic-workspace/`。 |
| **智慧連結點擊** | **混合模式** | 點擊經文連結直接跳轉至本機聖經視窗；點擊 `.md` 研經報告或圖片則直接從遠端工作區開啟檢視。 |
