# AccordBible Agents (Desktop)

**AccordBible Agents** is the unified AI Bible study workspace in AccordBible Desktop. Open it anytime from the **robot icon** in the top toolbar, the Left Drawer, or a Tool Pane `+` menu.

---

## Two Ways to Run AccordBible Agents on Desktop

Choose your preferred mode under **Settings → AccordBible Agents**:

1. **Local CLI Mode *(Default)*** — Run signed-in AI CLIs (`agy`, `claude`, `grok`, `codex`) directly on this computer inside `~/accordbible/agentic-workspace/`. No separate API key or server is required.
2. **Remote Agent Server Mode** — Connect AccordBible Desktop to a remote server instead of installing CLIs locally (great for sharing one central workstation or cloud server across Desktop, Web, and Mobile):
   - **Already have a Pairing URI?** Ask the server owner/developer for the `agentapp://connect?...` Pairing URI (or Server URL + Token) and paste it in **Settings → AccordBible Agents → Remote Agent Server**.
   - **Want to host your own server?** Follow the setup instructions at **[https://github.com/accordbible/agents](https://github.com/accordbible/agents)** (recommended standalone server, default port `33378`) or see our [Remote Agent Server Setup Guide](remote_agent_server.md). If you already run **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** (port `9420`), simply add `~/accordbible/agentic-workspace` to it.

---

## Supported CLIs

AccordBible Agents automatically detects signed-in CLIs on `PATH` and common install locations (`~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, `~/.nvm`):

| CLI | Label | Workspace Folder |
|---|---|---|
| `agy` | **Antigravity** | `~/accordbible/agentic-workspace/.agents` |
| `claude` | **Claude Code** | `~/accordbible/agentic-workspace/.claude` |
| `grok` | **Grok Build** | `~/accordbible/agentic-workspace/.grok` |
| `codex` | **Codex** | `~/accordbible/agentic-workspace/.codex` |

Uninstalled or unavailable CLIs appear disabled.

### Installing & Signing In

Install and sign in to any of the CLIs in your terminal, then restart AccordBible (or reopen the **Agents** tab):

- **Antigravity (`agy`)**: [antigravity.google/download](https://antigravity.google/download) — choose the **CLI** download, then run `agy` to sign in.
- **Claude Code (`claude`)**: [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart) — run `claude` to sign in.
- **Grok Build (`grok`)**: [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli) — run `grok` to sign in.
- **Codex (`codex`)**: [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started) — run `codex` to sign in.

---

## Complete Agents UI Guide

### Top Toolbar Controls

| Control | Icon | Action |
|---|---|---|
| **Backend selector** | Dropdown | Switch between `agy`, `claude`, `grok`, and `codex` (auto-filtered by availability). |
| **Persona & Skill** | `tune` | Expand/collapse searchable **Persona** and **Skill** dropdowns loaded from the active CLI's workspace folder. |
| **Saved studies** | `folder` | Open the workspace file browser drawer (`studies/`, `preferences/`, `notes/`, `images/`, `export/`, `bibles/`). |
| **History** | `history` | Browse, resume, or delete saved conversations (each shows backend and timestamp). |
| **New conversation** | `add_comment` | Clear the active CLI session and start a fresh conversation. |
| **Clear** | `delete_sweep` | Clear the current conversation view. |
| **Export DOCX** | `download` | Export the current conversation to a `.docx` file. |
| **Print** | `print` | Print the current conversation. |

---

### Input Toolbar Controls (Above the Prompt Box)

All compact action buttons sit in a single row directly above the prompt input:

1. **Quote highlight (`format_quote`)** — Quotes the **exact words you highlighted** (from the Bible pane, a study tool, or an Agent reply) along with the **exact verse reference** where the selection lives (not just the top scrolled verse).
   - Appears as a removable chip showing a preview of the quoted words and reference (e.g., `"lived with Laban" · Genesis 32:4`). Hover to preview the full quoted text.
   - Tip: You can also use **Quote in Agents** from the floating selection action bar, a verse context menu, or a search result.
2. **Quote this verse (`menu_book`)** — Fetches and attaches the **full text of the currently active Bible verse** (with version + reference label, e.g., `NET John 3:16`).
3. **Presets (`bolt`)** — Opens a one-tap menu of 10 contextual commands for the currently open book, chapter, and verse (in this exact order):

   | Menu Item | Sent Command | Execution Mode |
   |---|---|---|
   | **Bible** | `/bible <active_version> <ref>` | Instant local DB lookup *(uses the active Bible pane's version, overriding `preferences/bible.md`)* |
   | **Book Analysis** | `/analysis <book>` | Instant baseline DB lookup |
   | **Chapter Summary** | `/summary <book> <chapter>` | Instant baseline DB lookup |
   | **Commentary** | `/commentary <fav_commentary> <ref>` | Instant local DB lookup |
   | **Cross-references** | `/xrefs <active_version> <ref>` | Instant local DB lookup |
   | **Morphology** | `/morphology <ref>` | Instant local DB lookup |
   | **Interlinear** | `/interlinear <ref>` | Instant local DB lookup |
   | **Hebrew/Greek** | `/original <ref>` | Instant local DB lookup |
   | **Testimony** | `/testimony <ref>` | **Full AI CLI skill** (local DB + web search + Bible lookup + saves to `studies/`) |
   | **Application** | `/application <ref>` | **Full AI CLI skill** |

4. **Suggestion (`auto_awesome`)** — Opens ready-made AI study prompt presets. Selecting one automatically attaches the active verse (if no quote chip is present yet) and fills the prompt box so you can review, edit, and send:
   - **Full Analysis** — Exegesis covering historical context, structure, key themes, and theological significance.
   - **Structural Outline** — Sermon/teaching outline with main idea, 3–4 points with supporting verses, and application.
   - **Word Study** — Key Hebrew/Greek terms, lexical nuances, and cross-Scripture usage.
   - **Cross-references** — Synthesis of major OT/NT cross-references illuminating the passage.
   - **Practical Living** — Concise devotional reflection with takeaways, reflection questions, and prayer focus.
5. **Auto-scroll toggle** — Automatically scrolls to the bottom as the AI streams its reply (saved in `settings.auto_scroll`).

---

## Slash Commands (`/`), Direct Lookups & Bible Version Selection

Type `/` in the prompt box to open a scrollable autocomplete menu of every lookup, skill, and command file in the active CLI's folder (`Arrow Up` / `Arrow Down` to navigate, `Tab` or `Enter` to insert).

### Specifying Bible Versions in `/bible`
Put one or more installed Bible version abbreviations **right after `/bible` and before the reference** (case-insensitive, separated by spaces, commas, or semicolons):
- **Single version**: `/bible KJV John 3:16` or `/bible CUV John 3:16-18`
- **Multiple versions (comparison)**: `/bible KJV NET CUV John 3:16` or `/bible BSB, ESV Romans 8:1-4`
- **Default version**: `/bible John 3:16` uses `preferences/bible.md` (default `NET`).
- Any `.bible` file inside `~/accordbible/data/bibles/` or `~/accordbible/data_custom/bibles/` is recognized automatically by its filename stem.
- Tapping **Presets (`bolt`) → Bible** automatically passes the **active Bible pane's version**.

### Instant Direct Lookups (No AI CLI Required)
These commands execute the workspace's Python database retriever directly in `~/accordbible/data/` (or `POST /api/workspaces/:ws/lookup` in Remote mode) without invoking an AI model:

| Command | Example | Action |
|---|---|---|
| `/bible` | `/bible KJV John 3:16` | Exact verse(s) in one or more versions |
| `/commentary` | `/commentary AIC John 3:16` | Exact commentary entry |
| `/xrefs` | `/xrefs NET John 3:16` | Cross-references with verse text |
| `/lexicon` | `/lexicon ABHL ABHL1812` | `ABHL`/`ABGL` or Strong's lexicon definition |
| `/morphology` | `/morphology John 3:16` | Word-by-word morphology |
| `/interlinear` | `/interlinear John 3:16` | Hebrew/Greek interlinear text |
| `/original` | `/original John 3:16` | Original Hebrew/Greek text |
| `/search` | `/search NET love` | Search Bible verses |
| `/summary` / `/chapter-summary` | `/summary John 3` | Baseline chapter summary from DB |
| `/analysis` / `/book-analysis` | `/analysis John` | Baseline book analysis from DB |

### Full Agentic AI Skills (Run by the Selected AI CLI)
All other slash commands—including **`/testimony`**, **`/application`**, **`/update-agents`**, sermon/devotion workflows, and any freeform question—are always sent to the active AI CLI so it runs the complete `SKILL.md` workflow (tool calls, web research where applicable, exact verse retrieval, and saving outputs to `studies/`).

---

## Live Execution Panels, Links & Workspace Browser (`Saved studies`)

While a CLI is running, three collapsible panels stream live progress and collapse automatically when the turn finishes:
1. **Thinking Monologue**: Live reasoning stream.
2. **Tool Execution**: Live tool calls and subagent planner steps.
3. **System Log**: CLI execution status and diagnostics.

- **Scripture Links**: Click any Bible reference (e.g., `Psalm 121:3–4`) in a reply to open it in the Bible pane.
- **File & Web Links**: File links (even when the link text contains a verse reference) resolve from `~/accordbible/agentic-workspace/` and open in the built-in viewer/editor; external URLs open in your default browser.
- **Saved studies (`folder`)**:
  - Browse `studies/`, `preferences/`, `notes/`, `images/`, `export/`, and `bibles/`, sorted by most recently modified visible item (newest-first inside each folder).
  - Live **Filter files…** search, full-row click to expand folders or open files, create topic notes, rename, delete, reveal in file manager (local mode), or export.
  - When connected to a Remote Agent Server, a **Remote / Local** toggle switches between the remote and local workspaces.
  - Editing files under `~/accordbible/agentic-workspace/notes/` automatically rebuilds the note index, triggers Google Drive sync, and refreshes open Notes/Notepad tabs.
  - **Updating Skills (`/update-agents`)**: Refreshes `.agents/`, `.claude/`, `.codex/`, `.grok/`, `.cursor/`, and default templates from `accordbible-agentic-workspace.zip` while preserving user files in `studies/`, `notes/`, `images/`, `export/`, `bibles/`, and `preferences/`.

---

## Keyboard Shortcuts

- `Ctrl + S` / `Cmd + S`: Save open note in edit mode, or send prompt in chat
- `Ctrl + Enter` / `Cmd + Enter`: Send prompt

---

## Developer Reference

| Aspect | Implementation |
|---|---|
| **UI Components** | [AiChatView.vue](../../../frontend/src/components/ai/AiChatView.vue), [AgentFileTreeNode.vue](../../../frontend/src/components/ai/AgentFileTreeNode.vue), [SettingsDialog.vue](../../../frontend/src/components/common/SettingsDialog.vue) |
| **Selection Helper** | `selectionForSearchWithArea()` in `frontend/src/composables/useBibleEvents.ts` (returns `{ text, area, bcv }` so `quoteHighlight()` quotes the exact selection and source verse) |
| **Direct Lookup Router** | `internal/ai/retriever.go` (`localRetrievers` — excludes `/testimony`, `/application`, and non-lookup skills so they run in the AI CLI) |
| **Remote Agent Client** | `remote_agent.go` (`POST /api/workspaces/:ws/lookup`, `/chat/stream`, `/chat/cancel`, `/chat/clear`, `/events` WebSocket, workspace file CRUD) |
| **Workspace Files** | `workspace_files.go` (`ListWorkspaceFiles`, `ReadWorkspaceFile`, `SaveWorkspaceFile`, `DeleteWorkspaceFile`, `RenameWorkspaceFile`, `RevealWorkspaceFile`, `ExportWorkspaceFile`, `ReadAgentFileLink`, `ResolveAgentLink`, `mirrorPreferenceFile`) |
| **Notes Sync Guard** | `isNotesWorkspacePath()` triggers `onNotesDiskChange()` on edits inside `agentic-workspace/notes/` |

👉 **Step-by-step remote server setup:** [Remote Agent Server Setup](remote_agent_server.md)
