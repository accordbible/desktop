# 同心聖經 代理（桌面版）

**同心聖經 代理（AccordBible Agents）** 是同心聖經桌面版的統一 AI 研經工作區。隨時可從頂部工具列的**機器人圖示**、左側抽屜或工具窗格 `+` 選單開啟。

---

## 桌面版使用代理的兩種方式

在 **設定 → 同心聖經代理（AccordBible Agents）** 中可自由切換以下模式：

1. **本機 CLI 模式 *（預設）*** — 直接在本機執行已登入的 AI CLI（`agy`、`claude`、`grok`、`codex`），於 `~/accordbible/agentic-workspace/` 內運作，無需另設 API 金鑰或伺服器。
2. **遠端代理伺服器模式（Remote Agent Server）** — 無需在本機安裝 CLI，可連線至集中式電腦或雲端伺服器（桌面版、網頁版與行動版共用同一套代理與研究檔案）：
   - **已有配對連結（Pairing URI）？** 向伺服器管理者／開發者取得 `agentapp://connect?...` 配對連結（或伺服器網址 + Token），貼上至 **設定 → 同心聖經代理 → Remote Agent Server** 即可連線。
   - **想自行架設遠端代理伺服器？** 請依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 的說明架設獨立伺服器（預設連接埠 `33378`），或參閱 [遠端代理伺服器設定指南](remote_agent_server.md)。若您已執行 **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**（連接埠 `9420`），直接將 `~/accordbible/agentic-workspace` 加入現有工作區即可。

---

## 支援的 AI CLI

