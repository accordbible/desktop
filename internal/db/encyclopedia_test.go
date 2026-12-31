package db

import (
	"os"
	"strings"
	"testing"
)

func TestABEEncyclopedia(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	dataDir := home + "/accordbible/data"
	if _, err := os.Stat(ABEIndexPath(dataDir)); err != nil {
		t.Skip("abe_index.sqlite not installed")
	}
	cats := ListABECategories(dataDir, "en")
	if len(cats) < 5 {
		t.Fatalf("expected >= 5 ABE categories, got %d", len(cats))
	}
	// English headword search
	hits := SearchABE(dataDir, "en", "Abraham", "", false, 0, 10)
	if len(hits) == 0 || !strings.EqualFold(hits[0].HeadwordEN, "Abraham") {
		t.Fatalf("expected Abraham first, got %+v", hits)
	}
	// Traditional Chinese headword search
	tcHits := SearchABE(dataDir, "tc", "亞伯拉罕", "", false, 0, 10)
	if len(tcHits) == 0 {
		t.Fatalf("expected TC hit for 亞伯拉罕")
	}
	// Legacy BL* ID resolution
	blID := ResolveABEID(dataDir, "BL466")
	if blID == "" {
		t.Fatalf("expected BL466 to resolve to ABE ID")
	}
	// Fetch article in EN, TC, SC
	artEN := FetchABEArticle(dataDir, "en", "en", hits[0].ID)
	if artEN == nil || !strings.Contains(artEN.HTML, "abe-body") {
		t.Fatalf("expected ABE EN article HTML, got %+v", artEN)
	}
	artTC := FetchABEArticle(dataDir, "tc", "tc", hits[0].ID)
	if artTC == nil || artTC.Lang != "tc" || len(artTC.HTML) < 200 {
		t.Fatalf("expected ABE TC article HTML, got %+v", artTC)
	}
	artSC := FetchABEArticle(dataDir, "sc", "sc", hits[0].ID)
	if artSC == nil || artSC.Lang != "sc" || len(artSC.HTML) < 200 {
		t.Fatalf("expected ABE SC article HTML, got %+v", artSC)
	}
	// Scope index lookup: Genesis 12
	scope := FindABEByScope(dataDir, "en", 1, 12, 0)
	if len(scope["people"]) == 0 || len(scope["locations"]) == 0 {
		t.Fatalf("expected people & locations for Gen 12, got %+v", scope)
	}
}
