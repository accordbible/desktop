package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/accordbible/desktop/internal/ai"
	"github.com/gorilla/websocket"
)

const desktopRemoteTabID = "desktop"

// RemoteWorkspaceSummary matches GET /api/server from accordbible/agents and
// remote-agent-server-client-app.
type RemoteWorkspaceSummary struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Icon           string   `json:"icon"`
	Color          string   `json:"color"`
	DefaultBackend string   `json:"defaultBackend,omitempty"`
	ReadOnly       bool     `json:"readOnly"`
	WildcardRoots  bool     `json:"wildcardRoots"`
	Roots          []string `json:"roots"`
}

// RemoteServerInfo matches GET /api/server.
type RemoteServerInfo struct {
	Name       string                   `json:"name"`
	Version    string                   `json:"version"`
	Backends   []ai.AgentBackend        `json:"backends"`
	Workspaces []RemoteWorkspaceSummary `json:"workspaces"`
}

type remoteTreeNode struct {
	ID       string           `json:"id"`
	Label    string           `json:"label"`
	Dir      bool             `json:"dir"`
	Name     string           `json:"name"`
	Path     string           `json:"path"`
	IsDir    bool             `json:"isDir"`
	ReadOnly bool             `json:"readOnly,omitempty"`
	Children []remoteTreeNode `json:"children,omitempty"`
}

type remoteTreeResponse struct {
	WorkspaceID string           `json:"workspaceId"`
	RootPath    string           `json:"rootPath,omitempty"`
	ReadOnly    bool             `json:"readOnly,omitempty"`
	Nodes       []remoteTreeNode `json:"nodes"`
}

type remoteFileDoc struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Text     string `json:"text,omitempty"`
	DataURL  string `json:"dataUrl,omitempty"`
	Content  string `json:"content,omitempty"`
	Size     int64  `json:"size,omitempty"`
	ModTime  int64  `json:"modTime,omitempty"`
	ReadOnly bool   `json:"readOnly,omitempty"`
	RawURL   string `json:"rawUrl,omitempty"`
}

func (a *App) isRemoteAgentMode() bool {
	return strings.TrimSpace(a.cfg.GetSettings().AgentMode) == "remote"
}

func (a *App) hasRemoteAgent() (baseURL, token, workspace string) {
	if !a.isRemoteAgentMode() {
		return "", "", ""
	}
	s := a.cfg.GetSettings()
	baseURL = strings.TrimRight(strings.TrimSpace(s.RemoteAgentURL), "/")
	if baseURL != "" && !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	token = strings.TrimSpace(s.RemoteAgentToken)
	workspace = strings.TrimSpace(s.RemoteAgentWorkspace)
	return baseURL, token, workspace
}

func remoteHTTPJSON[T any](ctx context.Context, timeout time.Duration, method, baseURL, token, path string, bodyObj any) (T, error) {
	var zero T
	var bodyReader io.Reader
	if bodyObj != nil {
		payload, err := json.Marshal(bodyObj)
		if err != nil {
			return zero, err
		}
		bodyReader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(baseURL, "/")+path, bodyReader)
	if err != nil {
		return zero, err
	}
	if bodyObj != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return zero, err
	}
	if resp.StatusCode >= 400 {
		var errEnv struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &errEnv) == nil && strings.TrimSpace(errEnv.Error) != "" {
			return zero, fmt.Errorf("%s", errEnv.Error)
		}
		return zero, fmt.Errorf("remote server HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return zero, nil
	}
	if err := json.Unmarshal(raw, &zero); err != nil {
		return zero, fmt.Errorf("invalid remote response (%d): %w", resp.StatusCode, err)
	}
	return zero, nil
}

func remoteHTTPBytes(ctx context.Context, timeout time.Duration, baseURL, token, path string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+path, nil)
	if err != nil {
		return nil, "", err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 24<<20))
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode >= 400 {
		return nil, "", fmt.Errorf("remote file HTTP %d", resp.StatusCode)
	}
	return raw, resp.Header.Get("Content-Type"), nil
}

