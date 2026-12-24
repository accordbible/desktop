package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/accordbible/desktop/internal/config"
	"github.com/gorilla/websocket"
)

func TestDesktopUnifiedRemoteAgentClient(t *testing.T) {
	var (
		mu         sync.Mutex
		savedFiles = map[string]string{"studies/romans8.md": "# Romans 8 Study\n"}
		wsClients  = map[*websocket.Conn]struct{}{}
		cleared    bool
		cancelled  bool
	)

	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			auth := r.Header.Get("Authorization")
			qTok := r.URL.Query().Get("token")
			if auth != "Bearer secret-tok" && qTok != "secret-tok" {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
		}

		switch {
		case r.URL.Path == "/events":
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			mu.Lock()
			wsClients[conn] = struct{}{}
			mu.Unlock()
			defer func() {
				mu.Lock()
				delete(wsClients, conn)
				mu.Unlock()
				conn.Close()
			}()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		case r.URL.Path == "/api/server":
			writeJSON(w, http.StatusOK, map[string]any{
				"name":    "AccordBible Test Server",
				"version": "0.1.0",
				"backends": []map[string]any{
					{"id": "agy", "label": "Antigravity", "available": true},
					{"id": "claude", "label": "Claude Code", "available": true},
				},
				"workspaces": []map[string]any{
					{"id": "accordbible", "name": "AccordBible", "icon": "📖"},
				},
			})
		case r.URL.Path == "/api/workspaces/accordbible/backends":
			writeJSON(w, http.StatusOK, []map[string]any{
				{"id": "agy", "label": "Antigravity", "available": true},
				{"id": "claude", "label": "Claude Code", "available": true},
			})
		case r.URL.Path == "/api/workspaces/accordbible/catalog":
			writeJSON(w, http.StatusOK, map[string]any{
				"backend":  "claude",
				"personas": []map[string]string{{"name": "Biblical Scholar", "description": "Exegesis"}},
				"skills":   []string{"Auto", "bible"},
				"commands": []string{"bible", "devotion"},
			})
		case r.URL.Path == "/api/workspaces/accordbible/lookup" && r.Method == http.MethodPost:
			var body struct {
				Query string `json:"query"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if strings.HasPrefix(body.Query, "/bible") {
				writeJSON(w, http.StatusOK, map[string]any{"direct": true, "text": "John 3:16 — For God so loved the world"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"direct": false, "text": ""})
		case r.URL.Path == "/api/workspaces/accordbible/files":
			writeJSON(w, http.StatusOK, map[string]any{
				"workspaceId": "accordbible",
				"nodes": []map[string]any{
					{
						"id":    "studies",
						"label": "studies",
						"dir":   true,
						"children": []map[string]any{
							{"id": "studies/romans8.md", "label": "romans8.md", "dir": false},
						},
					},
				},
			})
		case r.URL.Path == "/api/workspaces/accordbible/file" && r.Method == http.MethodGet:
			p := r.URL.Query().Get("path")
			mu.Lock()
			content, ok := savedFiles[p]
			mu.Unlock()
			if !ok {
				http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"path": p,
				"name": filepath.Base(p),
				"kind": "markdown",
				"text": content,
			})
		case r.URL.Path == "/api/workspaces/accordbible/file" && r.Method == http.MethodPut:
			var body struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			savedFiles[body.Path] = body.Content
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": body.Path})
		case r.URL.Path == "/api/workspaces/accordbible/chat/stream":
			var body struct {
				StreamID string `json:"streamId"`
				Prompt   string `json:"prompt"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			for c := range wsClients {
				_ = c.WriteJSON(map[string]any{
					"event": "workspace:event",
					"payload": map[string]any{
						"workspaceId": "accordbible",
						"tabId":       "desktop",
						"streamId":    body.StreamID,
						"kind":        "text",
						"content":     "Echo: " + body.Prompt,
					},
				})
				_ = c.WriteJSON(map[string]any{
					"event": "workspace:event",
					"payload": map[string]any{
						"workspaceId": "accordbible",
						"tabId":       "desktop",
						"streamId":    body.StreamID,
						"kind":        "done",
						"content":     "",
					},
				})
			}
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case r.URL.Path == "/api/workspaces/accordbible/chat/cancel":
			mu.Lock()
			cancelled = true
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		case r.URL.Path == "/api/workspaces/accordbible/chat/clear":
			mu.Lock()
			cleared = true
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()

	baseDir := t.TempDir()
	localStudyDir := filepath.Join(baseDir, "agentic-workspace", "studies")
	if err := os.MkdirAll(localStudyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(localStudyDir, "offline_local.md"), []byte("# Local Study"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Manager{
		UserDir:      baseDir,
		DataDir:      filepath.Join(baseDir, "data"),
		SettingsPath: filepath.Join(baseDir, "settings.json"),
	}
	s := config.DefaultUserSettings()
	s.AgentMode = "remote"
	s.RemoteAgentURL = mock.URL
	s.RemoteAgentToken = "secret-tok"
	s.RemoteAgentWorkspace = "accordbible"
	if err := cfg.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	app := &App{cfg: cfg}

	// 1. Server info & workspace discovery
	info, err := app.GetRemoteServerInfo(mock.URL, "secret-tok")
	if err != nil || info.Name != "AccordBible Test Server" || len(info.Workspaces) != 1 {
		t.Fatalf("GetRemoteServerInfo = %+v %v", info, err)
	}

	// 2. Backends, Catalog, and Lookup
	backends := app.GetAgentBackends()
	if len(backends) != 2 || !backends[0].Available {
		t.Fatalf("GetAgentBackends = %+v", backends)
	}
	cat := app.GetAgentCatalog("claude")
	if len(cat.Personas) == 0 || cat.Personas[0].Name != "Biblical Scholar" {
		t.Fatalf("GetAgentCatalog = %+v", cat)
	}
	gotLookup := app.RunAgentLookup("/bible John 3:16")
	if !gotLookup.Direct || !strings.Contains(gotLookup.Text, "John 3:16") {
		t.Fatalf("remote RunAgentLookup(/bible) = %+v", gotLookup)
	}
	missLookup := app.RunAgentLookup("/sermon John 3:16")
	if missLookup.Direct {
		t.Fatalf("expected non-lookup command to fall through, got %+v", missLookup)
	}

	// 3. Remote workspace file tree, read, save, and link resolution
	tree := app.ListWorkspaceFiles()
	if len(tree) != 1 || tree[0].ID != "studies" || len(tree[0].Children) != 1 || tree[0].Children[0].ID != "studies/romans8.md" {
		t.Fatalf("remote ListWorkspaceFiles = %+v", tree)
	}
	doc, err := app.ReadWorkspaceFile("studies/romans8.md")
	if err != nil || !strings.Contains(doc.Text, "Romans 8 Study") {
		t.Fatalf("remote ReadWorkspaceFile = %+v %v", doc, err)
	}
	if err := app.SaveWorkspaceFile("studies/new.md", "# Saved Remotely"); err != nil {
		t.Fatalf("remote SaveWorkspaceFile: %v", err)
	}
	link, err := app.ResolveAgentLink("studies/romans8.md", "Romans 8:1 Study")
	if err != nil || link.Kind != "file" || !strings.Contains(link.Text, "Romans 8 Study") {
		t.Fatalf("remote ResolveAgentLink(verse-labeled file) = %+v %v", link, err)
	}
	refLink, err := app.ResolveAgentLink("", "John 3:16")
	if err != nil || refLink.Kind != "bible" || refLink.Book != 43 || refLink.Chapter != 3 || refLink.Verse != 16 {
		t.Fatalf("ResolveAgentLink(scripture) = %+v %v", refLink, err)
	}

	// 4. Local vs remote file source toggle
	app.SetWorkspaceFileSource("local")
	localTree := app.ListWorkspaceFiles()
	if len(localTree) != 1 || localTree[0].Children[0].ID != "studies/offline_local.md" {
		t.Fatalf("local ListWorkspaceFiles = %+v", localTree)
	}
	app.SetWorkspaceFileSource("remote")

	// 5. Cancel & Clear
	app.remoteCancelChat(mock.URL, "secret-tok", "accordbible")
	app.remoteClearSession(mock.URL, "secret-tok", "accordbible", "claude")
	mu.Lock()
	if !cancelled || !cleared {
		t.Fatalf("expected cancelled=%v cleared=%v both true", cancelled, cleared)
	}
	mu.Unlock()
}
