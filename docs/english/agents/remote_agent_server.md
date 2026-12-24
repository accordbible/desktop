# Remote Agent Server Setup Guide

AccordBible Desktop can run AI CLIs locally (**Local CLI** mode) or connect to a **Remote Agent Server** so multiple computers, phones, and browsers share one central agent host.

AccordBible Desktop connects via the unified REST + WebSocket protocol to either:

1. **[AccordBible Agents](https://github.com/accordbible/agents)** *(Recommended — default port `33378`)*:
   - Standalone Go server (`accordbible-agent-server`) with automatic AccordBible workspace & Bible database setup (`~/accordbible/agentic-workspace/` and `~/accordbible/data/`), instant `/api/workspaces/:ws/lookup` slash-command lookups, and an embedded Web/PWA UI.
   - Uses isolated `ACCORDBIBLE_AGENT_SERVER_*` environment variables so it runs cleanly alongside `remote-agent-server-client-app` on the same machine.
2. **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** *(default port `9420`)*:
   - If you already run `agent-server`, simply add `~/accordbible/agentic-workspace` to your existing server's workspace list—no second server is needed.

---

## Step 1: Start the Standalone AccordBible Agent Server

On your host Mac, Linux PC, or cloud VM (with Go 1.23+ and at least one signed-in AI CLI installed: `agy`, `claude`, `grok`, or `codex`):

```bash
git clone https://github.com/accordbible/agents.git
cd agents
make build
./server/bin/accordbible-agent-server --generate-token
```

Or with a fixed token and custom port:

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

On first run, `accordbible-agent-server` automatically initializes `~/accordbible/agentic-workspace/` (including `.agents/`, `.claude/`, `.codex/`, `.grok/`, `.cursor/`, `preferences/`, `studies/`, `images/`, `notes/`, `export/`, and `bibles/`), syncs Bible databases into `~/accordbible/data/`, and prints a **`Pairing URI:`** (`agentapp://connect?...`).

---

## Step 2: Connect AccordBible Desktop

1. Open **AccordBible Desktop → Settings (gear icon) → AccordBible Agents**.
2. Switch from **Local CLI** to **Remote Agent Server**.
3. **Fastest option:** Paste the **`Pairing URI:`** (`agentapp://connect?url=...&token=...`) into **Paste Pairing URI** and click **Import URI**.
4. **Manual option:** Enter:
   - **Remote Agent Server URL:** e.g. `http://192.168.1.50:33378` (LAN), `http://100.x.y.z:33378` (Tailscale), or `https://agent.yourdomain.com`
   - **Remote Agent Token:** matching `ACCORDBIBLE_AGENT_SERVER_TOKEN`
   - Click **Test & Load** to verify the connection and select a **Remote Workspace** (auto-defaults to `accordbible`).
5. Click **Save**, then open the **AccordBible Agents** tab.

---

## How It Works

| Responsibility | Where It Runs | Notes |
|---|---|---|
| **Offline Bible Study & Tools** | **Desktop App** | Local SQLite databases in `~/accordbible/data/` work fully offline. |
| **AI CLI Agents** (`agy`, `claude`, `grok`, `codex`) | **Remote Agent Server** | Streams live thinking, tool calls, and replies over `/events` WebSocket + `POST /api/workspaces/:ws/chat/stream` with process-group cancellation (`POST /chat/cancel`). |
| **Fast `/` Lookups** (`/bible`, `/commentary`, etc.) | **Remote Agent Server** | Calls `POST /api/workspaces/:ws/lookup` on `accordbible-agent-server` (and automatically falls through to the remote CLI if connected to a generic server without `/lookup`). |
| **Workspace Files (`studies/`, `preferences/`, `images/`, etc.)** | **Remote / Local Toggle** | The `Saved studies` drawer browses, reads, edits, renames, deletes, and exports remote workspace files, with a **Remote / Local** toggle in the header to switch back to your local `~/accordbible/agentic-workspace/`. |
| **Smart Reply Links** | **Hybrid** | Clicking scripture references jumps straight to the local Bible pane; clicking `.md` studies or images opens them directly from the remote workspace reader. |
