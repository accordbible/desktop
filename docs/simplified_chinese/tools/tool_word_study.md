# 原文字词研经（Word Study）

**原文字词研经（Word Study）**提供即时、三语（**English**、**繁體中文**、**简体中文**）的希伯来文与希腊文原文字根分析，由 `morphology.sqlite`、`morphologyLXX.sqlite` 与 `mapping_BHSA_LXX.sqlite` 驱动。

---

## 对研经的帮助

- **掌握完整语意范围**：不只依赖单一译本的措辞，而是以英文、繁体中文或简体中文检视该原文字根在整本圣经中的译词分布（`Interlinear` → `Gloss`）。
- **连接旧约与新约（MT ↔ LXX）**：即时查看七十士译本（LXX）常用哪些希腊文字词翻译某个希伯来文字根，或某个新约希腊文字词对应哪些旧约希伯来文原词，点击即可直接跳转研读。
- **洞察书卷与作者重点**：一目了然各书卷的出现频率（如“恩典”在罗马书、以弗所书的分布），点击书卷条即可展开该卷经文。

---

## 开启方式

你可以从 AccordBible 的多个位置开启 **Word Study**：

1. **单词提示框（Word Tooltips）**：鼠标悬停或点击圣经中的原文／标记字词，点击 `ABHL`／`ABGL` 词典链接前的 **Word Study**（主词与七十士译本／希伯来文对应词行均支持）。
2. **左侧菜单（Left Drawer）**：在“搜索”区块点选 **Word Study**（位于 **Lexicons** 上方）。
3. **选取工具栏（Selection Bar）**：在圣经或工具窗口中选中任何**英文**、**中文**、**希伯来文**或**希腊文**字词 → 点击“搜索工具”→ **Word Study**。
4. **词典工具栏（Lexicons）**：浏览 `ABHL`、`ABGL`、`H` 或 `G` 词典条目时，点击工具栏上的 **Word Study**（`insights`）图标即可双向切换。
5. **形态学分析与单词查询**：点击 **Morphology** 卡片或 **Word Lookup** 弹窗中的 **Word Study** 按钮。
6. **快速搜索与多工具工作区**：在快速搜索输入 `wordstudy:::ABHL7767`（或 `wordstudy:::恩典`），或在 **Multi-Tool Workspace** 中加入 Word Study 面板。

---

## 核心功能

### 1. 多语言搜索与候选字根切换
- 支持以**词典编号**（`ABHL7767`、`ABGL7753`、`H2617`、`G26`）、**希伯来文／希腊文原文**（`שׁוב`、`καταντάω`），或**英文／中文词汇**（`grace`、`return`、`恩典`、`回到`）直接搜索。
- 输入英文或中文词汇时，系统会自动载入最相关的原文字根，并在上方显示 **Matches** 候选标签栏（最多 10 个相关希伯来文／希腊文字根与出现次数），方便一键切换比较。

### 2. 三语切换（`EN | 繁 | 简`）
- 默认跟随界面语言，并可随时通过工具栏上的 **`EN | 繁 | 简`** 按钮即时切换。
- **译词分布（Translation Breakdown）**采用精准字根译法回退顺序：
  - **EN**：`Interlinear` → `Gloss`
  - **繁**：`Interlinear_TC` → `Gloss_TC`
  - **简**：`Interlinear_SC` → `Gloss_SC`
- 希伯来文与希腊文标题均同时显示英文与中文释义，**MT ↔ LXX 对应词**亦会自动切换为对应语言释义。

### 3. 标题操作与统计标签
- **发音**：点击原文字根旁的喇叭图标播放离线希伯来文／希腊文发音。
- **快捷按钮**：
  - **Forms**：打开 `Forms.lexicon`（LXX 专属希腊文字词打开 `FormsLXX.lexicon`）。
  - **Books**：打开 `Books.lexicon`（LXX 专属希腊文字词打开 `BooksLXX.lexicon`）。
  - **Lexicon**：在 **Lexicons** 中打开完整词典条目（`ABHL`／`ABGL`／设置词典）。
  - **All Occurrences**：搜索该原文字根的所有出现经文。
- **可点击统计标签**：点击 **MT**、**NT** 或 **LXX** 次数标签即可直接搜索对应经文（点击 **LXX** 会以已安装的七十士译本如 `ABT-LXX` 或 `LXX` 进行搜索，且仅统计 `Source = 'main'` 避免重复计数）。

### 4. 交互下钻、AI 与导出
- **MT ↔ LXX 对应词**：点击任一对应词标签，立即打开该对应希伯来文／希腊文字根的 Word Study。
- **书卷分布（Book Distribution）**：点击任一书卷条，列出该书卷中所有出现经文。
- **形态分布（Morphological Forms）**：点击任一语法形态行（如 `verb, hif‘il, wayyiqtol...`），直接执行该精确形态的经文搜索。
- **Ask Chat / Quote in Agents**：一键将结构化字词研经摘要送至 **Chat** 或 **Agents** 深入探讨。
- **导出**：支持导出为 **`.txt`** 或 **`.docx`**。
