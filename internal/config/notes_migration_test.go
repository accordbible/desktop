package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyNotesDir(t *testing.T) {
	base := t.TempDir()
	legacy := filepath.Join(base, "notes")
	target := filepath.Join(base, "agentic-workspace", "notes")

	if err := os.MkdirAll(filepath.Join(legacy, "topics"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}

	// Existing target files (including a .gitkeep and a conflicting note that must NOT be overwritten).
	if err := os.WriteFile(filepath.Join(target, ".gitkeep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "notepad.md"), []byte("new-notepad"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Legacy files to migrate.
	if err := os.WriteFile(filepath.Join(legacy, "43_3_16.md"), []byte("John 3:16 note"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "topics", "grace.md"), []byte("# Grace"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, ".drive-token.json"), []byte(`{"token":"secret"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, ".drive-sync.json"), []byte(`{"files":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, ".DS_Store"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, ".gitkeep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "notepad.md"), []byte("old-notepad"), 0o644); err != nil {
		t.Fatal(err)
	}

	migrateLegacyNotesDir(legacy, target)

	// Non-conflicting files moved into target.
	got, err := os.ReadFile(filepath.Join(target, "43_3_16.md"))
	if err != nil || string(got) != "John 3:16 note" {
		t.Fatalf("expected 43_3_16.md migrated, got %q err=%v", string(got), err)
	}
	gotTopic, err := os.ReadFile(filepath.Join(target, "topics", "grace.md"))
	if err != nil || string(gotTopic) != "# Grace" {
		t.Fatalf("expected topics/grace.md migrated, got %q err=%v", string(gotTopic), err)
	}
	tokInfo, err := os.Stat(filepath.Join(target, ".drive-token.json"))
	if err != nil {
		t.Fatalf("expected .drive-token.json migrated: %v", err)
	}
	if tokInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected .drive-token.json mode 0600, got %o", tokInfo.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(target, ".drive-sync.json")); err != nil {
		t.Fatalf("expected .drive-sync.json migrated: %v", err)
	}

	// Conflicting target file preserved without overwrite, legacy copy retained.
	gotPad, err := os.ReadFile(filepath.Join(target, "notepad.md"))
	if err != nil || string(gotPad) != "new-notepad" {
		t.Fatalf("expected existing target notepad.md preserved, got %q err=%v", string(gotPad), err)
	}
	gotOldPad, err := os.ReadFile(filepath.Join(legacy, "notepad.md"))
	if err != nil || string(gotOldPad) != "old-notepad" {
		t.Fatalf("expected conflicting legacy notepad.md preserved, got %q err=%v", string(gotOldPad), err)
	}

	// Clean case (no conflict): legacy dir is completely removed.
	if err := os.Remove(filepath.Join(legacy, "notepad.md")); err != nil {
		t.Fatal(err)
	}
	migrateLegacyNotesDir(legacy, target)
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("expected empty legacy dir removed, stat err=%v", err)
	}
}
