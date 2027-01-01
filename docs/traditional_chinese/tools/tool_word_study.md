# 原文字詞研經（Word Study）

**原文字詞研經（Word Study）**提供即時、三語（**English**、**繁體中文**、**简体中文**）的希伯來文與希臘文原文字根分析，由 `morphology.sqlite`、`morphologyLXX.sqlite` 與 `mapping_BHSA_LXX.sqlite` 驅動。

---

## 對研經的幫助

- **掌握完整語意範圍**：不只依賴單一譯本的措辭，而是以英文、繁體中文或簡體中文檢視該原文字根在整本聖經中的譯詞分佈（`Interlinear` → `Gloss`）。
- **連結舊約與新約（MT ↔ LXX）**：即時查看七十士譯本（LXX）常用哪些希臘文字詞翻譯某個希伯來文字根，或某個新約希臘文字詞對應哪些舊約希伯來文原詞，點擊即可直接跳轉研讀。
- **洞察書卷與作者重點**：一目了然各書卷的出現頻率（如「恩典」在羅馬書、以弗所書的分佈），點擊書卷條即可展開該卷經文。

---

## 開啟方式

你可以從 AccordBible 的多個位置開啟 **Word Study**：

1. **單詞提示框（Word Tooltips）**：滑鼠懸停或點擊聖經中的原文／標記字詞，點擊 `ABHL`／`ABGL` 詞典連結前的 **Word Study**（主詞與七十士譯本／希伯來文對應詞列皆支援）。
2. **左側選單（Left Drawer）**：在「搜索」區塊點選 **Word Study**（位於 **Lexicons** 上方）。
3. **選取工具列（Selection Bar）**：在聖經或工具視窗中反白任何**英文**、**中文**、**希伯來文**或**希臘文**字詞 → 點擊「搜索工具」→ **Word Study**。
4. **詞典工具列（Lexicons）**：瀏覽 `ABHL`、`ABGL`、`H` 或 `G` 詞典條目時，點擊工具列上的 **Word Study**（`insights`）圖示即可雙向切換。
5. **形態學分析與單詞查詢**：點擊 **Morphology** 卡片或 **Word Lookup** 彈窗中的 **Word Study** 按鈕。
6. **快速搜索與多工具工作區**：於快速搜索輸入 `wordstudy:::ABHL7767`（或 `wordstudy:::恩典`），或在 **Multi-Tool Workspace** 中加入 Word Study 面板。

---

## 核心功能

### 1. 多語言搜索與候選字根切換
- 支援以**詞典編號**（`ABHL7767`、`ABGL7753`、`H2617`、`G26`）、**希伯來文／希臘文原文**（`שׁוב`、`καταντάω`），或**英文／中文詞彙**（`grace`、`return`、`恩典`、`回到`）直接搜索。
- 輸入英文或中文詞彙時，系統會自動載入最相關的原文字根，並在上方顯示 **Matches** 候選標籤列（最多 10 個相關希伯來文／希臘文字根與出現次數），方便一鍵切換比較。

### 2. 三語切換（`EN | 繁 | 简`）
- 預設跟隨介面語言，並可隨時透過工具列上的 **`EN | 繁 | 简`** 按鈕即時切換。
- **譯詞分佈（Translation Breakdown）**採用精準字根譯法回退順序：
  - **EN**：`Interlinear` → `Gloss`
  - **繁**：`Interlinear_TC` → `Gloss_TC`
  - **简**：`Interlinear_SC` → `Gloss_SC`
- 希伯來文與希臘文標題皆同時顯示英文與中文釋義，**MT ↔ LXX 對應詞**亦會自動切換為對應語言釋義。

### 3. 標題操作與統計標籤
- **發音**：點擊原文字根旁的喇叭圖示播放離線希伯來文／希臘文發音。
- **快捷按鈕**：
  - **Forms**：開啟 `Forms.lexicon`（LXX 專屬希臘文字詞開啟 `FormsLXX.lexicon`）。
  - **Books**：開啟 `Books.lexicon`（LXX 專屬希臘文字詞開啟 `BooksLXX.lexicon`）。
  - **Lexicon**：於 **Lexicons** 中開啟完整詞典條目（`ABHL`／`ABGL`／設定詞典）。
  - **All Occurrences**：搜索該原文字根的所有出現經文。
- **可點擊統計標籤**：點擊 **MT**、**NT** 或 **LXX** 次數標籤即可直接搜索對應經文（點擊 **LXX** 會以已安裝的七十士譯本如 `ABT-LXX` 或 `LXX` 進行搜索，且僅計算 `Source = 'main'` 避免重複統計）。

### 4. 互動下鑽、AI 與匯出
- **MT ↔ LXX 對應詞**：點擊任一對應詞標籤，立即開啟該對應希伯來文／希臘文字根的 Word Study。
- **書卷分佈（Book Distribution）**：點擊任一書卷條，列出該書卷中所有出現經文。
- **形態分佈（Morphological Forms）**：點擊任一語法形態列（如 `verb, hif‘il, wayyiqtol...`），直接執行該精確形態的經文搜索。
- **Ask Chat / Quote in Agents**：一鍵將結構化字詞研經摘要送至 **Chat** 或 **Agents** 深入探討。
- **匯出**：支援匯出為 **`.txt`** 或 **`.docx`**。
