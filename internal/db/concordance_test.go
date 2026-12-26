package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLookupConcordance(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	dataDir := filepath.Join(home, "accordbible", "data")
	if _, err := os.Stat(filepath.Join(dataDir, "concordance", "ABT.concordance")); err != nil {
		t.Skip("ABT.concordance not installed")
	}
	if html := LookupConcordance(dataDir, "en", "info"); html != "" {
		t.Fatalf("expected info entry to be ignored, got %q", html)
	}
	if html := LookupConcordance(dataDir, "en", "grace"); !strings.Contains(html, "ABGL") && !strings.Contains(html, "charis") {
		t.Fatalf("expected grace concordance entry, got %q", html)
	}
	if html := LookupConcordance(dataDir, "tc", "恩典"); !strings.Contains(html, "ABGL") {
		t.Fatalf("expected TC 恩典 concordance entry, got %q", html)
	}
	if html := LookupConcordance(dataDir, "sc", "恩典"); !strings.Contains(html, "ABGL") {
		t.Fatalf("expected SC 恩典 concordance entry, got %q", html)
	}
}
