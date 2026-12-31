package ai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAzureAndOllamaRemoteStreaming(t *testing.T) {
	// 1. Mock Azure OpenAI SSE server
	var gotAzureKey, gotAzurePath string
	azureSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAzureKey = r.Header.Get("api-key")
		gotAzurePath = r.URL.RequestURI()
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"Grace "}}]}`)
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"and peace"}}]}`)
		fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer azureSrv.Close()

	client := NewClient()
	var azureOut strings.Builder
	full, err := client.StreamChat(context.Background(), StreamRequest{
		Backend:    "azure",
		Endpoint:   azureSrv.URL,
		Deployment: "gpt-4o",
		APIVersion: "2024-10-21",
		APIKey:     "az-secret-123",
		Messages:   []Message{{Role: "user", Content: "Hi"}},
	}, func(c string) { azureOut.WriteString(c) })
	if err != nil {
		t.Fatalf("azure stream failed: %v", err)
	}
	if full != "Grace and peace" || azureOut.String() != "Grace and peace" {
		t.Fatalf("unexpected azure output: %q", full)
	}
	if gotAzureKey != "az-secret-123" || !strings.Contains(gotAzurePath, "/openai/deployments/gpt-4o/chat/completions?api-version=2024-10-21") {
		t.Fatalf("unexpected azure request: key=%q path=%q", gotAzureKey, gotAzurePath)
	}

	// 2. Mock Ollama Remote server (chat + /api/tags)
	var gotOllamaAuth string
	ollamaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotOllamaAuth = r.Header.Get("Authorization")
		if r.URL.Path == "/api/tags" {
			fmt.Fprintln(w, `{"models":[{"name":"llama3.2"},{"name":"qwen2.5:14b"}]}`)
			return
		}
		fmt.Fprintln(w, `{"message":{"content":"Shalom"}}`)
	}))
	defer ollamaSrv.Close()

	models, err := ListOllamaModels(context.Background(), ollamaSrv.URL, "ollama-key-xyz")
	if err != nil || len(models) != 2 || models[0] != "llama3.2" {
		t.Fatalf("unexpected ollama models: %v (err=%v)", models, err)
	}
	if gotOllamaAuth != "Bearer ollama-key-xyz" {
		t.Fatalf("expected Bearer auth header, got %q", gotOllamaAuth)
	}

	out, err := client.StreamChat(context.Background(), StreamRequest{
		Backend:  "ollama_remote",
		Endpoint: ollamaSrv.URL,
		APIKey:   "ollama-key-xyz",
		Model:    "llama3.2",
		Messages: []Message{{Role: "user", Content: "Hi"}},
	}, func(string) {})
	if err != nil || out != "Shalom" {
		t.Fatalf("unexpected ollama remote output: %q (err=%v)", out, err)
	}
}
