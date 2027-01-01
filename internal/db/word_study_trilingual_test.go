package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWordStudyTrilingualAndCandidates(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	morphPath := filepath.Join(home, "biblemate", "data", "morphology.sqlite")
	lxxPath := filepath.Join(home, "biblemate", "data", "morphologyLXX.sqlite")
	mapPath := filepath.Join(home, "biblemate", "data", "mapping_BHSA_LXX.sqlite")
	if _, err := os.Stat(morphPath); err != nil {
		t.Skip("morphology.sqlite not installed")
	}

	// 1. Hebrew word in EN, TC, SC: ABHL7767 (שׁוב)
	enRep, err := GetWordStudyLang(morphPath, lxxPath, mapPath, "ABHL7767", "en")
	if err != nil {
		t.Fatalf("EN ABHL7767 err: %v", err)
	}
	if enRep.OTCount == 0 || len(enRep.Translations) == 0 {
		t.Fatalf("EN ABHL7767 empty: ot=%d trans=%d", enRep.OTCount, len(enRep.Translations))
	}
	if enRep.ChineseGloss == "" {
		t.Fatalf("expected Hebrew ChineseGloss to be populated, got empty")
	}

	tcRep, err := GetWordStudyLang(morphPath, lxxPath, mapPath, "ABHL7767", "tc")
	if err != nil {
		t.Fatalf("TC ABHL7767 err: %v", err)
	}
	if len(tcRep.Translations) == 0 || !hasCJKRunes(tcRep.Translations[0].Label) {
		t.Fatalf("expected CJK top translation in TC mode, got %+v", tcRep.Translations)
	}

	scRep, err := GetWordStudyLang(morphPath, lxxPath, mapPath, "ABHL7767", "sc")
	if err != nil {
		t.Fatalf("SC ABHL7767 err: %v", err)
	}
	if len(scRep.Translations) == 0 || !hasCJKRunes(scRep.Translations[0].Label) {
		t.Fatalf("expected CJK top translation in SC mode, got %+v", scRep.Translations)
	}

	// 2. English word lookup ("grace") resolves candidates and loads top lemma
	graceRep, err := GetWordStudyLang(morphPath, lxxPath, mapPath, "grace", "en")
	if err != nil {
		t.Fatalf("grace lookup err: %v", err)
	}
	if len(graceRep.Candidates) == 0 || graceRep.PrimaryID == "" || graceRep.TotalCount == 0 {
		t.Fatalf("expected grace candidates & loaded report, got cands=%d primary=%q total=%d", len(graceRep.Candidates), graceRep.PrimaryID, graceRep.TotalCount)
	}

	// 3. Chinese word lookup ("恩典") resolves candidates and loads TC breakdown
	zhRep, err := GetWordStudyLang(morphPath, lxxPath, mapPath, "恩典", "tc")
	if err != nil {
		t.Fatalf("恩典 lookup err: %v", err)
	}
	if len(zhRep.Candidates) == 0 || zhRep.PrimaryID == "" || zhRep.TotalCount == 0 {
		t.Fatalf("expected 恩典 candidates & loaded report, got cands=%d primary=%q total=%d", len(zhRep.Candidates), zhRep.PrimaryID, zhRep.TotalCount)
	}

	// 4. Greek word LXX main-only count (ABGL7753)
	grkRep, err := GetWordStudyLang(morphPath, lxxPath, mapPath, "ABGL7753", "tc")
	if err != nil {
		t.Fatalf("ABGL7753 err: %v", err)
	}
	if grkRep.NTCount == 0 || grkRep.LXXCount == 0 {
		t.Fatalf("expected NT and LXX counts for ABGL7753, got nt=%d lxx=%d", grkRep.NTCount, grkRep.LXXCount)
	}
	// 5. Morphology cache search without trailing comma in LexicalEntry (ABHL890)
	refs1Kgs, _ := MorphologyRefs(morphPath, "ABHL890|%", []int{11}, 0, 0)
	if len(refs1Kgs) == 0 {
		t.Fatalf("expected hits for ABHL890|%% in 1 Kings, got 0")
	}
	refsForm, _ := MorphologyRefs(morphPath, "ABHL890|verb,%|%,hif‘il,%|%,perfect,%|%,first person,%|%,unknown,%|%,singular,%", nil, 0, 0)
	if len(refsForm) == 0 {
		t.Fatalf("expected hits for ABHL890 hif‘il perfect 1st sg, got 0")
	}

	t.Logf("ABHL7767 EN=%q TC=%q SC=%q | grace=%s (%d cands) | 恩典=%s (%d cands) | ABGL7753 NT=%d LXX=%d TC=%q | ABHL890 1Kgs=%d form=%d",
		enRep.Translations[0].Label, tcRep.Translations[0].Label, scRep.Translations[0].Label,
		graceRep.PrimaryID, len(graceRep.Candidates),
		zhRep.PrimaryID, len(zhRep.Candidates),
		grkRep.NTCount, grkRep.LXXCount, grkRep.Translations[0].Label,
		len(refs1Kgs), len(refsForm))
}
