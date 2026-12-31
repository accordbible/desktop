# Library Setup & Manage Modules

AccordBible keeps startup fast and disk usage flexible through two companion components:
- **`LibrarySetup.vue`** — The first-launch / startup overlay that checks GitHub manifests, downloads missing core libraries, upgrades changed files, and falls back gracefully when offline.
- **`ManageModulesDialog.vue`** — The on-demand module manager for installing or deleting **Bibles**, **Commentaries**, and **Reference Books** (both public and optional `Custom` repositories).

---

## User Guide: First Launch & Automatic Sync (`LibrarySetup`)

1. When AccordBible starts, the **AccordBible data** dialog checks these phases automatically:
   - Core Bible data (`bibles`, `commentaries`, `books`, indexes)
   - Podcast playlists (`podcast`)
   - Default Bible audio (`audio`)
   - Agent workspace (`workspace`)
   - Optional private custom data (`custom_data`, when a verified Developer Data Token is configured)
2. A live progress bar displays current file name, bytes downloaded, and item count (`index / total`).
3. **Offline Behavior**:
   - If libraries are already installed and GitHub cannot be reached, AccordBible shows *"Could not check for updates. The data already on this computer will be used."* — click **Continue** to study offline immediately.
   - If data is missing and you are offline, connect to the internet and click **Retry**.

---

## User Guide: Managing Modules On Demand (`Manage Modules`)

1. Open **Manage Modules** from **Settings** (or the Left Drawer).
2. Switch between **Bibles**, **Commentaries**, and **Books**.
3. Use the **Filter modules...** input to search by name, or toggle **Installed** to view only modules currently on disk.
4. Click the **Refresh** icon (`refresh`) in the top-right corner to pull the latest module catalog from GitHub.
5. **Module Badges**:
   - **`Core`**: Essential bundled module (cannot be deleted so the app always stays functional).
   - **`Installed`**: Optional module currently downloaded (shows a **Delete** button).
   - **`Custom`**: Private module from `accordbible/data_custom` (visible when a verified Developer Data Token is configured).
6. **Install / Delete**:
   - Click **Install** (`download`) to download and unpack a module directly into `~/accordbible/data/` (or `data_custom/`).
   - Click **Delete** (`delete`) on any non-Core installed module to confirm removal and free disk space.

---

## Developer Reference

### Key Files
- `frontend/src/components/common/LibrarySetup.vue` — Stateless progress modal driven by `running`, `progress`, and `report` props (`@retry`, `@dismiss`)
- `frontend/src/components/common/ManageModulesDialog.vue` — Interactive catalog dialog with category tabs, installed filter, search, install/delete busy states
- `internal/install/` — Manifest fetching, SHA incremental tracking, space checks, zip unpacking, split-zip local path mapping (`archiveLocalPath()`, e.g. `atlas/atlas_en` → `atlas/en`, `infographics/infographics_tc` → `infographics/tc` so split archives are never re-downloaded after installation), public `audio_catalog.json`, and private `custom_catalog.json`.
  - **Core starter Bibles**: `ABT.bible`, `NET.bible`, `KJV.bible`
  - **Core starter Commentaries**: `cABEC.commentary`, `cABSC.commentary`, `cAIC.commentary`

### RPC Methods (`callGo<T>(...)`)
- `ListInstallableModules('', refresh)` → returns `ModuleInfo[]` (`{ category, name, targetRel, zipRel, sizeBytes, installed, core?, custom? }`)
- `InstallDataModule(category, name, isCustom)` → downloads and extracts the module
- `DeleteDataModule(category, name, isCustom)` → removes module files and returns freed byte count (`number`)

### Notes for Contributors
- On **AccordBible Web**, `PrepareLibrary`, `InstallDataModule`, `UninstallDataModule`, and `DeleteDataModule` are server-managed and return HTTP `403` to public visitors (`serverManagedMethods` in `web_server.go`).
