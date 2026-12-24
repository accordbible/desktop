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

## How It Impacts Bible Study

Instead of copy-pasting verses into a browser chatbot without context, **AccordBible Agents** runs directly inside your `~/accordbible/agentic-workspace/` study directory:
- **Zero Separate API Keys**: Uses your existing signed-in local AI CLIs (`agy`, `claude`, `grok`, `codex`).
- **Scripture-Linked Replies**: Every Bible reference in an AI response is clickable and opens directly in your Bible pane.
- **Workspace-Aware**: Agents can read and write Markdown study files in `~/accordbible/agentic-workspace/` (saving generated studies under `studies/`), use AccordBible's personas and skills, and combine AI reasoning with instant local database lookups in `~/accordbible/data/`.

---

## Supported Local CLIs

AccordBible Agents automatically detects signed-in CLIs on `PATH` and common install locations (`~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, `~/.nvm`):

| CLI | Label | Workspace Folder |
|---|---|---|
| `agy` | **Antigravity** | `~/accordbible/agentic-workspace/.agents` |
| `claude` | **Claude Code** | `~/accordbible/agentic-workspace/.claude` |
| `grok` | **Grok Build** | `~/accordbible/agentic-workspace/.grok` |
| `codex` | **Codex** | `~/accordbible/agentic-workspace/.codex` |

Uninstalled or unavailable CLIs appear disabled.

### Installing & Signing In

Install and sign in to any of the CLIs in your terminal, then restart AccordBible (or reopen the **Agents** tab) so it can detect them:

- **Antigravity (`agy`)**
  - **Download**: [antigravity.google/download](https://antigravity.google/download) (this page offers downloads for different platforms—be sure to look for the **CLI** download).
  - **Sign in**: Run `agy` in your terminal and follow the sign-in prompt to authenticate.
- **Claude Code (`claude`)**
  - **Download**: [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart)
  - **Sign in**: After installing, run `claude` in your terminal and complete the interactive sign-in flow.
- **Grok Build (`grok`)**
  - **Download**: [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli)
  - **Sign in**: After installing, run `grok` in your terminal and follow the sign-in prompt to authenticate.
- **Codex (`codex`)**
  - **Download**: [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started)
  - **Sign in**: After installing, run `codex` in your terminal and complete the sign-in flow.

---

## Personas, Skills & Slash Commands (`/`)

- **Personas & Skills**: Toggle **Persona** and **Skill** selectors to shape how the agent approaches your study; options load dynamically from the active CLI's workspace folder in `~/accordbible/agentic-workspace/` and can be filtered by typing.
- **Slash Command Autocomplete (`/`)**: Type `/` in the prompt box to open a scrollable menu of every local lookup, skill, and command file in that CLI's workspace folder. Use `Arrow Up` / `Arrow Down` to navigate and `Tab` or `Enter` to insert.
- **New Conversation**: Clears the current CLI session to start fresh.

---

## Live Execution Panels & Workspace Files

While a CLI is running, three collapsible panels stream live progress and collapse automatically when the turn finishes (you can reopen them anytime):
1. **Thinking Monologue**: Live reasoning stream (from Antigravity's transcript, Grok's message stream, or Codex's reasoning summary).
2. **Tool Execution**: Live tool calls and subagent planner steps.
3. **System Log**: CLI execution status and diagnostics.

### Interactive Links & Workspace Browser
- **Scripture Links**: Clicking any scripture reference in an Agent reply (e.g., `Psalm 121:3–4`) opens it in the Bible pane.
- **File & Web Links**: Relative file links resolve from `~/accordbible/agentic-workspace/` and open in the built-in workspace file viewer/editor; external URLs open in your default browser.
- **Workspace Folder Browser (`Saved studies`)**:
  - Click the **Folder** button to browse `~/accordbible/agentic-workspace/` (`studies/`, `preferences/`, `notes/`, `images/`, `export/`, `bibles/`), filter files live via **Filter files…**, click any folder row to expand/collapse or any file row to open, create new topic notes, rename, delete, reveal in file manager (local mode), or export.
  - Folders are ordered by their most recently modified visible item, and items inside each folder are ordered newest-first.
  - When connected to a **Remote Agent Server**, a **Remote / Local** toggle in the drawer header lets you switch between the remote workspace and your local desktop workspace.
  - Click anywhere outside the file panel (such as the chat or editor area) to close it automatically.
  - **Updating Skills (`/update-agents`)**: Run `/update-agents` in any CLI backend to download the latest `accordbible-agentic-workspace.zip` and refresh `.agents/`, `.claude/`, `.codex/`, `.grok/`, `.cursor/`, and `preferences/` while preserving your `studies/`, `notes/`, `images/`, `export/`, and `bibles/`.
  - **Edit Mode & Saving**: When editing a Markdown file, clicking **Save** (or pressing `Ctrl + S` / `Cmd + S`) saves your changes and keeps you in edit mode so you can continue writing; click **Read** when you want to switch back to reader mode.
  - **Automatic Note Sync & Live Refresh**: Creating, editing, renaming, or deleting files under `~/accordbible/agentic-workspace/notes/`—whether via the Agents UI or an external Agent CLI—automatically rebuilds the note index, triggers Google Drive sync (showing `Saved and synced!` once synced online), and refreshes open Notes/Notepad tabs and the file browser. You can also click the **Google Drive** cloud button in the **Saved studies** toolbar to sync manually.

---

## Quoting Text & Verses

- **Quote Highlight**: Highlight text anywhere in the Bible pane, a study tool, an Agent reply, or the prompt box, then click **Quote highlight** (or use **Quote in Agents** from a verse context menu or search hit).
- **Quote This Verse**: Inserts the currently selected Bible verse into the prompt.
- Quoted snippets appear as a removable chip above the prompt until sent.

---

## Instant Local Lookups (No CLI Required)

Open the top-right **⋮ (More)** menu in the Agents toolbar—or type the corresponding `/` command—to query your local `~/accordbible/data/` databases instantaneously without invoking an AI CLI:

| Command | Example | Action |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | Load Bible verse(s) |
| `/commentary` | `/commentary AIC John 3:16` | Load commentary entry |
| `/lexicon` | `/lexicon BDB H430` | Load lexicon entry |
| `/search` | `/search NET love` | Search Bible verses |
| `/summary` | `/summary John 3` | Load chapter summary |
| `/analysis` | `/analysis John` | Load book analysis |
| `/testimony` | `/testimony faith` | List or search local testimonies |

Any prompt that is not one of these local lookups streams from your selected AI CLI.

---

## Shortcuts

- `Ctrl + S` / `Cmd + S`: Save the open note when in edit mode (or send the prompt when in chat)
- `Ctrl + Enter` / `Cmd + Enter`: Send prompt

---

## Remote Agent Server (Optional Alternative)

Prefer not to install AI CLIs on this computer (or want to share one central workstation/server across Desktop, Web, and Mobile)? AccordBible Desktop supports the unified **[AccordBible Agents](https://github.com/accordbible/agents)** server (`accordbible-agent-server`, default port `33378`) as well as **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** (default port `9420`):

1. Open **Settings → AccordBible Agents** and switch from **Local CLI** to **Remote Agent Server**.
2. Paste a **`Pairing URI`** (`agentapp://connect?url=...&token=...`) and click **Import URI**, or enter your **Remote Agent Server URL** (e.g. `http://192.168.1.50:33378` or `https://...`), optional **Remote Agent Token**, and click **Test & Load** to pick a **Remote Workspace** (`accordbible` auto-selected).
3. Click **Save**, then open **AccordBible Agents**—installed CLIs, personas, skills, `/bible ...` lookups, and remote workspace files load automatically and stream live.

👉 **Step-by-step server setup guide:** [Remote Agent Server Setup](remote_agent_server.md)
