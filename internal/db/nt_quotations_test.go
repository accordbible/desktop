package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNTQuotationsAndLXXDivergence(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	dataDir := filepath.Join(home, "accordbible", "data")
	collPath := filepath.Join(dataDir, "collections.sqlite")
	if _, err := os.Stat(collPath); err != nil {
		t.Skipf("collections.sqlite not found at %s", collPath)
	}

	all := ListNTQuotations(collPath, "en", "")
	if len(all) != 104 {
		t.Fatalf("expected 104 NT quotations, got %d", len(all))
	}
	if all[0].ID != "NTQ_001" || all[0].SourceAlignment != "LXX" {
		t.Fatalf("unexpected first quotation: %+v", all[0])
	}

	// Bidirectional lookup: Matt 1:23 (NT) and Isa 7:14 (OT) should both return NTQ_001
	ntHits := FindNTQuotationsByScope(collPath, "en", 40, 1, 23)
	if len(ntHits) == 0 || ntHits[0].ID != "NTQ_001" {
		t.Fatalf("expected NTQ_001 for Matt 1:23, got %+v", ntHits)
	}
	otHits := FindNTQuotationsByScope(collPath, "tc", 23, 7, 14)
	if len(otHits) == 0 || otHits[0].ID != "NTQ_001" {
		t.Fatalf("expected NTQ_001 for Isa 7:14, got %+v", otHits)
	}
	if otHits[0].NTRef == otHits[0].NTRefEN {
		t.Fatalf("expected TC localized NTRef, got %q", otHits[0].NTRef)
	}

	// Verse-level MT vs. LXX divergence index
	lxxPath := filepath.Join(dataDir, "mapping_BHSA_LXX.sqlite")
	if _, err := os.Stat(lxxPath); err != nil {
		t.Skipf("mapping_BHSA_LXX.sqlite not found at %s", lxxPath)
	}
	divs := ChapterLXXDivergences(dataDir, 1, 1)
	if len(divs) < 25 {
		t.Fatalf("expected Gen 1 verse divergences, got %d", len(divs))
	}
	if divs[0].Verse != 1 || divs[0].DivergenceClass != "close_match" {
		t.Fatalf("unexpected Gen 1:1 divergence: %+v", divs[0])
	}
	bookDivs := ChapterLXXDivergences(dataDir, 24, 0) // Jeremiah
	if len(bookDivs) < 100 {
		t.Fatalf("expected >100 high-signal divergences in Jeremiah, got %d", len(bookDivs))
	}
}
