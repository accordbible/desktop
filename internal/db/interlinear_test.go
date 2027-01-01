package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInjectInterlinearChapter(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	morphPath := filepath.Join(home, "biblemate", "data", "morphology.sqlite")
	lxxPath := filepath.Join(home, "biblemate", "data", "morphologyLXX.sqlite")
	ahgbInt := filepath.Join(home, "biblemate", "data", "original", "AHGB-Int.bible")
	lxxInt := filepath.Join(home, "biblemate", "data", "original", "ARLXX-Int.bible")
	if _, err := os.Stat(ahgbInt); err != nil {
		t.Skip("AHGB-Int.bible not installed")
	}

	raw, err := GetBibleChapter(ahgbInt, 1, 1)
	if err != nil || !strings.Contains(raw, "{{I:wh1}}") {
		t.Fatalf("expected AHGB-Int placeholders, err=%v", err)
	}

	// Mixed languages: English upper (Interlinear->Gloss) + Traditional Chinese lower (Translation_TC->-)
	mixed := InjectInterlinearChapter(raw, "AHGB-Int", morphPath, lxxPath, 1, 1, "en", "tc")
	if strings.Contains(mixed, "{{I:") || strings.Contains(mixed, "{{T:") {
		t.Fatalf("unreplaced placeholders remain in AHGB-Int mixed output")
	}
	if !strings.Contains(mixed, "<wgloss>beginning</wgloss>") {
		t.Fatalf("expected English upper gloss 'beginning' in AHGB-Int Gen 1:1")
	}
	if !strings.Contains(mixed, "<wtrans>起初</wtrans>") {
		t.Fatalf("expected TC lower translation '起初' in AHGB-Int Gen 1:1")
	}
	// Empty Translation_TC (e.g. wh1 prep) falls back to "-"
	if !strings.Contains(mixed, "<wtrans>-</wtrans>") {
		t.Fatalf("expected '-' fallback for empty lower translation in AHGB-Int Gen 1:1")
	}

	// Hide lower line ("off") removes <wtrans> completely
	oneLine := InjectInterlinearChapter(raw, "AHGB-Int", morphPath, lxxPath, 1, 1, "sc", "off")
	if strings.Contains(oneLine, "<wtrans>") {
		t.Fatalf("expected <wtrans> removed when transLang=off")
	}

	// Also verify ARLXX-Int if formatted
	if lxxRaw, err := GetBibleChapter(lxxInt, 1, 1); err == nil && strings.Contains(lxxRaw, "{{I:wl1}}") {
		lxxOut := InjectInterlinearChapter(lxxRaw, "ARLXX-Int", morphPath, lxxPath, 1, 1, "tc", "en")
		if strings.Contains(lxxOut, "{{I:") || strings.Contains(lxxOut, "{{T:") {
			t.Fatalf("unreplaced placeholders remain in ARLXX-Int output")
		}
		if !strings.Contains(lxxOut, "<wgloss>起初</wgloss>") {
			t.Fatalf("expected TC upper gloss '起初' in ARLXX-Int Gen 1:1")
		}
	}
}
