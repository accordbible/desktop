# 同心圣经 代理（桌面版）

**同心圣经 代理（AccordBible Agents）** 是同心圣经桌面版的统一 AI 研经工作区。随时可从顶部工具栏的**机器人图标**、左侧抽屉或工具窗格 `+` 菜单打开。

---

## 桌面版使用代理的两种方式

在 **设置 → 同心圣经代理（AccordBible Agents）** 中可自由切换以下模式：

1. **本地 CLI 模式 *（默认）*** — 直接在本机运行已登录的 AI CLI（`agy`、`claude`、`grok`、`codex`），在 `~/accordbible/agentic-workspace/` 内运行，无需额外 API 密钥或服务器。
2. **远程代理服务器模式（Remote Agent Server）** — 无需在本机安装 CLI，可连接至集中式电脑或云服务器（桌面版、网页版与移动版共用同一套代理与研究文件）：
   - **已有配对链接（Pairing URI）？** 向服务器管理员／开发者获取 `agentapp://connect?...` 配对链接（或服务器地址 + Token），粘贴至 **设置 → 同心圣经代理 → Remote Agent Server** 即可连接。
   - **想自行架设远程代理服务器？** 请依照 **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** 的说明架设独立服务器（默认端口 `33378`），或参阅 [远程代理服务器配置指南](remote_agent_server.md)。若您已运行 **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**（端口 `9420`），直接将 `~/accordbible/agentic-workspace` 加入现有工作区即可。

---

## 支持的 AI CLI

