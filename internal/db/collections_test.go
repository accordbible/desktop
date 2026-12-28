package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCollectionsSQLite(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	dbPath := filepath.Join(home, "accordbible", "data", "collections.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("collections.sqlite not installed")
	}
	gh := ListHarmony(dbPath, "gospel", "en", "")
	if len(gh) != 507 {
		t.Fatalf("expected 507 gospel harmony items, got %d", len(gh))
	}
	oth := ListHarmony(dbPath, "ot", "tc", "")
	if len(oth) != 709 {
		t.Fatalf("expected 709 ot harmony items, got %d", len(oth))
	}
	if oth[0].Topic == oth[0].TopicEN {
		t.Fatalf("expected TC topic for OT harmony, got %q", oth[0].Topic)
	}
	pars := ListParallels(dbPath, "en", "")
	if len(pars) != 868 {
		t.Fatalf("expected 868 parallels, got %d", len(pars))
	}
	proms := ListPromises(dbPath, "sc", "")
	if len(proms) != 157 {
		t.Fatalf("expected 157 promises, got %d", len(proms))
	}

	// Verse lookup: John 3:16 (43, 3, 16)
	hits := FindCollectionsByBCV(dbPath, "en", 43, 3, 16)
	if len(hits["harmony"]) == 0 || len(hits["promises"]) == 0 {
		t.Fatalf("expected harmony and promises hits for John 3:16, got %+v", hits)
	}

	// Detail fetch with installed ABT.bible if present
	biblePath := filepath.Join(home, "accordbible", "data", "bibles", "ABT.bible")
	if _, err := os.Stat(biblePath); err == nil {
		hd := FetchHarmonyDetail(dbPath, biblePath, "ABT", "en", "GH001")
		if hd == nil || len(hd.Streams) != 4 {
			t.Fatalf("expected 4 streams for GH001, got %+v", hd)
		}
		pd := FetchParallelDetail(dbPath, biblePath, "ABT", "en", "PAR0001")
		if pd == nil || len(pd.Streams) != 2 {
			t.Fatalf("expected 2 streams for PAR0001, got %+v", pd)
		}
		prd := FetchPromiseDetail(dbPath, biblePath, "ABT", "en", "PR001", 0)
		if prd == nil || len(prd.Verses) == 0 {
			t.Fatalf("expected verses for PR001, got %+v", prd)
		}
	}
}
