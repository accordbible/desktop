package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMorphologyTooltipHandlesNullContextCols(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	repl := filepath.Join(home, "Downloads", "replacement", "morphology.sqlite")
	if _, err := os.Stat(repl); err != nil {
		t.Skipf("replacement morphology.sqlite not found at %s", repl)
	}

	avail := map[string]bool{"ABHL": true, "ABGL": true, "HALOT": true, "BDAG": true}

	// OT Hebrew word (Gen 1:1 w1) - has NULL BDAGContextSpecific & LSJContextSpecific in replacement
	tipOT := GetTooltipData("wh1", "", "", "ABHL", "ABGL", repl, "", avail)
	if tipOT == nil || !strings.Contains(tipOT.Description, "ABHL850") {
		t.Fatalf("expected non-nil OT tooltip with ABHL850, got %+v", tipOT)
	}

	// NT Greek word (Matt 1:1 w1) - has NULL BDBE/CHALOT/HALOT in replacement
	tipNT := GetTooltipData("w1", "", "", "ABHL", "ABGL", repl, "", avail)
	if tipNT == nil || !strings.Contains(tipNT.Description, "ABGL") {
		t.Fatalf("expected non-nil NT tooltip with ABGL, got %+v", tipNT)
	}
}
