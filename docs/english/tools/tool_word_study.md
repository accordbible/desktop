# Word Study

The **Word Study** tool (`WordStudy`) delivers instant, trilingual (**English**, **繁體中文**, **简体中文**) lexical analytics for any Hebrew or Greek biblical lemma—backed by `morphology.sqlite`, `morphologyLXX.sqlite`, and `mapping_BHSA_LXX.sqlite`.

---

## How It Impacts Bible Study

- **See the Full Semantic Range**: Instead of relying on a single translation's wording, view how an original Hebrew or Greek lemma is rendered across the entire Bible (`Interlinear` → `Gloss` breakdown) in English, Traditional Chinese, or Simplified Chinese.
- **Bridge the Old & New Testaments (MT ↔ LXX)**: Instantly inspect which Septuagint (LXX) Greek words translate a Hebrew lemma—or which Masoretic Hebrew words lie behind a New Testament Greek term—and click any equivalent to jump directly into its Word Study.
- **Spot Authorial Emphasis**: See at a glance which Bible books concentrate heavily on a theological term (e.g., *grace* in Romans/Ephesians, *return* in Jeremiah/Ezekiel) and drill straight into those verses.

---

## How to Open It

You can launch **Word Study** from anywhere in AccordBible:

1. **Word Tooltips** — Hover/tap any original-language or tagged Bible word and click **Word Study** right before the `ABHL` / `ABGL` lexicon links (available for both the primary word and the Septuagint/Hebrew partner row).
2. **Left Drawer** — Under **Search**, click **Word Study** (right above **Lexicons**).
3. **Selection Bar** — Highlight any **English**, **Chinese**, **Hebrew**, or **Greek** word in a Bible or Tool pane → **Search Tools** → **Word Study**.
4. **Lexicons Toolbar** — While viewing any `ABHL`, `ABGL`, `H`, or `G` lexicon entry, click the **Word Study** (`insights`) icon button next to Search.
5. **Word Morphology & Word Lookup** — Click **Word Study** on any word card in **Morphology** or inside the **Word Lookup** popup.
6. **Quick Search & Multi-Tool** — Type `wordstudy:::ABHL7767` (or `wordstudy:::grace`) in Quick Search, or add **Word Study** as a pane in **Multi-Tool Workspace**.

---

## Key Features

### 1. Flexible Multilingual Search & Candidate Picker
- Search by **Lexical ID** (`ABHL7767`, `ABGL7753`, `H2617`, `G26`), **Hebrew/Greek script** (`שׁוב`, `καταντάω`), or **English / Chinese words** (`grace`, `return`, `恩典`, `回到`).
- When searching by an English or Chinese word, AccordBible automatically loads the top matching lemma and displays a **Matches** chip bar (up to 10 Hebrew/Greek roots with localized glosses and occurrence counts) so you can switch roots in one click.

### 2. Trilingual Display (`EN | 繁 | 简`)
- Defaults to your app UI language and includes an inline **`EN | 繁 | 简`** toggle in the toolbar.
- **Translation Breakdown** aggregates occurrences using clean lemma-level renderings in the fallback order:
  - **EN**: `Interlinear` → `Gloss`
  - **繁**: `Interlinear_TC` → `Gloss_TC`
  - **简**: `Interlinear_SC` → `Gloss_SC`
- Both Hebrew and Greek headers display English and Chinese glosses, and **MT ↔ LXX Equivalents** automatically localize to the selected language.

### 3. Header Actions & Occurrence Chips
- **Pronounce**: Click the speaker icon next to the lemma for offline Hebrew/Greek pronunciation.
- **Quick Action Buttons**:
  - **Forms** — Opens `Forms.lexicon` (or `FormsLXX.lexicon` for LXX-only Greek words).
  - **Books** — Opens `Books.lexicon` (or `BooksLXX.lexicon` for LXX-only Greek words).
  - **Lexicon** — Opens the full dictionary entry in **Lexicons** (`ABHL` / `ABGL` / configured lexicon).
  - **All Occurrences** — Opens a full Bible search for every occurrence of the lemma.
- **Clickable Count Chips**: Click **MT**, **NT**, or **LXX** to search occurrences directly (clicking **LXX** searches your installed Septuagint edition such as `ABT-LXX` or `LXX`, using `Source = 'main'` counts).

### 4. Interactive Drill-Downs, AI & Export
- **MT ↔ LXX Equivalents**: Click any equivalent chip to pivot directly to that Hebrew or Greek lemma's Word Study.
- **Book Distribution**: Click any book bar to view all occurrences of the lemma in that specific book.
- **Morphological Forms**: Click any grammatical parsing row (e.g., `verb, hif‘il, wayyiqtol...`) to run an exact morphology verse search for that form.
- **Ask Chat / Quote in Agents**: Send the structured Word Study summary straight to **Chat** or **Agents** with one click.
- **Export**: Download the full report as **`.txt`** or **`.docx`**.
