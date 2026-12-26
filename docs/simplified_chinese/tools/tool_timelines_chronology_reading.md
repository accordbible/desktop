# 时间轴、时序、读经计划与参考书

全面探索 **66 卷圣经** 的历史时间轴、具学术锚点与替代年代的 **圣经时序**、**365 天读经计划**，以及离线参考书库。

---

## 圣经时间轴（`TimelinesTool.vue`）

**圣经时间轴** 通过顶端切换提供两种模式：

1. **书卷时间轴（Book Timeline，默认，支持同步）**：
   - 完整涵盖 **66 卷正典书卷**，提供 **英文（`EN`）**、**繁体中文（`繁`）** 与 **简体中文（`简`）**，自动跟随界面语言亦可随时切换。
   - **即时圣经同步**：开启 **同步（Sync）** 时，在圣经窗格切换书卷会自动切换对应的书卷时间轴（例如打开《使徒行传》即跳至 `44 — 使徒行传`）。
   - **导航**：支持可搜索的 66 卷书下拉菜单、**上一卷／下一卷**箭头与 **打开书卷** 按钮。
   - **三种视图模式**：
     - **表格（Table）**：元数据卡（正典顺序、年代范围、写作年代、主要锚点、整体可信度）、概述、可筛选的事件行（含可信度徽章 `High`/`Medium`/`Low`/`Debated` 与可点击经文标签），以及可展开的**其他纪年观点与学术争议**与**交叉参考**（支持一键跳转相关书卷时间轴）。
     - **信息图表（Infographic）**：高分辨率本地化 PNG 图表（支持 `Fit` 或 `50%`–`250%` 缩放）。
     - **分割（Split）**：上方显示信息图表，下方显示交互式时间表。
   - **导出**：将信息图表存为 **`.png`**，或导出书卷时间轴为 **`.txt`**、**`.docx`**、**`.xlsx`**。
2. **时期总览（Era Overviews，经典）**：
   - 保留全部 **25 张经典时期 PNG 图表**（`~/accordbible/data/books/Timelines/0.png`–`24.png`），支持 **适应窗口／实际大小** 与 **`.png`** 导出。

---

## 圣经时序（`ChronologyTool.vue`）

- 收录 **138 条学术级事件**（83 条希伯来圣经／七十士译本＋55 条新约），**英文、繁体中文、简体中文** 1:1 完整对应。
- **多维筛选**：
  - 即时搜索年代、时期、事件、出处、替代年代、锚点证据与分析。
  - **范围（Scope）**：`All` | `OT` | `LXX` *（12 条七十士译本专属条目）* | `NT`。
  - **时期（Era）**：按历史时期筛选。
  - **可信度（Confidence）**：`High` | `Medium` | `Low` | `Debated`。
  - **筛选当前圣经书卷**（`menu_book` 按钮）：仅显示与当前阅读书卷相关的事件。
- **展开详情与可点击经文**：点击事件卡即可展开 **替代年代**、**锚点证据** 与 **学术分析**；点击经文标签即在圣经窗格打开。
- **导出**：支持复制与 **`.txt`**、**`.docx`**、**`.xlsx`**（含全部字段）。

---

## 365 天读经计划（`ReadingPlan`） & 参考书库（`Books`）

- **365 天读经计划**：涵盖全本圣经的每日读经进度追踪，点击即可跳转至圣经窗格。
- **离线参考书库**：阅读 `~/accordbible/data/books/` 与 `data_custom/books/` 内的 `.book` SQLite 书籍，支持内嵌图片与经文点击。

---

## 开发者参考

- **数据文件**：`~/accordbible/data/chronology.sqlite`（由 `scripts/build_chronology_sqlite.py` 自 `accordbible/bible-chronology` 编译）与 `~/accordbible/data/timelines/books/{en,tc,sc}/*.png`。
- **后端**：`internal/db/chronology.go` 与 `app.go`（`GetChronologyMeta`、`GetChronologyEvents`、`ListBookTimelines`、`GetBookTimeline`）。
- **前端**：`ChronologyTool.vue`、`TimelinesTool.vue` 与 `appStore.ts`（`syncable` 包含 `'Timelines'` 与 `'Chronology'`）。