系統會自動從 `PATH` 與常見安裝路徑（`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、`~/.nvm`）偵測已登入的 CLI：

| CLI | 名稱 | 工作區資料夾 |
|---|---|---|
| `agy` | **Antigravity** | `~/accordbible/agentic-workspace/.agents` |
| `claude` | **Claude Code** | `~/accordbible/agentic-workspace/.claude` |
| `grok` | **Grok Build** | `~/accordbible/agentic-workspace/.grok` |
| `codex` | **Codex** | `~/accordbible/agentic-workspace/.codex` |

### 安裝與登入
- **Antigravity (`agy`)**：[antigravity.google/download](https://antigravity.google/download)（請選 **CLI** 版本），執行 `agy` 登入。
- **Claude Code (`claude`)**：[code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart)，執行 `claude` 登入。
- **Grok Build (`grok`)**：[grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli)，執行 `grok` 登入。
- **Codex (`codex`)**：[learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started)，執行 `codex` 登入。

---

## 完整代理介面操作指南

### 頂部工具列

| 按鈕 | 圖示 | 功能 |
|---|---|---|
| **後端選擇器** | 下拉選單 | 切換 `agy`、`claude`、`grok`、`codex`。 |
| **角色與技能** | `tune` | 展開／收合可搜尋的 **Persona（角色）** 與 **Skill（技能）** 下拉選單。 |
| **已儲存研究** | `folder` | 開啟工作區檔案瀏覽器（`studies/`、`preferences/`、`notes/`、`images/`、`export/`、`bibles/`）。 |
| **歷史對話** | `history` | 檢視、繼續或刪除先前對話（顯示後端與時間戳記）。 |
| **新對話** | `add_comment` | 清除目前 CLI 工作階段並開始新對話。 |
| **清除** | `delete_sweep` | 清除目前畫面上的對話紀錄。 |
| **匯出 DOCX** | `download` | 將目前對話匯出為 `.docx` 檔。 |
| **列印** | `print` | 列印目前對話。 |

---

### 輸入框上方工具列

所有精簡圖示按鈕皆集中於輸入框正上方（滑鼠移上可顯示提示文字 Tooltip）：

1. **引用反白文字（Quote highlight，`format_quote`）** — 擷取您在聖經窗格、研經工具或代理回覆中**實際反白選取的文字**，以及該選取所在的**精確經文出處**（而非頂端捲動停留的節數）。
   - 以可移除標籤顯示**選取文字預覽 + 出處**（例如 `"lived with Laban" · Genesis 32:4`），滑鼠懸停可查看完整文字。
   - 亦可從浮動選取列、經文右鍵選單或搜尋結果點擊 **Quote in Agents**。
2. **引用本節經文（Quote this verse，`menu_book`）** — 擷取並附上**目前作用中的完整聖經經文**（含譯本與出處，例如 `NET John 3:16`）。
3. **預設指令（Presets，`bolt`）** — 位於「引用本節經文」與「建議」按鈕之間，依序提供 10 個針對目前書卷／章／節的一鍵指令：

   | 選單項目 | 送出指令 | 執行方式 |
   |---|---|---|
   | **Bible** | `/bible <目前譯本> <出處>` | 即時本機資料庫查詢 *（自動採用目前聖經窗格的譯本，覆寫 `preferences/bible.md`）* |
   | **Book Analysis** | `/analysis <書卷>` | 即時基準書卷導論查詢 |
   | **Chapter Summary** | `/summary <書卷> <章>` | 即時基準章節摘要查詢 |
   | **Commentary** | `/commentary <常用註釋> <出處>` | 即時本機資料庫查詢 |
   | **Cross-references** | `/xrefs <目前譯本> <出處>` | 即時本機資料庫查詢 |
   | **Morphology** | `/morphology <出處>` | 即時本機資料庫查詢 |
   | **Interlinear** | `/interlinear <出處>` | 即時本機資料庫查詢 |
   | **Hebrew/Greek** | `/original <出處>` | 即時本機資料庫查詢 |
   | **Testimony** | `/testimony <出處>` | **完整 AI CLI 技能**（本地資料庫 + 網路查證 + 經文查詢 + 儲存至 `studies/`） |
   | **Application** | `/application <出處>` | **完整 AI CLI 技能** |

4. **建議（Suggestion，`auto_awesome`）** — 提供 5 種內建研經提問範本；點擊後若尚無引用標籤會自動附上目前經文並填入輸入框，方便修改後送出：
   - **Full Analysis**（完整分析）、**Structural Outline**（結構大綱）、**Word Study**（原文字詞研究）、**Cross-references**（串珠綜合）、**Practical Living**（實踐靈修）。
5. **自動捲動（Auto-scroll）** — 串流回覆時自動捲動至底部（儲存於 `settings.auto_scroll`）。

---

## `/` 斜線指令、即時查詢與指定聖經譯本

在輸入框輸入 `/` 會彈出所有查詢、技能與指令檔案的自動完成選單（`↑` / `↓` 移動，`Tab` / `Enter` 插入）。

### 如何在 `/bible` 指定不同聖經譯本
在 `/bible` 後面、經文出處前面填入一個或多個已安裝的譯本縮寫（不分大小寫，可用空白、逗號或分號分隔）：
- **單一譯本**：`/bible KJV John 3:16`、`/bible CUV John 3:16-18`
- **多譯本對照**：`/bible KJV NET CUV John 3:16`、`/bible BSB, ESV Romans 8:1-4`
- **預設譯本**：`/bible John 3:16` 會使用 `preferences/bible.md`（預設 `NET`）。
- 凡位於 `~/accordbible/data/bibles/` 或 `~/accordbible/data_custom/bibles/` 下的 `.bible` 檔案皆可自動辨識。
- 點擊 **Presets (`bolt`) → Bible** 會自動帶入**目前聖經窗格的譯本**。

### 即時直接查詢（免呼叫 AI CLI）
`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`（`/chapter-summary`）、`/analysis`（`/book-analysis`）會直接執行本機 Python 查詢腳本（遠端模式則呼叫 `POST /api/workspaces/:ws/lookup`）。

### 完整 AI 代理技能（由 AI CLI 執行）
其餘指令（包含 **`/testimony`**、**`/application`**、**`/update-agents`**、講章／靈修等技能與所有自由提問）一律交由選定的 AI CLI 完整執行 `SKILL.md` 工作流程。

---

## 執行面板、智慧連結與檔案瀏覽器（`Saved studies`）

- 串流時提供三個可收合面板：**Thinking Monologue**、**Tool Execution**、**System Log**。
- 點擊經文連結可跳轉聖經窗格；點擊檔案連結（即使顯示文字含經文出處）會於內建閱讀器／編輯器開啟。
- **Saved studies**：依最新修改時間排序，支援 **Filter files…**、完整列點擊展開資料夾／開啟檔案、新增主題筆記、重新命名、刪除、匯出，以及遠端模式下的 **Remote / Local** 切換；修改 `agentic-workspace/notes/` 會自動重建索引並觸發 Google Drive 同步。
- **更新技能**：執行 `/update-agents` 可從 `accordbible-agentic-workspace.zip` 更新技能並完整保留 `studies/`、`notes/`、`images/`、`export/`、`bibles/` 與 `preferences/`。

---

## 快捷鍵與開發者參考

- `Ctrl + S` / `Cmd + S`：編輯模式儲存筆記，或對話模式送出訊息。
- `Ctrl + Enter` / `Cmd + Enter`：送出訊息。

| 項目 | 實作位置 |
|---|---|
| **介面元件** | `frontend/src/components/ai/AiChatView.vue`、`AgentFileTreeNode.vue`、`SettingsDialog.vue` |
| **選取追蹤** | `selectionForSearchWithArea()`（`frontend/src/composables/useBibleEvents.ts`）回傳 `{ text, area, bcv }` |
| **直接查詢路由** | `internal/ai/retriever.go`（已排除 `/testimony`、`/application` 等代理技能） |
| **遠端代理用戶端** | `remote_agent.go`（`/lookup`、`/chat/stream`、`/chat/cancel`、`/chat/clear`、`/events` WebSocket） |
| **工作區檔案 API** | `workspace_files.go`（含 `mirrorPreferenceFile` 與 `isNotesWorkspacePath` 同步保護） |

👉 **遠端伺服器架設指南：** [Remote Agent Server Setup](remote_agent_server.md)
