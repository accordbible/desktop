package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVisualsSQLite(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	dataDir := filepath.Join(home, "accordbible", "data")
	if _, err := os.Stat(filepath.Join(dataDir, "infographics.sqlite")); err != nil {
		t.Skip("infographics.sqlite not installed")
	}
	infos := ListInfographics(dataDir, "en", "en", "", 0)
	if len(infos) != 350 {
		t.Fatalf("expected 350 infographics, got %d", len(infos))
	}
	// Genesis 1:26 should return specific infographic first, plus Book at a Glance (priority 3)
	g1 := FindInfographicsByBCV(dataDir, "en", "en", 1, 1, 26)
	if len(g1) < 2 {
		t.Fatalf("expected >=2 infographics for Gen 1:26, got %d", len(g1))
	}
	if g1[0].Priority != 1 {
		t.Fatalf("expected primary priority 1 first for Gen 1:26, got %+v", g1[0])
	}
	hasGlance := false
	for _, it := range g1 {
		if it.ID == "001_000_000" && it.Priority == 3 {
			hasGlance = true
		}
	}
	if !hasGlance {
		t.Fatalf("expected Genesis Book at a Glance (001_000_000) in Gen 1:26 sync results")
	}

	// Atlas: 164 maps + range sync (e.g. 1 Sam 15 should match 1 Sam 11-31 map!)
	maps := ListAtlasMaps(dataDir, "tc", "tc", "", 0)
	if len(maps) != 164 {
		t.Fatalf("expected 164 atlas maps, got %d", len(maps))
	}
	sam15 := FindAtlasMapsByBCV(dataDir, "en", "en", 9, 15, 1)
	if len(sam15) == 0 {
		t.Fatalf("expected atlas map range sync for 1 Sam 15 (within 1 Sam 11-31)")
	}
	foundRange := false
	for _, m := range sam15 {
		if m.ID == "009_011_001" {
			foundRange = true
			if len(m.Stops) == 0 || m.Stops[0].BLID == "" {
				t.Fatalf("expected stops with BLID on 009_011_001, got %+v", m.Stops)
			}
		}
	}
	if !foundRange {
		t.Fatalf("expected 009_011_001 (1 Sam 11-31) to match 1 Sam 15, got %v", sam15)
	}
}
