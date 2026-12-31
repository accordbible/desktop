# Collections: Harmony, Parallels & Promises

AccordBible separates synoptic study into **three dedicated features** powered by the consolidated `~/accordbible/data/collections.sqlite` database (replacing the legacy `collections3.sqlite`):

- **Harmony (`Harmony`)** — Dedicated chronological **Pericope & Synopsis Matrix** (`HarmonyTool.vue`).
- **Parallels (`Parallels`)** — Clean stream-column comparison view + **104 NT Quotations of the OT** (`CollectionTool.vue`).
- **Promises (`Promises`)** — Curated devotional list organized by theme (`CollectionTool.vue`).
- **Bible Lists (`BibleLists`)** — Dedicated 7-tab explorer (`BibleListsTool.vue`) for **Prayers (45)**, **Miracles (60)**, **Parables (42)**, **Messianic Prophecies (44)**, **Divine Names (46)**, **Covenants & Feasts (36)**, and **Direct Speech (5,722 spans, "Who Speaks to Whom")**.

---

## User Guide (Step-by-Step)

1. **Open Harmony, Parallels, or Promises**:
   - Select **Harmony**, **Parallels**, or **Promises** from the **Left Drawer → Search & Reference**, the **Tool Tab `+` menu**, or a linked entry in **Indexes**.
2. **Harmony (`HarmonyTool.vue`)**:
   - Switch between **Pericope** view (chronological event list with participating books/passages) and **Synopsis Matrix** view (side-by-side passage comparison across parallel accounts).
   - Filter by keyword, era, or book; click any passage chip to open it in the Bible Area.
3. **Parallels, NT Quotations & Promises (`CollectionTool.vue`)**:
   - In **Parallels**, use the **`Parallels | NT Quotations`** segmented toggle in the top toolbar:
     - **Parallels**: Browse structural parallels by category/type, toggle **Highlight Differences** for word-level diff highlighting, or view **Side by Side**.
     - **NT Quotations**: Browse all **104 curated NT Quotations of the OT** aligned across **New Testament (ABT)**, **OT Masoretic (MT)**, and **OT Septuagint (LXX)** in EN/TC/SC. Filter by **Source Alignment** (`LXX`, `MT+LXX`, `MT`, `Paraphrase/Composite`) or **Category**, read the scholarly textual note, and click **Compare MT vs. LXX** to open the OT chapter side-by-side. Supports **bidirectional Passage-Sync** (reading either the NT verse or the quoted OT verse jumps directly to the quotation).
   - Click **Distribution** (`bar_chart` icon) to inspect how verses are spread across biblical books — click any bar to filter by that book.
4. **Verse Actions**:
   - Click any verse reference chip to **Open in Bible**, **Open here**, **Open in next tab**, **Open in new tab**, **Compare Translations**, or **Quote in Agents**.
5. **Copy & Export**:
   - Copy/share features check for an optional **`VersesPlain`** table first and fall back to `Verses` only if absent.
   - **Export** menu: Export **Displayed verses** or **All matches** in **`.txt`**, **`.docx`**, or **`.xlsx`**.

---

## Developer Reference

### Key Files
- `scripts/build_collections_sqlite.py` — Generates `~/accordbible/data/collections.sqlite` from source TSV datasets (`accord-bible-parallels`, `accord-bible-promises`, `01_mt_lxx_nt_alignment/nt_ot_quotations.tsv`, `02_direct_speech/direct_speech.tsv` with import-time speaker/addressee normalization and `abe_id` linking, and `03_biblical_taxonomies/*.tsv`).
- `internal/db/collections.go`, `internal/db/nt_quotations.go`, & `internal/db/taxonomies.go` — Go query layers for Harmony, Parallels, Promises, NT Quotations of the OT, Bible Lists, and Direct Speech (tested by `collections_test.go`, `nt_quotations_test.go`, and `taxonomies_test.go`).
- `frontend/src/components/tools/BibleListsTool.vue` — Dedicated 7-tab UI for Curated Biblical Taxonomies & Direct Speech.
- `frontend/src/components/tools/HarmonyTool.vue` — Dedicated Pericope & Synopsis Matrix UI.
- `frontend/src/components/tools/CollectionTool.vue` — Stream-column Parallels & devotional Promises UI.
- `internal/api/query_engine.go` — Dispatches `harmony:::`, `parallel:::`, and `promise:::` queries.
