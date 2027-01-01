# Accord Bible Encyclopedia (ABE)

**Accord Bible Encyclopedia** (`EncyclopediaTool.vue`) is AccordBible's unified, multilingual study reference — replacing the five legacy tools (`Topics`, `Characters`, `Locations`, `Dictionaries`, and old `Encyclopedias`) with a single authoritative, freshly authored encyclopedia (**16,911 articles** in English, Traditional Chinese, and Simplified Chinese) plus **60 Curated Topical Studies** (`04_topical_index`), all powered by one unified SQLite index (`~/accordbible/data/encyclopedia/abe_index.sqlite`).

---

## User Guide (Step-by-Step)

### 1. Three Modes (`Browse | Passage | Topics`)
Switch modes at the top-left of the **Encyclopedia** tab:

- **`Browse`**: Search across all **16,911** entries by English, Traditional Chinese, Simplified Chinese, KJV/legacy alias, `ABHL`/`ABGL` ID (`ABHL1812`, `ABGL2424`), Strong's number (`H430`, `G2424`), or ID (`ABE08586`, `BP994`, `BL636`). Filter by **Category** or toggle **Flagship** (1,280 Tier-1 cornerstone articles).
- **`Passage`**: Automatically syncs with your active Bible chapter, listing all **People**, **Locations**, and **Topics & Theology** appearing in that chapter — plus a **Curated Topics** chip bar whenever the chapter contains one of the 600 curated anchor verses.
- **`Topics`**: Explore **60 modern guided Bible-study topics** across **6 domains** (*Theology & Doctrine*, *Gospel & Salvation*, *Spiritual Formation & Worship*, *Character, Justice & Ethics*, *Life Situations & Pastoral Care*, *Community, Family & Mission*):
  - Read the trilingual topic summary and jump laterally via clickable **Related Topics** chips (180 cross-topic links).
  - Study **10 ranked anchor verses** rendered in your active Bible translation (click any reference to open in the Bible Area).
  - Click **Infographics** or **Atlas** badges on linked verses to jump straight to the matching visual chart or 4K historical map.
  - Click **Encyclopedia** in the top strip to search related full-length ABE articles.

### 2. Language Switching, Contextual Actions & Exports
- **Live Article Language Toggle (`EN | 繁 | 简`)**: Switch between `ABE.data`, `ABE-TC.data`, and `ABE-SC.data` instantaneously without losing your place.
- **Contextual Metadata Chips**:
  - **Lexical IDs (`ABHL...`/`ABGL...`, `H...`/`G...`)**: Opens directly in **Lexicons** (`ABHL` / `ABGL`) and supports instant hover tooltips.
  - **Map**: Expands an inline Leaflet mini-map for geocoded locations (with **Open in Maps** button).
  - **Relationships**: Opens the person's family tree in **Relationships (`FamilyTool`)**.
- **Selection Action Bar Integration**: Highlight any word in the Bible or Tool Area and click the **Encyclopedia** icon on the Selection Bar to open the unified Encyclopedia tab directly for that term.
- **Copy, Export & Quote**: Copy plain text, export **`.txt`** or **`.docx`**, or send the active article or curated topic to **AccordBible Agents**.

---

## Unified `abe_index.sqlite` Architecture (Developer Reference)

Instead of shipping five separate legacy databases, AccordBible compiles one unified index (`~/accordbible/data/encyclopedia/abe_index.sqlite`, ~40.7 MB uncompressed / ~10.5 MB zipped) via `scripts/build_abe_index.py`, **completely retiring**:
- `data/dictionary.data.zip`
- `data/encyclopedia.data.zip`
- `data/exlb3.data.zip` (16 MB)
- `indexes2.sqlite.zip` (12 MB)
- `data/biblePeople.data.zip` (1.6 MB)

### Tables Inside `abe_index.sqlite`

| Table | Rows | Purpose |
|---|---:|---|
| `entries` | 16,911 | Master metadata (`id`, `headword_{en,tc,sc}` standardized to `bible-names v7`, `category_*`, `index_group`, `tier`, `strongs`, `lat`/`lng`, `person_ids`, `exlbl_ids`) |
| `aliases` | 61,708 | Normalized multilingual headwords, original pre-v7 spellings, and legacy aliases for instant lookup |
| `legacy_map` | 7,914 | Crosswalk mapping `BP*`, `BL*`, and Strong's `H*`/`G*` IDs to `ABE*` IDs |
| `verse_index` | 288,047 | Single-verse reverse index `(book, chapter, verse, abe_id)` enriched with `bible-names v7` occurrences |
| `locations` | 1,294 | Clean numeric `(lat, lng)` + v7 `name_{en,tc,sc}` keyed by `abe_id` — powers **Maps** & **Journey** directly |
| `people` | 3,086 | Distinct historical individuals (`person_id` primary key + `abe_id` foreign key + v7 `name_{en,tc,sc}`) — preserves full disambiguation for homonymous people while linking 100% of named individuals (3,072) to ABE |
| `people_occurrences` | 45,069 | Per-person `(person_id, book, chapter, verse)` index for Scope People Graphs & `BP*` verse searches |
| `people_relationships` | 12,099 | Trilingual family/social relationship edges powering **Relationships (`FamilyTool`)** |
| `curated_topics` | 60 | Trilingual curated topical studies across 6 domains + `related_slugs` graph (`04_topical_index`) |
| `curated_topic_verses` | 600 | 10 ranked anchor verses per topic with `infographic` & `atlas_map` filenames and `ABT` fallback text |

### Key Files & RPCs
- **Builder**: `scripts/build_abe_index.py` (reads `/Users/admin/dev/accord-bible-encyclopedia`, `/Users/admin/dev/bible-names/word_name_map_master_v7.tsv`, `/Users/admin/dev/accord-bible-study-datasets/04_topical_index/topical_index.tsv`, and source `biblePeople.data`).
- **Go Backend (`internal/db/`)**:
  - `encyclopedia.go` — `ListABECategories`, `SearchABE`, `FetchABEArticle` (runs runtime `linkABEContent` via `parser.NewVerseParser(pLang).ParseText` + `linkCitationContinuations` + `rewriteLinkEvents` so all inline Bible references are clickable without bloating `.data` files), `FindABEByScope`.
  - `abe_unified.go` — `ListABELocations`, `FetchABELocationPoints`, `ABELocationIDsForRefs`, `SearchABELocations`, `ListABEPeople`, `FetchABEScopePeopleGraph`, `FetchABEFamilyGraph`, `FetchABEPeopleRelationships`, `ABEIndexEntryRefs`, `FetchABEScopeChips`, `FetchABEIndexes`.
  - `abe_topics.go` — `ListABECuratedTopics`, `GetABECuratedTopic` (`VersesPlain`-first active Bible rendering), `FindABECuratedTopicsByScope`.
- **Frontend**: `frontend/src/components/tools/EncyclopediaTool.vue`, plus `FamilyTool.vue` (hides Encyclopedia button for the 14 unnamed relational placeholders where `abe_id` is empty) and `ScopeIndexTool.vue` (opens Relationships for unnamed placeholders without an `abe_id`).
- **Tests**: `internal/db/encyclopedia_test.go` (`TestABEEncyclopedia`) and `internal/db/abe_unified_test.go` (`TestABEUnifiedLocationsPeopleAndIndexes`).
