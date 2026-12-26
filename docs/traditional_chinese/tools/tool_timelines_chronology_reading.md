# 時間軸、時序、讀經計畫與參考書

全面探索 **66 卷聖經** 的歷史時間軸、具學術錨點與替代年代的 **聖經時序**、**365 天讀經計畫**，以及離線參考書庫。

---

## 聖經時間軸（`TimelinesTool.vue`）

**聖經時間軸** 透過頂端切換提供兩種模式：

1. **書卷時間軸（Book Timeline，預設，支援同步）**：
   - 完整涵蓋 **66 卷正典書卷**，提供 **英文（`EN`）**、**繁體中文（`繁`）** 與 **簡體中文（`简`）**，自動跟隨介面語言亦可隨時切換。
   - **即時聖經同步**：開啟 **同步（Sync）** 時，在聖經窗格切換書卷會自動切換對應的書卷時間軸（例如開啟《使徒行傳》即跳至 `44 — 使徒行傳`）。
   - **導覽**：支援可搜尋的 66 卷書下拉選單、**上一卷／下一卷**箭頭與 **開啟書卷** 按鈕。
   - **三種檢視模式**：
     - **表格（Table）**：中繼資料卡（正典順序、年代範圍、寫作年代、主要錨點、整體可信度）、概述、可篩選的事件列（含可信度徽章 `High`/`Medium`/`Low`/`Debated` 與可點擊經文標籤），以及可展開的**其他紀年觀點與學術爭議**與**交叉參考**（支援一鍵跳轉相關書卷時間軸）。
     - **資訊圖表（Infographic）**：高解析度本地化 PNG 圖表（支援 `Fit` 或 `50%`–`250%` 縮放）。
     - **分割（Split）**：上方顯示資訊圖表，下方顯示互動式時間表。
   - **匯出**：將資訊圖表存為 **`.png`**，或匯出書卷時間軸為 **`.txt`**、**`.docx`**、**`.xlsx`**。
2. **時期總覽（Era Overviews，經典）**：
   - 保留全部 **25 張經典時期 PNG 圖表**（`~/accordbible/data/books/Timelines/0.png`–`24.png`），支援 **符合視窗／實際大小** 與 **`.png`** 匯出。

---

## 聖經時序（`ChronologyTool.vue`）

- 收錄 **138 條學術級事件**（83 條希伯來聖經／七十士譯本＋55 條新約），**英文、繁體中文、簡體中文** 1:1 完整對應。
- **多維篩選**：
  - 即時搜尋年代、時期、事件、出處、替代年代、錨點證據與分析。
  - **範圍（Scope）**：`All` | `OT` | `LXX` *（12 條七十士譯本專屬條目）* | `NT`。
  - **時期（Era）**：依歷史時期篩選。
  - **可信度（Confidence）**：`High` | `Medium` | `Low` | `Debated`。
  - **篩選目前聖經書卷**（`menu_book` 按鈕）：僅顯示與目前閱讀書卷相關的事件。
- **展開詳情與可點擊經文**：點擊事件卡即可展開 **替代年代**、**錨點證據** 與 **學術分析**；點擊經文標籤即在聖經窗格開啟。
- **匯出**：支援複製與 **`.txt`**、**`.docx`**、**`.xlsx`**（含全部欄位）。

---

## 365 天讀經計畫（`ReadingPlan`） & 參考書庫（`Books`）

- **365 天讀經計畫**：涵蓋全本聖經的每日讀經進度追蹤，點擊即可跳轉至聖經窗格。
- **離線參考書庫**：閱讀 `~/accordbible/data/books/` 與 `data_custom/books/` 內的 `.book` SQLite 書籍，支援內嵌圖片與經文點擊。

---

## 開發者參考

- **資料檔案**：`~/accordbible/data/chronology.sqlite`（由 `scripts/build_chronology_sqlite.py` 自 `accordbible/bible-chronology` 編譯）與 `~/accordbible/data/timelines/books/{en,tc,sc}/*.png`。
- **後端**：`internal/db/chronology.go` 與 `app.go`（`GetChronologyMeta`、`GetChronologyEvents`、`ListBookTimelines`、`GetBookTimeline`）。
- **前端**：`ChronologyTool.vue`、`TimelinesTool.vue` 與 `appStore.ts`（`syncable` 包含 `'Timelines'` 與 `'Chronology'`）。
