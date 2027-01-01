# 同心圣经百科全书（Accord Bible Encyclopedia，ABE）

**同心圣经百科全书**（`EncyclopediaTool.vue`）将旧版五个分散的参考工具（`Topics`、`Characters`、`Locations`、`Dictionaries` 与旧 `Encyclopedias`）整合为单一多语言现代研经百科（**16,911 篇**全新撰写的英／繁／简条目）与 **60 个精选主题研经（`04_topical_index`）**，全数由单一整合索引库 `~/accordbible/data/encyclopedia/abe_index.sqlite` 驱动。

---

## 用户指南

### 1. 三种浏览模式（`浏览 | 经文 | 主题`）
- **浏览（`Browse`）**：依英文、繁体中文、简体中文、旧译别名、`ABHL`／`ABGL` 编号（`ABHL1812`、`ABGL2424`）、Strong's 编号（`H430`、`G2424`）或条目 ID（`ABE08586`、`BP994`、`BL636`）即时搜索 16,911 篇条目；支持分类筛选与 **Flagship（旗舰条目，1,280 篇）** 切换。
- **经文（`Passage`）**：随当前圣经阅读章节自动同步，列出该章出现的**人物**、**地点**与**主题与神学**条目；若该章包含精选主题经文，顶部也会自动显示**精选主题**快捷标签。
- **主题（`Topics`）**：探索 **6 大领域、60 个现代研经主题**（神学与教义、福音与救恩、灵命塑造与敬拜、品格／公义与伦理、人生处境与牧养关怀、教会群体／家庭与宣教）：
  - 显示三语主题摘要与可点击的**相关主题**标签（180 组主题交叉链接）。
  - 列出 **10 节精选关键经文**（依您当前使用的圣经译本显示，点击经文编号直接跳转）。
  - 若该经节对应**信息图表（Infographics）**或**圣经地图册（Atlas）**，直接显示一键图标按钮跳转至该图档。

### 2. 即时语言切换与跨工具联动
- **语言切换（`EN | 繁 | 简`）**：一键切换 `ABE.data`、`ABE-TC.data`、`ABE-SC.data`。
- **语境链接**：`ABHL`/`ABGL` 与 Strong's 标签打开 **Lexicons（ABHL / ABGL）**（支持鼠标悬停词典提示）、地理坐标展开内嵌 **Leaflet 小地图**、人物条目一键打开 **人物关系图（Relationships）**。
- **选取工具栏**：在圣经区或工具区反白任意词汇，点击工具栏上的**百科全书**图标即可直接打开查询。

---

## 统一索引架构与开发者说明（`abe_index.sqlite`）

通过 `scripts/build_abe_index.py` 建立单一 `abe_index.sqlite`（约 40.7 MB，压缩后约 10.5 MB），彻底淘汰旧版五个大型文件（`dictionary.data.zip`、`encyclopedia.data.zip`、`exlb3.data.zip`、`indexes2.sqlite.zip`、`biblePeople.data.zip`）：

- **全面采用 `bible-names v7` 标准译名**（EN / TC / OpenCC SC），同时保留旧译名于 `aliases`（61,708 条）确保搜索兼容。
- **整合地理与人物关系**：内置 `locations`（1,294 条，驱动 Maps / Journey）、`people`（3,086 条独立人物，其中 3,072 条有名人物 100% 对应 `abe_id`）、`people_occurrences`（45,069 条）、`people_relationships`（12,099 条，驱动 FamilyTool）与 `curated_topics` / `curated_topic_verses`（60 主题 / 600 经文）。
- **运行期经文链接解析**：`FetchABEArticle` 通过 `linkABEContent` 即时将内文经文引用转为可点击链接，避免数据库膨胀。
- **未具名亲属占位节点优化**：针对家谱中 14 个未具名亲属（如「耶西的妻子」），`FamilyTool.vue` 自动隐藏无条目的百科按钮，`ScopeIndexTool.vue` 则改为打开家谱关系图。
