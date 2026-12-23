# Collections: Promises & Parallels

**Promises** and **Parallels** share a unified **Collection** tool (`CollectionTool.vue`) that lets you browse curated biblical topics, read structured **Outline** views, visualize verse distribution charts, compare synoptic/parallel passages with **word-diff highlighting**, and export full collections as `.txt`, `.docx`, or `.xlsx`.

---

## User Guide (Step-by-Step)

1. **Open Promises or Parallels**:
   - Select **Promises** or **Parallels** from the **Left Drawer → Search & Reference**, or click a related link from **Indexes**.
2. **Switch Between `Topics` and `Outline` Views**:
   - Use the **Topics / Outline** toggle in the top-left corner:
     - **Topics**: Browse the searchable sidebar list of topics (`Show/Hide entries` button collapses the sidebar for wider reading).
     - **Outline**: Expand structured chapter outlines lazily loaded on demand.
3. **Search & Filter**:
   - Type a keyword in the top search bar and press **Enter** (or click **Search**). Supports fuzzy/similar-article fallback (displays **Similar articles** when triggered).
   - Use **Filter verses** to narrow displayed verses within the active topic.
   - Click **Distribution** (`bar_chart` icon) to inspect how verses are spread across biblical books — click any bar to filter by that book, or **Reset Filter** to clear. Export the chart as a **`.png`** image with the **image** icon.
4. **Compare Parallel Passages (Parallels Mode)**:
   - When viewing multiple verses in **Parallels**, toggle:
     - **Highlight Differences**: Turns on word-level diff highlighting to spot verbal variations across Gospel or OT/NT parallels.
     - **Side by Side**: Switches to a multi-column synoptic grid (`bm-synoptic-grid`).
5. **Verse Actions**:
   - Click any verse reference chip to: **Open in Bible**, **Open here**, **Open in next tab**, **Open in new tab**, **Compare Translations**, or **Quote in Agents**.
6. **Copy & Export**:
   - **Copy**: Copies currently visible verses.
   - **Export** menu: Choose **Displayed verses** or **All matches** in **`.txt`**, **`.docx`**, or **`.xlsx`**.

---

## Developer Reference

### Key Files
- `frontend/src/components/tools/CollectionTool.vue` — Shared UI for both `Promises` and `Parallels` tabs, outline accordion, distribution chart, synoptic grid & diff toggles, export menu

### RPC Methods (`callGo<T>(...)`)
- `ListCollectionTopics(table, '')` → returns `Topic[]` (`{ key, topic }`)
- `GetCollectionList(table, typed)` → returns `{ entries, similar? }` for keyword/similarity search
- `GetCollectionVerses(table, key, bible)` → returns `{ topic, verses, limit_reached?, book_counts?, chapter_counts? }`
- `GetCollectionVersesAll(table, key, bible)` → fetches all verses (used by **Export → All matches**)
- `GetOutlineChapters(kind)` / `GetOutlineChapter(kind, id)` → lazy-loaded outline HTML
- `ExportTXT` / `ExportDOCX` / `ExportXLSX`

### Notes for Contributors
- `CollectionTool.vue` determines whether it is running as **Promises** or **Parallels** from `tab.title` (switching search placeholders, diff/side-by-side toggles, and outline kind cleanly without duplicating the component).
