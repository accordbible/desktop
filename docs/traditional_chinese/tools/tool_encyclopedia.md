# 同心聖經百科全書（Accord Bible Encyclopedia，ABE）

**同心聖經百科全書**（`EncyclopediaTool.vue`）將舊版五個分散的參考工具（`Topics`、`Characters`、`Locations`、`Dictionaries` 與舊 `Encyclopedias`）整合為單一多語言現代研經百科（**16,911 篇**全新撰寫的英／繁／簡條目）與 **60 個精選主題研經（`04_topical_index`）**，全數由單一整合索引庫 `~/accordbible/data/encyclopedia/abe_index.sqlite` 驅動。

---

## 使用者指南

### 1. 三種瀏覽模式（`瀏覽 | 經文 | 主題`）
- **瀏覽（`Browse`）**：依英文、繁體中文、簡體中文、舊譯別名、`ABHL`／`ABGL` 編號（`ABHL1812`、`ABGL2424`）、Strong's 編號（`H430`、`G2424`）或條目 ID（`ABE08586`、`BP994`、`BL636`）即時搜尋 16,911 篇條目；支援分類篩選與 **Flagship（旗艦條目，1,280 篇）** 切換。
- **經文（`Passage`）**：隨目前聖經閱讀章節自動同步，列出該章出現的**人物**、**地點**與**主題與神學**條目；若該章包含精選主題經文，頂部亦會自動顯示**精選主題**快捷標籤。
- **主題（`Topics`）**：探索 **6 大領域、60 個現代研經主題**（神學與教義、福音與救恩、靈命塑造與敬拜、品格／公義與倫理、人生處境與牧養關懷、教會群體／家庭與宣教）：
  - 顯示三語主題摘要與可點擊的**相關主題**標籤（180 組主題交叉連結）。
  - 列出 **10 節精選關鍵經文**（依您目前使用的聖經譯本顯示，點擊經文編號直接跳轉）。
  - 若該經節對應**資訊圖表（Infographics）**或**聖經地圖冊（Atlas）**，直接顯示一鍵圖示按鈕跳轉至該圖檔。

### 2. 即時語言切換與跨工具聯動
- **語言切換（`EN | 繁 | 简`）**：一鍵切換 `ABE.data`、`ABE-TC.data`、`ABE-SC.data`。
- **語境連結**：`ABHL`/`ABGL` 與 Strong's 標籤開啟 **Lexicons（ABHL / ABGL）**（支援滑鼠懸停詞典提示）、地理座標展開內嵌 **Leaflet 小地圖**、人物條目一鍵開啟 **人物關係圖（Relationships）**。
- **選取工具列**：於聖經區或工具區反白任意詞彙，點擊工具列上的**百科全書**圖示即可直接開啟查詢。

---

## 統一索引架構與開發者說明（`abe_index.sqlite`）

透過 `scripts/build_abe_index.py` 建立單一 `abe_index.sqlite`（約 40.7 MB，壓縮後約 10.5 MB），徹底淘汰舊版五個大型檔案（`dictionary.data.zip`、`encyclopedia.data.zip`、`exlb3.data.zip`、`indexes2.sqlite.zip`、`biblePeople.data.zip`）：

- **全面採用 `bible-names v7` 標準譯名**（EN / TC / OpenCC SC），同時保留舊譯名於 `aliases`（61,708 筆）確保搜尋相容。
- **整合地理與人物關係**：內建 `locations`（1,294 筆，驅動 Maps / Journey）、`people`（3,086 筆獨立人物，其中 3,072 筆有名人物 100% 對應 `abe_id`）、`people_occurrences`（45,069 筆）、`people_relationships`（12,099 筆，驅動 FamilyTool）與 `curated_topics` / `curated_topic_verses`（60 主題 / 600 經文）。
- **執行期經文連結解析**：`FetchABEArticle` 透過 `linkABEContent` 即時將內文經文引用轉為可點擊連結，避免資料庫膨脹。
- **未具名親屬佔位節點優化**：針對家譜中 14 個未具名親屬（如「耶西的妻子」），`FamilyTool.vue` 自動隱藏無條目的百科按鈕，`ScopeIndexTool.vue` 則改以開啟家譜關係圖。