系统会自动从 `PATH` 与常见安装路径（`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、`~/.nvm`）检测已登录的 CLI：

| CLI | 名称 | 工作区文件夹 |
|---|---|---|
| `agy` | **Antigravity** | `~/accordbible/agentic-workspace/.agents` |
| `claude` | **Claude Code** | `~/accordbible/agentic-workspace/.claude` |
| `grok` | **Grok Build** | `~/accordbible/agentic-workspace/.grok` |
| `codex` | **Codex** | `~/accordbible/agentic-workspace/.codex` |

### 安装与登录
- **Antigravity (`agy`)**：[antigravity.google/download](https://antigravity.google/download)（请选 **CLI** 版本），运行 `agy` 登录。
- **Claude Code (`claude`)**：[code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart)，运行 `claude` 登录。
- **Grok Build (`grok`)**：[grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli)，运行 `grok` 登录。
- **Codex (`codex`)**：[learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started)，运行 `codex` 登录。

---

## 完整代理界面操作指南

### 顶部工具栏

| 按钮 | 图标 | 功能 |
|---|---|---|
| **后端选择器** | 下拉菜单 | 切换 `agy`、`claude`、`grok`、`codex`。 |
| **角色与技能** | `tune` | 展开／收起可搜索的 **Persona（角色）** 与 **Skill（技能）** 下拉菜单。 |
| **已保存研究** | `folder` | 打开工作区文件浏览器（`studies/`、`preferences/`、`notes/`、`images/`、`export/`、`bibles/`）。 |
| **历史对话** | `history` | 查看、继续或删除先前对话（显示后端与时间戳）。 |
| **新对话** | `add_comment` | 清除当前 CLI 会话并开始新对话。 |
| **清除** | `delete_sweep` | 清除当前画面上的对话记录。 |
| **导出 DOCX** | `download` | 将当前对话导出为 `.docx` 文件。 |
| **打印** | `print` | 打印当前对话。 |

---

### 输入框上方工具栏

所有精简图标按钮均集中于输入框正上方（鼠标悬停可显示提示文字 Tooltip）：

1. **引用选中文本（Quote highlight，`format_quote`）** — 截取您在圣经窗格、研经工具或代理回复中**实际选中高亮的文字**，以及该选中文本所在的**精确经文出处**（而非顶部滚动停留的节数）。
   - 以可移除标签显示**选中文字预览 + 出处**（例如 `"lived with Laban" · Genesis 32:4`），悬停可查看完整文字。
   - 亦可从浮动选择栏、经文右键菜单或搜索结果点击 **Quote in Agents**。
2. **引用本节经文（Quote this verse，`menu_book`）** — 获取并附上**当前活动经文的完整文本**（含译本与出处，例如 `NET John 3:16`）。
3. **预设指令（Presets，`bolt`）** — 位于「引用本节经文」与「建议」按钮之间，按以下顺序提供 10 个针对当前书卷／章／节的一键指令：

   | 菜单项 | 发送指令 | 执行方式 |
   |---|---|---|
   | **Bible** | `/bible <当前译本> <出处>` | 即时本地数据库查询 *（自动采用当前圣经窗格的译本，覆盖 `preferences/bible.md`）* |
   | **Book Analysis** | `/analysis <书卷>` | 即时基准书卷导论查询 |
   | **Chapter Summary** | `/summary <书卷> <章>` | 即时基准章节摘要查询 |
   | **Commentary** | `/commentary <常用注释> <出处>` | 即时本地数据库查询 |
   | **Cross-references** | `/xrefs <当前译本> <出处>` | 即时本地数据库查询 |
   | **Morphology** | `/morphology <出处>` | 即时本地数据库查询 |
   | **Interlinear** | `/interlinear <出处>` | 即时本地数据库查询 |
   | **Hebrew/Greek** | `/original <出处>` | 即时本地数据库查询 |
   | **Testimony** | `/testimony <出处>` | **完整 AI CLI 技能**（本地数据库 + 网络查证 + 经文查询 + 保存至 `studies/`） |
   | **Application** | `/application <出处>` | **完整 AI CLI 技能** |

4. **建议（Suggestion，`auto_awesome`）** — 提供 5 种内置研经提问模板；点击后若尚无引用标签会自动附上当前经文并填入输入框，方便修改后发送：
   - **Full Analysis**（完整分析）、**Structural Outline**（结构大纲）、**Word Study**（原文字词研究）、**Cross-references**（串珠综合）、**Practical Living**（实践灵修）。
5. **自动滚动（Auto-scroll）** — 流式回复时自动滚动至底部（保存于 `settings.auto_scroll`）。

---

## `/` 斜杠指令、即时查询与指定圣经译本

在输入框输入 `/` 会弹出所有查询、技能与指令文件的自动补全菜单（`↑` / `↓` 移动，`Tab` / `Enter` 插入）。

### 如何在 `/bible` 指定不同圣经译本
在 `/bible` 后面、经文出处前面填入一个或多个已安装的译本缩写（不区分大小写，可用空格、逗号或分号分隔）：
- **单一译本**：`/bible KJV John 3:16`、`/bible CUV John 3:16-18`
- **多译本对照**：`/bible KJV NET CUV John 3:16`、`/bible BSB, ESV Romans 8:1-4`
- **默认译本**：`/bible John 3:16` 会使用 `preferences/bible.md`（默认 `NET`）。
- 凡位于 `~/accordbible/data/bibles/` 或 `~/accordbible/data_custom/bibles/` 下的 `.bible` 文件均可自动识别。
- 点击 **Presets (`bolt`) → Bible** 会自动带入**当前圣经窗格的译本**。

### 即时直接查询（免调用 AI CLI）
`/bible`、`/commentary`、`/xrefs`、`/lexicon`、`/morphology`、`/interlinear`、`/original`、`/search`、`/summary`（`/chapter-summary`）、`/analysis`（`/book-analysis`）会直接运行本地 Python 查询脚本（远程模式则调用 `POST /api/workspaces/:ws/lookup`）。

### 完整 AI 代理技能（由 AI CLI 执行）
其余指令（包含 **`/testimony`**、**`/application`**、**`/update-agents`**、讲章／灵修等技能与所有自由提问）一律交由选定的 AI CLI 完整执行 `SKILL.md` 工作流程。

---

## 执行面板、智能链接与文件浏览器（`Saved studies`）

- 流式传输时提供三个可收起面板：**Thinking Monologue**、**Tool Execution**、**System Log**。
- 点击经文链接可跳转圣经窗格；点击文件链接（即使显示文字含经文出处）会在内置阅读器／编辑器打开。
- **Saved studies**：按最新修改时间排序，支持 **Filter files…**、整行点击展开文件夹／打开文件、新建主题笔记、重命名、删除、导出，以及远程模式下的 **Remote / Local** 切换；修改 `agentic-workspace/notes/` 会自动重建索引并触发 Google Drive 同步。
- **更新技能**：执行 `/update-agents` 可从 `accordbible-agentic-workspace.zip` 更新技能并完整保留 `studies/`、`notes/`、`images/`、`export/`、`bibles/` 与 `preferences/`。

---

## 快捷键与开发者参考

- `Ctrl + S` / `Cmd + S`：编辑模式保存笔记，或对话模式发送消息。
- `Ctrl + Enter` / `Cmd + Enter`：发送消息。

| 项目 | 实现位置 |
|---|---|
| **界面组件** | `frontend/src/components/ai/AiChatView.vue`、`AgentFileTreeNode.vue`、`SettingsDialog.vue` |
| **选区追踪** | `selectionForSearchWithArea()`（`frontend/src/composables/useBibleEvents.ts`）返回 `{ text, area, bcv }` |
| **直接查询路由** | `internal/ai/retriever.go`（已排除 `/testimony`、`/application` 等代理技能） |
| **远程代理客户端** | `remote_agent.go`（`/lookup`、`/chat/stream`、`/chat/cancel`、`/chat/clear`、`/events` WebSocket） |
| **工作区文件 API** | `workspace_files.go`（含 `mirrorPreferenceFile` 与 `isNotesWorkspacePath` 同步保护） |

👉 **远程服务器架设指南：** [Remote Agent Server Setup](remote_agent_server.md)
