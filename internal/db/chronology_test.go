package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChronologySQLite(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	dataDir := filepath.Join(home, "accordbible", "data")
	if _, err := os.Stat(filepath.Join(dataDir, "chronology.sqlite")); err != nil {
		t.Skip("chronology.sqlite not installed")
	}

	meta := FetchChronologyMeta(dataDir, "eng")
	if !meta.Available || meta.Total != 138 {
		t.Fatalf("expected 138 en events, got available=%v total=%d", meta.Available, meta.Total)
	}
	if len(meta.Eras) < 15 {
		t.Fatalf("expected >=15 eras, got %d", len(meta.Eras))
	}

	lxxEvents, ok := FetchChronologyEvents(dataDir, "en", "", "LXX", "", "")
	if !ok || len(lxxEvents) != 12 {
		t.Fatalf("expected 12 LXX events, got ok=%v len=%d", ok, len(lxxEvents))
	}

	ntTC, ok := FetchChronologyEvents(dataDir, "tc", "", "NT", "", "")
	if !ok || len(ntTC) != 55 {
		t.Fatalf("expected 55 tc NT events, got ok=%v len=%d", ok, len(ntTC))
	}

	books := ListBookTimelines(dataDir, "sc")
	if len(books) != 66 {
		t.Fatalf("expected 66 sc book timelines, got %d", len(books))
	}

	acts, ok := FetchBookTimeline(dataDir, "en", 44)
	if !ok || acts == nil || len(acts.Rows) == 0 {
		t.Fatalf("expected Acts book timeline with rows, got ok=%v", ok)
	}
	if !acts.HasImage || acts.ImageURL != "/timelines/books/en/44_Acts.png" {
		t.Fatalf("expected Acts infographic at /timelines/books/en/44_Acts.png, got hasImage=%v url=%q", acts.HasImage, acts.ImageURL)
	}
}
