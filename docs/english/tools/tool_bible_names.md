# Bible Names Directory (`Names`)

The **Names** tool (`NamesTool.vue`) provides a fast, virtual-scrolled searchable dictionary of **2,619+ biblical names and meanings**, localized automatically to match your UI language (`en`, `zh-Hant`, or `zh-Hans`), with one-click jumps to **Characters**, **Locations**, **Dictionaries**, and **Encyclopedias**, plus `.txt` and `.xlsx` export.

---

## User Guide (Step-by-Step)

1. **Open Names**: Choose **Names** from the **Left Drawer → Search & Reference** or a Tool Tab `+` menu.
2. **Search by Name or Meaning**:
   - Type any name (e.g., `Abraham`, `David`, `Ruth`) or meaning keyword (e.g., `peace`, `father`, `light`) — results filter instantaneously.
   - The badge next to the search bar shows the live count of matching names.
   - Use the **History** button (or `Arrow Up`) to restore your previous query.
   - If you run a similarity search, a **Similar names** banner indicates semantic/fuzzy matches.
3. **Follow Cross-References**:
   - Entries whose meaning reads `See <Other Name>` are clickable — click the text to jump straight to that target entry.
4. **Open in Other Study Tools**:
   - Click any name chip (`badge` icon) to open a quick menu linking directly to:
     - **Search: Characters**
     - **Search: Locations**
     - **Search: Dictionaries**
     - **Search: Encyclopedias**
5. **Curate & Export**:
   - Click `×` on any row to remove items temporarily from your working list before exporting.
   - **Copy** (`content_copy`): Copies the visible list to the clipboard.
   - **TXT** (`download`): Exports the visible list as a plain `.txt` file.
   - **XLSX** (`table_chart`): Exports a formatted Excel spreadsheet (`Name`, `Meaning` columns).

---

## Developer Reference

### Key Files
- `frontend/src/components/tools/NamesTool.vue` — Virtual-scrolled (`q-virtual-scroll`) names table, live filter, `See ...` cross-reference jumps, export actions
- `internal/staticdata/` — Embedded Bible names data

### RPC Methods (`callGo<T>(...)`)
- `GetBibleNames('')` → returns `Record<string, string>` (map of name → localized meaning)
- `SearchBibleNames(query)` → returns fuzzy/semantic hits `{ path: string; title: string }[]`
- `ExportXLSX('BibleNames', ['Name', 'Meaning'], rows, 'Bible Names')`
- `ExportTXT('BibleNames', body)`

### Localization Mapping
`nameLocale()` maps `store.settings.ui_language`:
- `'sc'` → `'zh-Hans'`
- `'tc'` → `'zh-Hant'`
- otherwise → `'en'`
