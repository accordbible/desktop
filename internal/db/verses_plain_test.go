package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func createTestBible(t *testing.T, withPlain bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer conn.Close()
	_, err = conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`)
	if err != nil {
		t.Fatalf("create Verses: %v", err)
	}
	_, err = conn.Exec(`INSERT INTO Verses VALUES (1,1,1,'<en>In the beginning</en> <i>(Verses)</i>')`)
	if err != nil {
		t.Fatalf("insert Verses 1: %v", err)
	}
	_, err = conn.Exec(`INSERT INTO Verses VALUES (1,1,2,'<en>And the earth</en> <b>(Verses fallback)</b>')`)
	if err != nil {
		t.Fatalf("insert Verses 2: %v", err)
	}
	if withPlain {
		_, err = conn.Exec(`CREATE TABLE VersesPlain (Book INT, Chapter INT, Verse INT, Scripture TEXT)`)
		if err != nil {
			t.Fatalf("create VersesPlain: %v", err)
		}
		_, err = conn.Exec(`INSERT INTO VersesPlain VALUES (1,1,1,'  In the beginning (Plain).  ')`)
		if err != nil {
			t.Fatalf("insert VersesPlain 1: %v", err)
		}
	}
	return path
}

func TestGetBiblePlainPrefersVersesPlain(t *testing.T) {
	withPlain := createTestBible(t, true)
	if got := GetBibleVersePlain(withPlain, 1, 1, 1); got != "In the beginning (Plain)." {
		t.Fatalf("expected VersesPlain text, got %q", got)
	}
	// Missing verse in VersesPlain falls back to Verses stripped of HTML.
	if got := GetBibleVersePlain(withPlain, 1, 1, 2); got != "And the earth (Verses fallback)" {
		t.Fatalf("expected Verses fallback text, got %q", got)
	}
	ch, err := GetBibleChapterPlain(withPlain, 1, 1)
	if err != nil {
		t.Fatalf("GetBibleChapterPlain err: %v", err)
	}
	if len(ch) != 1 || ch[0].Verse != 1 || ch[0].Text != "In the beginning (Plain)." {
		t.Fatalf("unexpected chapter plain rows: %+v", ch)
	}

	withoutPlain := createTestBible(t, false)
	if got := GetBibleVersePlain(withoutPlain, 1, 1, 1); got != "In the beginning (Verses)" {
		t.Fatalf("expected stripped Verses text, got %q", got)
	}
	ch2, err := GetBibleChapterPlain(withoutPlain, 1, 1)
	if err != nil {
		t.Fatalf("GetBibleChapterPlain fallback err: %v", err)
	}
	if len(ch2) != 2 || ch2[0].Text != "In the beginning (Verses)" || ch2[1].Text != "And the earth (Verses fallback)" {
		t.Fatalf("unexpected fallback chapter plain rows: %+v", ch2)
	}
}

func TestGetBiblePlainInstalledABT(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	p := filepath.Join(home, "accordbible", "data", "bibles", "ABT.bible")
	if _, err := os.Stat(p); err != nil {
		t.Skip("ABT.bible not installed")
	}
	got := GetBibleVersePlain(p, 43, 3, 16)
	if got == "" || got[0] == '<' {
		t.Fatalf("unexpected ABT John 3:16 plain: %q", got)
	}
	ch, err := GetBibleChapterPlain(p, 43, 3)
	if err != nil || len(ch) < 30 {
		t.Fatalf("unexpected ABT John 3 chapter plain: err=%v len=%d", err, len(ch))
	}
}
