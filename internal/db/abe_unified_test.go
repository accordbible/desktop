package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/accordbible/desktop/internal/parser"
)

func TestABEUnifiedLocationsPeopleAndIndexes(t *testing.T) {
	home, _ := os.UserHomeDir()
	dataDir := filepath.Join(home, "accordbible", "data")
	if _, err := os.Stat(ABEIndexPath(dataDir)); err != nil {
		t.Skip("abe_index.sqlite not installed")
	}

	locs := ListABELocations(dataDir, "eng")
	if len(locs) < 1000 {
		t.Fatalf("expected >=1000 ABE locations, got %d", len(locs))
	}

	// Both ABE* and legacy BL* resolve cleanly to coordinates
	pins := FetchABELocationPoints(dataDir, "eng", []string{"BL1", locs[0].ID})
	if len(pins) == 0 {
		t.Fatalf("FetchABELocationPoints returned no pins")
	}

	// Passage-based location lookup (Genesis 20:1)
	ids := ABELocationIDsForRefs(dataDir, []parser.VerseRef{{Book: 1, Chapter: 20, Verse: 1}})
	if len(ids) == 0 {
		t.Fatalf("ABELocationIDsForRefs(Gen 20:1) returned empty")
	}

	// People & Family Graph with v7 names + ABE IDs
	people := ListABEPeople(dataDir, "eng")
	if len(people) < 3000 {
		t.Fatalf("expected >=3000 people, got %d", len(people))
	}
	linked := 0
	for _, p := range people {
		if p.AbeID != "" {
			linked++
		}
	}
	if linked < 3000 {
		t.Fatalf("expected >=3000 people linked to ABE IDs, got %d", linked)
	}

	// David (BP994) family graph
	g := FetchABEFamilyGraph(dataDir, "eng", 994)
	if g.Name == "" || g.AbeID == "" || len(g.Children) == 0 {
		t.Fatalf("FetchABEFamilyGraph(994) unexpected: %+v", g)
	}

	// Scope people graph (Genesis 12)
	sg := FetchABEScopePeopleGraph(dataDir, "eng", 1, 12)
	if len(sg.People) == 0 {
		t.Fatalf("FetchABEScopePeopleGraph(Gen 12) returned no people")
	}

	// IndexEntryRefs for BP*, BL*, and ABE*
	if refs, ok, _ := ABEIndexEntryRefs(dataDir, "BP994", 10); !ok || len(refs) == 0 {
		t.Fatalf("ABEIndexEntryRefs(BP994) failed: ok=%v len=%d", ok, len(refs))
	}
	if refs, ok, _ := ABEIndexEntryRefs(dataDir, g.AbeID, 10); !ok || len(refs) == 0 {
		t.Fatalf("ABEIndexEntryRefs(%s) failed: ok=%v len=%d", g.AbeID, ok, len(refs))
	}

	// Scope chips & verse indexes
	chips := FetchABEScopeChips(dataDir, "eng", 1, 12)
	if len(chips["people"]) == 0 || len(chips["locations"]) == 0 {
		t.Fatalf("FetchABEScopeChips(Gen 12) missing people or locations: %+v", chips)
	}

	// Curated Topics (60 topics, 600 ranked verses, cross-topic links, passage sync)
	topics := ListABECuratedTopics(dataDir, "eng", "", "")
	if len(topics) != 60 {
		t.Fatalf("expected 60 curated topics, got %d", len(topics))
	}
	td := GetABECuratedTopic(dataDir, "eng", "", "god_character")
	if td == nil || len(td.Verses) != 10 || len(td.Related) == 0 {
		t.Fatalf("GetABECuratedTopic(god_character) unexpected: %+v", td)
	}
	scopeTopics := FindABECuratedTopicsByScope(dataDir, "eng", 2, 34, 6)
	if len(scopeTopics) == 0 {
		t.Fatalf("FindABECuratedTopicsByScope(Exod 34:6) returned empty")
	}
}
