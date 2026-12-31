package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWordStudySupportsABHLAndABGL(t *testing.T) {
	if !isLexicalCode("ABHL7767") || !isLexicalCode("ABGL26") || !isLexicalCode("abhl850") {
		t.Fatal("expected ABHL/ABGL IDs to be recognized as lexical codes")
	}
	if isLexicalCode("ABHL") || isLexicalCode("ABXYZ12") {
		t.Fatal("unexpected lexical code match")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	repl := filepath.Join(home, "Downloads", "replacement", "morphology.sqlite")
	if _, err := os.Stat(repl); err != nil {
		t.Skipf("replacement morphology.sqlite not found at %s", repl)
	}
	lxx := filepath.Join(home, "accordbible", "data", "morphologyLXX.sqlite")
	mapPath := filepath.Join(home, "accordbible", "data", "mapping_BHSA_LXX.sqlite")

	rep, err := GetWordStudy(repl, lxx, mapPath, "ABHL7767")
	if err != nil {
		t.Fatalf("GetWordStudy ABHL7767 failed: %v", err)
	}
	if rep.Language != "hebrew" || rep.TotalCount == 0 {
		t.Fatalf("expected Hebrew word study hits for ABHL7767, got lang=%q total=%d", rep.Language, rep.TotalCount)
	}
	t.Logf("ABHL7767: lexeme=%s total=%d gloss=%q", rep.Lexeme, rep.TotalCount, rep.Gloss)

	// Morphology search with ABHL ID and curly quote in hif‘il (matching DB)
	q := "ABHL7767|verb,%|%,hif‘il,%|%,wayyiqtol,%|%,third person,%|%,masculine,%"
	if !IsMorphologyQuery(q) {
		t.Fatalf("expected IsMorphologyQuery(%q) to be true", q)
	}
	refs, _ := MorphologyRefs(repl, q, nil, 0, 50)
	if len(refs) == 0 {
		t.Fatalf("expected morphology search hits for %q, got 0", q)
	}
	t.Logf("MorphologyRefs ABHL7767 hif'il wayyiqtol: %d hits (first: %v)", len(refs), refs[0])
}
