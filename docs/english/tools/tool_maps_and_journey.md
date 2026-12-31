# Infographics, Atlas, Bible Maps & Journey Builder

**AccordBible** provides four complementary visual geography and study tools (ordered **Infographics → Atlas → Maps → Journey** in menus):
- **Infographics** (`InfographicsTool.vue`) — Visual biblical study charts and diagrams (`infographics.sqlite`, `~/accordbible/data/infographics/{en,tc,sc}/`, 350×3 PNGs).
- **Atlas** (`AtlasTool.vue`) — High-resolution **4K historical atlas maps** (`atlas.sqlite`, `~/accordbible/data/atlas/{en,tc,sc}/`, 164×3 PNGs).
- **Maps** (`MapTool.vue`) — Interactive **Leaflet + OpenStreetMap** locations and distance measurement.
- **Journey** (`JourneyTool.vue`) — Multi-stop route builder with leg-by-leg distances and `.png` export.

---

## Part 0: Infographics & Atlas (`Infographics`, `Atlas`)

- **Passage-Range Bible Sync**: Every image is indexed against its **full covered passage range** (not just its anchor filename verse). For example, an atlas map covering chapters 33–35 automatically appears while reading anywhere in chapters 33, 34, or 35.
- **Crisp Native 4K Zoom**: Both `AtlasTool.vue` and `InfographicsTool.vue` zoom using native CSS layout sizing (`width: ${zoom * 100}%` inside an `overflow: auto` container) rather than `transform: scale()`, keeping 4K labels razor sharp at high zoom levels.
- **Media Routes**: Served via `/infographics/` and `/atlas/` (built by `scripts/build_visuals_sqlite.py`, queried via `internal/db/visuals.go`, tested by `internal/db/visuals_test.go`).
- **Multilingual**: Automatically serves localized images for `en`, `tc`, and `sc` based on your active UI language.

---

## Part 1: Bible Maps (`Maps`)

### User Guide (Step-by-Step)
1. **Open Maps**: Select **Maps** from the **Left Drawer → Search & Reference**, from a Tool Tab `+` menu, or from **Chapter Indexes → Chapter Map**.
2. **Search Locations or Verse References**:
   - Type a place name (e.g., `Jerusalem`, `Bethlehem`, `Corinth`) or a verse reference (e.g., `Acts 16`, `Gen 12:1-9`) in the top search box.
   - Pick from the autocomplete suggestion list or press **Enter** / click the **Search** icon (`Add to the map`).
   - Use the **History** button (or `Arrow Up`) to recall your last query.
3. **Toolbar Controls**:
   - **Show every mapped place** (`public` icon): Plot the entire biblical location catalog at once.
   - **Clear markers** (`clear` icon): Remove all markers currently on the map.
   - **Fit markers** (`center_focus_strong` icon): Zoom and pan smoothly so every plotted marker fits inside the viewport.
   - **Export image** (`image` icon): Stitch map tiles + pins into a `.png` file saved via the native OS Save dialog.
   - **Draw a journey from these places** (`route` icon): Transfer your plotted places directly into a new **Journey** tab to order and measure a route.
4. **Measure Distance Between Two Places**:
   - Use the **From** and **To** searchable dropdowns directly below the toolbar.
   - Toggle **km** / **miles** (`mi`).
   - The calculated distance appears immediately next to the toggle.
5. **Inspect Plotted Places**:
   - The virtual-scrolled list below the map shows every marker's name, ID, and `lat, lng` coordinates.
   - Click any row to center the map on that marker.
   - Click **Article** to open the location's full reference article, or `×` to remove the marker.

---

## Part 2: Journey Builder (`Journey`)

### User Guide (Step-by-Step)
1. **Open Journey**: Select **Journey** from the **Left Drawer → Search & Reference**, from **Chapter Indexes → Chapter Journey**, or click the **route** icon in **Maps**.
2. **Name Your Route**: Enter a **Journey title** in the top bar (e.g., *Paul's Second Missionary Journey*).
3. **Add Stops**:
   - Search for any place or Scripture passage in the input box and press **Enter** / click **`+`** (`Add to the journey`).
   - Click the **Chapter button** (`menu_book` icon) to automatically add all mapped places mentioned in the currently active Bible chapter.
4. **Order & Edit Stops**:
   - **Drag and drop** stops in the bottom list to reorder them, or use the **Move up** / **Move down** arrow buttons.
   - **Reverse the journey** (`swap_vert` icon) to invert the entire route in one click.
   - Each leg displays its distance from the previous stop; the **total journey distance** updates live in the top bar in **km** or **miles**.
   - Click **Article** on any stop to open its background article, or `×` to remove it.
5. **Copy or Export**:
   - **Copy itinerary** (`content_copy` icon): Copies the ordered stop list with leg distances and total distance to the clipboard.
   - **Export image** (`image` icon): Generates a `.png` map with numbered pins and route lines via the native Save dialog.

---

## Part 3: Developer Reference

### Architecture & Key Files
| Layer | File | Responsibility |
| :--- | :--- | :--- |
| **Maps UI** | `frontend/src/components/tools/MapTool.vue` | Leaflet map, marker list (`q-virtual-scroll`), From/To distance calculator, autocomplete, export trigger |
| **Journey UI** | `frontend/src/components/tools/JourneyTool.vue` | Ordered `Stop[]`, drag-and-drop reordering, leg & total distance math, itinerary copy, route export |
| **Go Map Stitching** | `journey_map.go`, `map_tiles.go`, `internal/mapimg/` | Server-side OSM tile fetching, caching, route/pin compositing, base64 PNG rendering |
| **Tests** | `map_places_test.go`, `map_tiles_test.go` | Place lookup and tile helper unit tests |

### RPC Methods (`callGo<T>(...)`)
- `ListMapPlaces()` → returns full catalog `Place[]` (`{ id, name, lat, lng }`)
- `SearchMapLocations(query)` → resolves place names or Bible references to `Place[]`
- `RenderMapPicture(places, fromId, toId)` → returns `{ png, width, height, pins, tiles }`
- `RenderJourneyMap(stops)` → returns `{ png, width, height, pins: { x, y, n }[], tiles }`
- `SavePNG(fileName, dataURL)` → opens native Save dialog and writes the exported `.png`

### Extension Notes
- Both components import `leaflet` and `leaflet/dist/leaflet.css` directly and call `invalidateSize()` on `onActivated` / resize so maps render cleanly inside tabs and Multi-Tool panes.
- Distance labels and unit toggles persist smoothly in-component (`km` / `mi`), while server-side rendering falls back gracefully (`tiles: false`) if offline when exporting a PNG.