func remoteEventsWSURL(baseURL, token string) (string, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		u.Scheme = "wss"
	default:
		u.Scheme = "ws"
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/events"
	if token != "" {
		q := u.Query()
		q.Set("token", token)
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

// GetRemoteServerInfo connects to an accordbible/agents or remote-agent-server-client-app
// server and returns its metadata, available CLIs, and exposed workspaces.
func (a *App) GetRemoteServerInfo(baseURL, token string) (RemoteServerInfo, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL != "" && !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "http://" + baseURL
	}
	token = strings.TrimSpace(token)
	if baseURL == "" {
		return RemoteServerInfo{}, fmt.Errorf("remote server URL is empty")
	}
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	return remoteHTTPJSON[RemoteServerInfo](ctx, 10*time.Second, http.MethodGet, baseURL, token, "/api/server", nil)
}

func (a *App) resolveRemoteWorkspace(ctx context.Context, baseURL, token, preferred string) string {
	if p := strings.TrimSpace(preferred); p != "" {
		return p
	}
	info, err := remoteHTTPJSON[RemoteServerInfo](ctx, 8*time.Second, http.MethodGet, baseURL, token, "/api/server", nil)
	if err == nil && len(info.Workspaces) > 0 {
		for _, ws := range info.Workspaces {
			if ws.ID == "accordbible" {
				return ws.ID
			}
		}
		return info.Workspaces[0].ID
	}
	return "accordbible"
}

func (a *App) remoteGetBackends(ctx context.Context, baseURL, token, ws string) ([]ai.AgentBackend, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/backends", url.PathEscape(wsID))
	return remoteHTTPJSON[[]ai.AgentBackend](ctx, 8*time.Second, http.MethodGet, baseURL, token, path, nil)
}

func (a *App) remoteGetCatalog(ctx context.Context, baseURL, token, ws, backend string) (ai.AgentCatalog, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/catalog?backend=%s", url.PathEscape(wsID), url.QueryEscape(backend))
	return remoteHTTPJSON[ai.AgentCatalog](ctx, 8*time.Second, http.MethodGet, baseURL, token, path, nil)
}

func (a *App) remoteRunLookup(ctx context.Context, baseURL, token, ws, query string) (ai.AgentLookup, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/lookup", url.PathEscape(wsID))
	return remoteHTTPJSON[ai.AgentLookup](ctx, 60*time.Second, http.MethodPost, baseURL, token, path, map[string]string{
		"query": query,
	})
}

func (a *App) remoteCancelChat(baseURL, token, ws string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/chat/cancel", url.PathEscape(wsID))
	_, _ = remoteHTTPJSON[map[string]any](ctx, 5*time.Second, http.MethodPost, baseURL, token, path, map[string]string{
		"tabId": desktopRemoteTabID,
	})
}

func (a *App) remoteClearSession(baseURL, token, ws, backend string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/chat/clear", url.PathEscape(wsID))
	_, _ = remoteHTTPJSON[map[string]any](ctx, 5*time.Second, http.MethodPost, baseURL, token, path, map[string]string{
		"tabId":   desktopRemoteTabID,
		"backend": backend,
	})
}

func (a *App) streamRemoteAgent(streamID, baseURL, token, ws, backend, prompt, persona, skill string) error {
	wsURL, err := remoteEventsWSURL(baseURL, token)
	if err != nil {
		return err
	}
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	a.remoteCancelMu.Lock()
	if a.remoteCancel != nil {
		a.remoteCancel()
	}
	a.remoteCancel = cancel
	a.remoteCancelMu.Unlock()
	defer func() {
		cancel()
		a.remoteCancelMu.Lock()
		a.remoteCancel = nil
		a.remoteCancelMu.Unlock()
	}()

	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)

	headers := http.Header{}
	if token != "" {
		headers.Set("Authorization", "Bearer "+token)
	}
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		errStr := fmt.Sprintf("Remote Agent connection failed: %v", err)
		a.emitEvent("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": errStr})
		return err
	}
	defer conn.Close()

	var sawDone atomic.Bool
	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		for {
			var msg struct {
				Event   string `json:"event"`
				Payload *struct {
					StreamID string `json:"streamId"`
					ID       string `json:"id"`
					Kind     string `json:"kind"`
					Content  string `json:"content"`
				} `json:"payload"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			if msg.Event != "workspace:event" || msg.Payload == nil {
				continue
			}
			evID := msg.Payload.StreamID
			if evID == "" {
				evID = msg.Payload.ID
			}
			if evID != streamID {
				continue
			}
			if msg.Payload.Kind == "done" {
				sawDone.Store(true)
			}
			a.emitEvent("workspace:event", map[string]string{
				"id":      streamID,
				"kind":    msg.Payload.Kind,
				"content": msg.Payload.Content,
			})
			if msg.Payload.Kind == "done" {
				return
			}
		}
	}()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	path := fmt.Sprintf("/api/workspaces/%s/chat/stream", url.PathEscape(wsID))
	_, rpcErr := remoteHTTPJSON[map[string]any](ctx, 0, http.MethodPost, baseURL, token, path, map[string]string{
		"streamId": streamID,
		"tabId":    desktopRemoteTabID,
		"backend":  backend,
		"prompt":   prompt,
		"persona":  persona,
		"skill":    skill,
	})
	if rpcErr != nil {
		if !sawDone.Swap(true) {
			a.emitEvent("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": rpcErr.Error()})
		}
		return rpcErr
	}
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
	case <-ctx.Done():
	}
	if !sawDone.Swap(true) {
		a.emitEvent("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": ""})
	}
	return nil
}

func convertRemoteTreeNodes(nodes []remoteTreeNode) []WorkspaceNode {
	if len(nodes) == 0 {
		return []WorkspaceNode{}
	}
	out := make([]WorkspaceNode, 0, len(nodes))
	for _, n := range nodes {
		id := n.ID
		if id == "" {
			id = n.Path
		}
		label := n.Label
		if label == "" {
			label = n.Name
		}
		if label == "" {
			label = filepath.Base(id)
		}
		isDir := n.Dir || n.IsDir
		item := WorkspaceNode{
			ID:    id,
			Label: label,
			Dir:   isDir,
		}
		if isDir {
			item.Children = convertRemoteTreeNodes(n.Children)
		}
		out = append(out, item)
	}
	return out
}

func (a *App) remoteListWorkspaceFiles(ctx context.Context, baseURL, token, ws string) ([]WorkspaceNode, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/files", url.PathEscape(wsID))
	tree, err := remoteHTTPJSON[remoteTreeResponse](ctx, 15*time.Second, http.MethodGet, baseURL, token, path, nil)
	if err != nil {
		return nil, err
	}
	return convertRemoteTreeNodes(tree.Nodes), nil
}

func normalizeRemoteRelPath(href string) string {
	s := strings.TrimSpace(href)
	s = strings.Trim(s, `"'`)
	if strings.HasPrefix(strings.ToLower(s), "file://") {
		if u, err := url.Parse(s); err == nil && u.Path != "" {
			s = u.Path
		}
	} else if idx := strings.IndexAny(s, "?#"); idx >= 0 {
		s = s[:idx]
	}
	if dec, err := url.PathUnescape(s); err == nil {
		s = dec
	}
	s = strings.TrimPrefix(s, "./")
	return s
}

func (a *App) remoteReadWorkspaceFile(ctx context.Context, baseURL, token, ws, rel string) (WorkspaceDoc, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	cleanRel := normalizeRemoteRelPath(rel)
	path := fmt.Sprintf("/api/workspaces/%s/file?path=%s", url.PathEscape(wsID), url.QueryEscape(cleanRel))
	doc, err := remoteHTTPJSON[remoteFileDoc](ctx, 15*time.Second, http.MethodGet, baseURL, token, path, nil)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	out := WorkspaceDoc{
		Name: doc.Name,
		Path: doc.Path,
	}
	lower := strings.ToLower(doc.Name)
	if doc.Kind == "image" || strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".webp") || strings.HasSuffix(lower, ".gif") {
		if strings.TrimSpace(doc.DataURL) != "" {
			out.Kind = "image"
			out.Image = doc.DataURL
			return out, nil
		}
		rawPath := fmt.Sprintf("/api/workspaces/%s/raw?path=%s", url.PathEscape(wsID), url.QueryEscape(doc.Path))
		rawBytes, ctype, rerr := remoteHTTPBytes(ctx, 20*time.Second, baseURL, token, rawPath)
		if rerr != nil {
			return WorkspaceDoc{}, rerr
		}
		if ctype == "" {
			ctype = http.DetectContentType(rawBytes)
		}
		out.Kind = "image"
		out.Image = "data:" + ctype + ";base64," + base64.StdEncoding.EncodeToString(rawBytes)
		return out, nil
	}
	if strings.HasSuffix(lower, ".docx") {
		out.Kind = "docx"
		return out, nil
	}
	out.Kind = "md"
	if doc.Text != "" {
		out.Text = doc.Text
	} else {
		out.Text = doc.Content
	}
	return out, nil
}

