# Project Structure

This map reflects the actual **AccordBible Desktop** repository layout so contributors can immediately locate the backend package or frontend component responsible for any feature.

```text
desktop/
├── main.go                     # Wails v3 entry, asset/media server, single-instance lock, HTTP API
├── app.go                      # Bound *App methods exposed to the frontend
├── app_update.go               # In-app release check & binary swap trigger
├── journey_map.go              # OSM tile stitching & PNG map export
├── map_tiles.go                # Map tile caching & HTTP fetch helpers
├── playlist.go                 # Podcast .m3u playlist parser (CR/LF/CRLF/tab)
├── remote_agent.go             # Optional remote agent server client bridge
├── workspace_files.go          # ~/accordbible workspace file browser & editor helpers
├── Taskfile.yml                # Wails v3 build/package/run task dispatcher
├── build/
│   ├── config.yml              # Wails v3 project metadata (name, identifier, version)
│   ├── Taskfile.yml            # Shared frontend/icon/mod-tidy build tasks
│   ├── darwin/                 # macOS packaging & Info.plist assets
│   ├── linux/                  # Linux native/purego/docker tasks & .desktop generation
│   ├── windows/                # Windows build & NSIS packaging
│   └── bin/                    # Published zip archives & Linux install.sh scripts
├── internal/
│   ├── ai/                     # Local CLI runners (agy, claude, grok, codex), streaming & / lookups
│   ├── api/                    # Triple-colon query engine (.help, .resources, verses, search, tools)
│   ├── config/                 # UserSettings struct, highlight palette, resource discovery
│   ├── db/                     # Read-only SQLite pool, Bible/tool queries, chronology/timelines, tooltips, vectors, vocab
│   ├── deeplink/               # accordbible:// parser & URL-to-state mapper
│   ├── export/                 # Pure-Go .txt, .docx, .xlsx exporters (no pandoc)
│   ├── i18n/                   # English, Traditional Chinese (tc), Simplified Chinese (sc) bundles
│   ├── install/                # GitHub manifest check, selective/audio downloader & unpacker
│   ├── mapimg/                 # Map image rendering helpers
│   ├── notes/                  # Local Markdown store, .zip backup/import, Google Drive two-way sync
│   ├── parser/                 # Reference parser, chapter Markdown, HTML sanitizers, word diff
│   ├── staticdata/             # Embedded chronology, names, locations & book tables
│   ├── tts/                    # Cross-platform text-to-speech helpers
│   └── update/                 # GitHub release check, download & OS-specific binary swap
├── scripts/                    # Helper scripts (macOS signing, SQLite & chronology builders)
└── frontend/
    └── src/
        ├── main.ts             # Vue 3 + Quasar + Pinia bootstrap
        ├── App.vue             # Two-pane shell, toolbar, splitter, tabs, shortcuts
        ├── bridge/
        │   └── wails.ts        # Unified RPC wrapper (Desktop Wails v3 / reusable by Web & Mobile)
        ├── stores/
        │   └── appStore.ts     # Global Pinia state (settings, tabs, active passage, sync, theme)
        ├── composables/
        │   ├── audioPlayback.ts        # Chapter & word-by-word audio player state
        │   ├── audioExtras.ts          # Playlist, loop & queue helpers
        │   ├── audioRate.ts            # Playback speed persistence
        │   ├── lxxHighlight.ts         # Septuagint clause/word highlighting
        │   ├── useAudioDownload.ts     # On-demand audio download progress
        │   ├── useBibleEvents.ts       # Hover, click & selection event wiring in reader HTML
        │   ├── useEnglishLookup.ts     # Offline WordNet / MOEDict / CC-CEDICT popup
        │   ├── useOriginalHighlight.ts # Mutual clause & Strong's highlighting across panes
        │   ├── useSyncScroll.ts        # Synchronized verse scrolling between panes
        │   └── useTooltip.ts           # Sub-2ms morphology & lexicon hover tooltips
        ├── utils/
        │   ├── bibleOptions.ts # Translation grouping & display labels
        │   ├── toolMenu.ts     # Tool registry (IDs, icons, labels, drawer groups)
        │   └── ...             # chartImage, textFold, wordDiff helpers
        └── components/
            ├── bibles/
            │   └── BibleReaderView.vue     # 6 Bible reading modes, red-letter, footnotes, audio
            ├── ai/
            │   └── AiChatView.vue          # AccordBible Agents chat, live logs & file editor
            ├── layout/
            │   └── LeftDrawer.vue          # Organized navigation drawer (Bibles, Tools, Search, AI)
            ├── search/
            │   ├── VerseSearchView.vue     # Literal, Regex & Semantic verse search
            │   └── ReferenceSearchView.vue # Promises, Parallels, Topics, Dicts, Encyc, Lexicons
            ├── teachings/
            │   └── ParousiaView.vue        # Specialized thematic teaching view
            ├── common/
            │   ├── BibleSelectionDialog.vue / BibleSelector.vue
            │   ├── EnglishLookupPopup.vue  # Instant English/Chinese word lookup modal
            │   ├── FloatingMinimalButton.vue # Draggable Focus Mode toggle
            │   ├── LibrarySetup.vue / LibraryDialog.vue / ManageModulesDialog.vue
            │   ├── MiniAudioBar.vue        # Persistent compact audio playback bar
            │   ├── QuickSearch.vue         # Triple-colon jump & command bar
            │   ├── SelectionActionBar.vue  # Copy/Highlight/Note/Lookup/Quote bar on text selection
            │   ├── SettingsDialog.vue      # Full preferences, OAuth, tokens, audio & updates
            │   ├── ShortcutsDialog.vue     # Keyboard shortcut cheat sheet
            │   ├── TooltipPopup.vue        # Original-language hover tooltip card
            │   └── VerseContextMenu.vue    # One-click verse/chapter/book action menu
            └── tools/
                ├── MultiTool.vue           # 1–5 column customizable study dashboard
                ├── CommentaryTool.vue      # 30+ classic & AI commentaries
                ├── CrossReferencesTool.vue # ScrollMapper xrefs + distribution bar chart
                ├── MorphologyTool.vue      # Per-word parsing cards & tag filters
                ├── ScopeIndexTool.vue      # Book, Chapter & Verse indexes + vocab
                ├── CompareChapterTool.vue  # Sticky side-by-side / word-diff chapter comparison
                ├── NotesTool.vue           # Verse/Chapter/Book Markdown notes + Notepad + Topics
                ├── StudyHubTool.vue        # Highlights, notes/#tags, SRS memory verses, sessions
                ├── WordStudyTool.vue       # Original word study & lexical analytics
                ├── CollectionTool.vue      # Curated verse/topic collections
                ├── NamesTool.vue           # 2,619+ searchable Bible names
                ├── FamilyTool.vue / RelationGraph.vue # Interactive people/family relationship graphs
                ├── MapTool.vue / JourneyTool.vue      # Leaflet OSM maps & journey routes
                ├── ChronologyTool.vue                 # 138-event scholarly chronology (EN/TC/SC)
                ├── TimelinesTool.vue                  # Sync-aware 66-book timelines + Era Overviews
                ├── ReadingPlanTool.vue     # 365-day reading plan tracker
                └── ReferenceToolsView.vue  # Dictionaries, encyclopedias, lexicons, books, timelines
```

---

## Where to Make Common Changes

| Task | Files to Edit |
| :--- | :--- |
| Add a new setting | `internal/config/config.go` (`UserSettings`), `frontend/src/components/common/SettingsDialog.vue`, `internal/i18n/translations_data.json` |
| Add a new study tool | `internal/db/`, `app.go`, `frontend/src/components/tools/<Name>.vue`, `frontend/src/utils/toolMenu.ts`, `App.vue` / `MultiTool.vue` |
| Add/modify a query engine command | `internal/api/query_engine.go` |
| Modify Google Drive sync behavior | `internal/notes/drive.go`, `internal/notes/drive_google.go`, `app.go` |
| Update UI translations (`en`/`tc`/`sc`) | `internal/i18n/translations_data.json` |
| Add a public/custom audio repo | `audio_catalog.json` (`accordbible/data`) or `custom_catalog.json` (`accordbible/data_custom`) — no app rebuild needed |
