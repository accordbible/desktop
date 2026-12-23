# Layout & Workspace

AccordBible is built around a distraction-free, highly flexible **two-pane workspace** that keeps Scripture on one side and your chosen study tools, parallel translations, searches, or AI agents on the other.

---

## Two-Pane Split View & Layout Modes

- **Resizable Splitter**: Drag the vertical divider between the **Bible Pane** (left) and the **Tool Pane** (right) to allocate space as you prefer. Your split ratio is saved automatically in `~/accordbible/accordbible.json`.
- **Three Layout Modes**: Toggle from the top toolbar (**Bible Area Only**, **Bible + Tool Areas**, **Tool Area Only**) or floating layout-swap button:
  1. **Bible Only** (`Layout = 1`): Full-width reading mode for focused devotional or uninterrupted chapter reading.
  2. **Split / Both** (`Layout = 2`, default): Side-by-side Scripture and study tools.
  3. **Tools Only** (`Layout = 3`): Full-width workspace for deep commentary reading, multi-column Multi-Tool grids, maps, or AccordBible Agents.
- **Fullscreen Mode**: Toggle fullscreen from the **Fullscreen** button in the top toolbar or from **Settings → Toggle Features → Fullscreen**.
- **Focus Mode (Floating Button)**: Enable **Settings → Toggle Features → Focus Button** to display a draggable floating button (`FloatingMinimalButton`) that remembers its last position. Clicking it hides top/bottom bars, area tabs, and internal toolbars for pure, edge-to-edge reading.

---

## Appreciating the UI: Key Everyday Controls

| UI Element | Where It Appears | What It Does |
| :--- | :--- | :--- |
| **Quick Search Bar** | Top toolbar | Jump straight to any verse (`John 3:16`), run triple-colon commands (`:::`), or switch tools without lifting your hands from the keyboard. |
| **Selection Action Bar** | Pops up when you highlight text | One-click **Copy**, **Highlight**, **Add Note**, **Word Lookup** (English/Chinese/Original), **Search**, or **Quote in Agents**. |
| **Verse Context Menu** | Right-click (or click) any verse number | Instantly open Commentary, Cross-References, Treasury (TSKe), Morphology, Verse Indexes, Verse Comparison, Notes, Highlights, or Share Deep Link / QR Code. |
| **Mini Audio Bar** | Persistent compact bar during playback | Pause/resume, skip verses/chapters, adjust speed (`0.75×`–`2×`), and toggle loop without leaving your current reading or tool tab. |
| **Hover Tooltips** | Hover Hebrew/Greek words (and Strong's links) | Sub-2ms popups showing lemma, transliteration, morphology parsing, gloss, and pronunciation audio — with mutual clause & lexical highlighting across parallel panes. |
| **Keyboard Shortcuts Dialog** | Toolbar / Help menu | Live cheat sheet of every navigation, tab, layout, and quick-save shortcut. |
| **Dark & Light Themes** | Settings → Appearance | Tuned palettes for long reading sessions day or night, with customizable accent colors and font scaling. |

---

## Left Drawer

Click the menu icon in the top-left corner to open the **Left Drawer**, organized into five clean groups:
- **Bibles**: Primary and secondary translations, followed by original-language groups enabled in Settings (**AHGB Bibles** on by default; **ARLXX Bibles** and **ARLXX-a Bibles** optional). Click **More Bibles** to browse and install the full catalog.
- **Study Tools**: Book Indexes, Chapter Indexes, Verse Indexes, Book Analysis, Chapter Summary, Cross-references, Treasury, Commentary, Morphology, Chapter Comparison, Verse Comparison, Bible Timelines, Bible Chronology, Bible Audio, Bible Podcast, Bible Reading Plan, Books, Notes, Notepad, **Study Hub**, and **Multi-Tool Workspace**.
- **Search & Reference**: Verses, Parallels, Promises, Topics, Relationships, Characters, Names, Maps, Journey, Locations, Dictionaries, Encyclopedias, and Lexicons.
- **AI**: AccordBible Agents.
- **Settings**: Preferences, **Library Setup / Manage Modules** (update core data, add optional Bible/audio modules), and in-app updates.

---

## Bible Tabs & Tool Tabs

- **Multiple Tabs**: Open as many **Bible tabs** and **Tool tabs** as you need; open tabs and positions are restored automatically across restarts.
- **Tab Management**:
  - Click `+` to open a new Bible tab (choosing a translation) or a new Tool tab (choosing any tool or parallel Bible).
  - Drag to reorder tabs, close individual tabs, or choose **Close Other Tabs** from the tab menu.
- **Synchronized Navigation & Scrolling**:
  - When **Sync** is active, jumping to a verse in the Bible pane automatically updates synced Tool tabs (Commentary, Cross-references, Treasury, Morphology, Indexes, Notes) and synced parallel Bible tabs.
  - **Synced Scrolling** keeps parallel chapters smoothly aligned line-for-line as you scroll.

---

## Multi-Tool Workspace (Step-by-Step)

The **Multi-Tool Workspace** turns a single Tool tab into a live exegetical dashboard showing multiple study tools side by side.

### Quick Setup
1. Open **Left Drawer → Study Tools → Multi-Tool Workspace** (or open a new Tool tab → **Multi-Tool**).
2. Pick a **built-in preset** to start immediately:
   - **Chapter Study**: Big-picture chapter context (summary, commentary, indexes).
   - **Verse Deep Dive**: Verse-level exegesis (cross-references, morphology, verse indexes).
   - **Word & Topic Study**: Lexical and thematic research side by side.
   - **Study & Notes**: Reference tools paired directly with your Markdown notes.
3. Customize the grid:
   - **Columns (`1`–`5`, default `2`)**: Switch between a single stacked column on narrow screens and up to 5 columns on ultrawide monitors.
   - **Pane Height (`0.5×`–`2.5×`, default `1.0×`)**: Give extra vertical space to long commentaries or your notes editor.
   - **Per-Pane Sync & Pop-Out**: Toggle sync independently for each card, replace a card's tool inline, or pop a card out into its own tab.
4. Click **Save Preset** to name and keep your custom layout for future study sessions.

---

## Library Setup & Managing Modules

- **First Launch**: `LibrarySetup` automatically downloads core Bible databases, default audio (`NET`, `AHGB`, `BHS5`, `OGNT`), podcast playlists, and the agent workspace into `~/accordbible/`.
- **Offline Ready**: If libraries are already present and you are offline, AccordBible skips network checks and opens immediately.
- **Manage Modules Dialog**: Use **Settings → Manage Modules** to install or remove optional translations, commentaries, reference books, and chapter audio repositories on demand without bloating disk space.