func (a *App) remoteSaveWorkspaceFile(ctx context.Context, baseURL, token, ws, rel, content string) error {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/file", url.PathEscape(wsID))
	_, err := remoteHTTPJSON[map[string]any](ctx, 15*time.Second, http.MethodPut, baseURL, token, path, map[string]any{
		"path":            rel,
		"content":         content,
		"expectedModTime": 0,
	})
	return err
}

func (a *App) remoteDeleteWorkspaceFile(ctx context.Context, baseURL, token, ws, rel string) error {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/file?path=%s", url.PathEscape(wsID), url.QueryEscape(rel))
	_, err := remoteHTTPJSON[map[string]any](ctx, 15*time.Second, http.MethodDelete, baseURL, token, path, nil)
	return err
}

func (a *App) remoteRenameWorkspaceFile(ctx context.Context, baseURL, token, ws, oldRel, newRel string) (string, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	path := fmt.Sprintf("/api/workspaces/%s/file/rename", url.PathEscape(wsID))
	res, err := remoteHTTPJSON[struct {
		OK   bool   `json:"ok"`
		Path string `json:"path"`
	}](ctx, 15*time.Second, http.MethodPost, baseURL, token, path, map[string]string{
		"oldPath": oldRel,
		"newPath": newRel,
	})
	if err != nil {
		return "", err
	}
	if res.Path != "" {
		return res.Path, nil
	}
	return newRel, nil
}

func (a *App) remoteExportWorkspaceFile(ctx context.Context, baseURL, token, ws, rel string) (string, error) {
	wsID := a.resolveRemoteWorkspace(ctx, baseURL, token, ws)
	cleanRel := normalizeRemoteRelPath(rel)
	rawPath := fmt.Sprintf("/api/workspaces/%s/raw?path=%s&download=1", url.PathEscape(wsID), url.QueryEscape(cleanRel))
	data, _, err := remoteHTTPBytes(ctx, 30*time.Second, baseURL, token, rawPath)
	if err != nil {
		return "", err
	}
	path, err := a.saveFileDialog("", "", filepath.Base(cleanRel))
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}
