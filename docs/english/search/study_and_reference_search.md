# Study & Reference Search

AccordBible streamlines discovery into a unified **Accord Bible Encyclopedia (ABE)** alongside specialized tools for **Harmony**, **Parallels**, **Promises**, **Bible Names**, **Relationships**, **Infographics**, **Atlas**, **Maps**, **Journey**, and **Lexicons** (including **ABHL** and **ABGL**).

> [!TIP]
> **Search with Selected Text**: Highlight text in the Bible Area or Tool Area to open the **Selection Action Bar** (`Copy` → `Search Bible` → `Lookup` → `Encyclopedia` → `Search Tools` → `Note` → `Agents` → `Close`). Clicking the **Encyclopedia** button opens the unified **Encyclopedia** tab in the Tool Area directly for your selected text. The **Search Tools** menu is anchored above the bar (and does not repeat Encyclopedia) so every item stays visible.

---

## Accord Bible Encyclopedia (`Encyclopedia`)

The legacy separate `Topics`, `Characters`, `Locations`, `Dictionaries`, and old `Encyclopedias` tools have been consolidated into a single multilingual **Accord Bible Encyclopedia** (`EncyclopediaTool.vue`):

- **Unified Multilingual Data**: Stored in `~/accordbible/data/encyclopedia/` (`ABE.data`, `ABE-TC.data`, `ABE-SC.data`) indexed by `abe_index.sqlite`.
- **Three Structured Sections** (in `ReferenceToolsView.vue` / `EncyclopediaTool.vue`):
  1. **People** — Biographical profiles with cross-linked verses and relationships.
  2. **Locations** — Cities, regions, mountains, rivers, and historical sites.
  3. **Topics & Theology** — Consolidated topical, dictionary, and theological articles without duplicate entries across overlapping legacy modules.
- **No Overlapping Results**: One authoritative entry per topic in English, Traditional Chinese, or Simplified Chinese matching your active UI language.

---

## Collections: Harmony, Parallels & Promises

Powered by the unified `~/accordbible/data/collections.sqlite` (replacing the legacy `collections3.sqlite`):

- **Harmony (`Harmony`)**: Dedicated chronological **Pericope & Synopsis Matrix** (`HarmonyTool.vue`) for studying parallel accounts across the Gospels and Old Testament histories.
- **Parallels (`Parallels`)**: Stream-column comparison view for parallel passages with optional **Highlight Differences** word-diff and **Side by Side** synoptic layout.
- **Promises (`Promises`)**: Curated devotional list of biblical promises organized by theme and life situation.
- **Study Hub (`StudyHub`)**: Unified view for reviewing **Highlights** (with custom category labels), searching **Notes & `#tags`**, and practicing **Memory Verses**.

---

## Lexicons (`Lexicons`)

- Browse or search by Strong's number (`H430`, `G26`), Hebrew/Greek lemma, **ABHL** / **ABGL** IDs (`ABHL1812`, `ABGL...`), or English/Chinese gloss.
- Supports **ABHL** (Accord Bible Hebrew Lexicon — default Hebrew lexicon), **ABGL** (Accord Bible Greek Lexicon — default Greek lexicon), **TBESH**, **TBESG**, **BDB**, **BDBE**, **BDAG**, **HALOT**, **CHALOT**, **LSJ**, **Forms**, **Books**, **FormsLXX**, **BooksLXX**, and custom `.lexicon` databases.
- **Clickable Lexicon Cross-References**: All inline lexicon links (`abhlid`, `abglid`, `halotid`, `bdagid`, `bdbid`, `bdbeid`, `chalotid`, `lsjid`) open directly in the Lexicons tab without corrupting HTML attributes during Hebrew digit normalization.

---

## People, Places & Interactive Visuals

- **Bible Names (`Names`)**: Search **2,619+ biblical names** with original-language roots, meanings, and verse occurrences.
- **Relationships (`Relationships`)**: Interactive **People Family & Relationship Graph** — visually explore genealogy, marriage, parent/child, and historical connections.
- **Infographics (`Infographics`)**: Visual study graphics (`infographics.sqlite`, `~/accordbible/data/infographics/{en,tc,sc}/`) that **sync to the full passage range** of the active Bible chapter (not just the anchor verse).
- **Atlas (`Atlas`)**: High-resolution **4K historical atlas maps** (`atlas.sqlite`, `~/accordbible/data/atlas/{en,tc,sc}/`) with passage-range Bible sync and crisp native CSS zoom.
- **Maps (`Maps`)**: Interactive **OpenStreetMap + Leaflet** biblical maps with clickable site markers and **distance measurement** between locations.
- **Journey (`Journey`)**: Plot multi-stop biblical journeys (e.g., Paul's missionary journeys or the Exodus) on an interactive map and export map pictures as **`.png`**.
