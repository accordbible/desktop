# 研经与参考资料搜索

AccordBible 将以往分散的参考搜索工具整合为单一多语言 **Accord Bible Encyclopedia（同心圣经百科，ABE）**，并搭配 **Harmony（福音书与历史书合参）**、**Parallels（平行经文）**、**Promises（圣经应许）**、**圣经人名（Names）**、**人物关系图（Relationships）**、**信息图表（Infographics）**、**圣经地图册（Atlas）**、**地图（Maps）**、**旅程（Journey）** 与 **原文词典（Lexicons，含 ABHL 与 ABGL）**。

> [!TIP]
> **选取文字即时搜索**：在圣经区或工具区反白文字，即会显示**选取工具栏**（顺序：`复制` → `搜索圣经` → `查询单词` → `百科全书` → `搜索工具` → `笔记` → `Agents` → `关闭`）。点击**百科全书**图标会直接在工具区打开 **Encyclopedia** 分页并搜索选取文字；**搜索工具**菜单会锚定在工具栏上方且不再重复列出百科全书，避免项目被遮挡。

---

## 同心圣经百科（`Encyclopedia`，ABE）

旧版各自独立的 `Topics`、`Characters`、`Locations`、`Dictionaries` 与旧 `Encyclopedias` 已整并为单一多语言 **Accord Bible Encyclopedia**（`EncyclopediaTool.vue`）：

- **统一多语言数据库**：存放于 `~/accordbible/data/encyclopedia/`（`ABE.data`、`ABE-TC.data`、`ABE-SC.data`），并由 `abe_index.sqlite` 建立索引。
- **三大结构化分类**（`ReferenceToolsView.vue` / `EncyclopediaTool.vue`）：
  1. **人物（People）**：圣经人物传记、相关经文与关系链接。
  2. **地点（Locations）**：城市、地区、山脉、河流与历史遗址。
  3. **主题与神学（Topics & Theology）**：整合主题、词典与神学条目，彻底消除旧版多模块重叠问题。
- **语言自动对应**：依当前界面语言（英文、繁体中文、简体中文）显示单一权威条目。

---

## 经文合辑：合参、平行经文与应许（`collections.sqlite`）

由全新整合数据库 `~/accordbible/data/collections.sqlite` 驱动（取代旧版 `collections3.sqlite`）：

- **Harmony（合参）**：专属的编年 **段落与对照矩阵（Pericope & Synopsis Matrix，`HarmonyTool.vue`）**。
- **Parallels（平行经文）**：双栏／多栏平行经文对照（支持 **差异高亮** 与 **并排显示**）。
- **Promises（应许）**：依主题与生活处境分类的灵修应许清单。

---

## 原文词典（`Lexicons`）

- 支持 Strong's 编号（`H430`、`G26`）、希伯来／希腊字根、**ABHL**／**ABGL** 条目编号（`ABHL1812` 等）与中英文释义搜索。
- 内置并支持 **ABHL**（默认希伯来文词典）、**ABGL**（默认希腊文词典）、**TBESH**、**TBESG**、**BDB**、**BDBE**、**BDAG**、**HALOT**、**CHALOT**、**LSJ**、**Forms**、**Books**、**FormsLXX**、**BooksLXX** 与自定义 `.lexicon`。
- 修复 HTML 标签内希伯来数字断行问题，所有内文词典链接（`abhlid`、`abglid`、`halotid`、`bdagid` 等）皆可直接点击打开。

---

## 视觉研经与地理工具

- **Infographics（信息图表）**：`infographics.sqlite` + `~/accordbible/data/infographics/{en,tc,sc}/`（350×3 PNG），支持依**完整涵盖经文范围**同步显示。
- **Atlas（圣经地图册）**：`atlas.sqlite` + `~/accordbible/data/atlas/{en,tc,sc}/`（164×3 高分辨率 4K PNG），支持经文范围同步与原生 CSS 清晰缩放。
- **Maps（地图）** 与 **Journey（旅程）**：互动式 OpenStreetMap 地图、距离测量、多站路线规划与 `.png` 导出（菜单顺序：**Infographics → Atlas → Maps → Journey**）。
