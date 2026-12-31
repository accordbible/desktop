package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTaxonomiesAndDirectSpeech(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	collPath := filepath.Join(home, "accordbible", "data", "collections.sqlite")
	if _, err := os.Stat(collPath); err != nil {
		t.Skipf("collections.sqlite not found at %s", collPath)
	}

	allTax := ListTaxonomies(collPath, "en", "all", "")
	if len(allTax) != 273 {
		t.Fatalf("expected 273 taxonomies, got %d", len(allTax))
	}
	miracles := ListTaxonomies(collPath, "tc", "miracle", "")
	if len(miracles) != 60 {
		t.Fatalf("expected 60 miracles, got %d", len(miracles))
	}
	// Scope lookup on Genesis 3:15 should find Messianic Prophecy PRO_001
	gen3 := FindTaxonomiesByScope(collPath, "en", 1, 3, 15)
	if len(gen3) == 0 || gen3[0].Kind != "prophecy" {
		t.Fatalf("expected prophecy for Gen 3:15, got %+v", gen3)
	}
	// Direct speech facets & scope lookup
	facets := GetDirectSpeechFacets(collPath, "en")
	if facets.Total < 4000 || len(facets.Speakers) < 20 || len(facets.Genres) < 8 {
		t.Fatalf("unexpected direct speech facets: total=%d speakers=%d genres=%d", facets.Total, len(facets.Speakers), len(facets.Genres))
	}
	gen1Speech := ListDirectSpeech(collPath, "en", "", "", "", 1, 1, 50)
	if len(gen1Speech) == 0 || gen1Speech[0].Speaker != "God" || gen1Speech[0].ABEID == "" {
		t.Fatalf("unexpected Gen 1 direct speech: %+v", gen1Speech)
	}
}
