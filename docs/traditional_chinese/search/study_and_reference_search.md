# 研經與參考資料搜尋

AccordBible 將以往分散的參考搜尋工具整合為單一多語言 **Accord Bible Encyclopedia（同心聖經百科，ABE）**，並搭配 **Harmony（福音書與歷史書合參）**、**Parallels（平行經文）**、**Promises（聖經應許）**、**聖經人名（Names）**、**人物關係圖（Relationships）**、**資訊圖表（Infographics）**、**聖經地圖冊（Atlas）**、**地圖（Maps）**、**旅程（Journey）** 與 **原文詞典（Lexicons，含 ABHL 與 ABGL）**。

> [!TIP]
> **選取文字即時搜尋**：在聖經區或工具區反白文字，即會顯示**選取工具列**（順序：`複製` → `搜尋聖經` → `查詢單字` → `百科全書` → `搜尋工具` → `筆記` → `Agents` → `關閉`）。點擊**百科全書**圖示會直接在工具區開啟 **Encyclopedia** 分頁並搜尋選取文字；**搜尋工具**選單會錨定在工具列上方且不再重複列出百科全書，避免項目被遮擋。

---

## 同心聖經百科（`Encyclopedia`，ABE）

舊版各自獨立的 `Topics`、`Characters`、`Locations`、`Dictionaries` 與舊 `Encyclopedias` 已整併為單一多語言 **Accord Bible Encyclopedia**（`EncyclopediaTool.vue`）：

- **統一多語言資料庫**：存放於 `~/accordbible/data/encyclopedia/`（`ABE.data`、`ABE-TC.data`、`ABE-SC.data`），並由 `abe_index.sqlite` 建立索引。
- **三大結構化分類**（`ReferenceToolsView.vue` / `EncyclopediaTool.vue`）：
  1. **人物（People）**：聖經人物傳記、相關經文與關係連結。
  2. **地點（Locations）**：城市、地區、山脈、河流與歷史遺址。
  3. **主題與神學（Topics & Theology）**：整合主題、詞典與神學條目，徹底消除舊版多模組重疊問題。
- **語言自動對應**：依目前介面語言（英文、繁體中文、簡體中文）顯示單一權威條目。

---

## 經文合輯：合參、平行經文與應許（`collections.sqlite`）

由全新整合資料庫 `~/accordbible/data/collections.sqlite` 驅動（取代舊版 `collections3.sqlite`）：

- **Harmony（合參）**：專屬的編年 **段落與對照矩陣（Pericope & Synopsis Matrix，`HarmonyTool.vue`）**。
- **Parallels（平行經文）**：雙欄／多欄平行經文對照（支援 **差異高亮** 與 **並排顯示**）。
- **Promises（應許）**：依主題與生活處境分類的靈修應許清單。

---

## 原文詞典（`Lexicons`）

- 支援 Strong's 編號（`H430`、`G26`）、希伯來／希臘字根、**ABHL**／**ABGL** 條目編號（`ABHL1812` 等）與中英文釋義搜尋。
- 內建並支援 **ABHL**（預設希伯來文詞典）、**ABGL**（預設希臘文詞典）、**TBESH**、**TBESG**、**BDB**、**BDBE**、**BDAG**、**HALOT**、**CHALOT**、**LSJ**、**Forms**、**Books**、**FormsLXX**、**BooksLXX** 與自訂 `.lexicon`。
- 修復 HTML 標籤內希伯來數字斷行問題，所有內文詞典連結（`abhlid`、`abglid`、`halotid`、`bdagid` 等）皆可直接點擊開啟。

---

## 視覺研經與地理工具

- **Infographics（資訊圖表）**：`infographics.sqlite` + `~/accordbible/data/infographics/{en,tc,sc}/`（350×3 PNG），支援依**完整涵蓋經文範圍**同步顯示。
- **Atlas（聖經地圖冊）**：`atlas.sqlite` + `~/accordbible/data/atlas/{en,tc,sc}/`（164×3 高解析度 4K PNG），支援經文範圍同步與原生 CSS 清晰縮放。
- **Maps（地圖）** 與 **Journey（旅程）**：互動式 OpenStreetMap 地圖、距離量測、多站路線規劃與 `.png` 匯出（選單順序：**Infographics → Atlas → Maps → Journey**）。
