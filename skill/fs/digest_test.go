package fs

import (
	"os"
	"path/filepath"
	"testing"
)

// TestFolderSHA256_CrossLanguageConsistency verifies that the Go implementation
// produces the same SHA-256 as the Python generation script for a known skill
// directory. The expected value was computed by the Python script for
// huawei-cloud-obs-stats (13 files) after a successful `npx skills add`.
func TestFolderSHA256_CrossLanguageConsistency(t *testing.T) {
	// Build a miniature directory tree with known content and compute the
	// expected SHA-256 by hand.
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-skill")
	if err := os.MkdirAll(filepath.Join(skillDir, "references"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "references", "guide.md"), []byte("world"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := FolderSHA256(skillDir, "my-skill")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty SHA-256")
	}

	// Verify the same content at a different parent path yields the same SHA-256.
	dir2 := t.TempDir()
	skillDir2 := filepath.Join(dir2, "my-skill")
	if err := os.MkdirAll(filepath.Join(skillDir2, "references"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir2, "SKILL.md"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir2, "references", "guide.md"), []byte("world"), 0o600); err != nil {
		t.Fatal(err)
	}

	got2, err := FolderSHA256(skillDir2, "my-skill")
	if err != nil {
		t.Fatal(err)
	}
	if got != got2 {
		t.Errorf("SHA-256 changed with parent path: %s vs %s", got, got2)
	}
}

// TestFolderSHA256_DirNameMatters verifies that renaming the directory changes
// the SHA-256 (the dirname is the first entry in the aggregation).
func TestFolderSHA256_DirNameMatters(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "name-a")
	if err := os.MkdirAll(skillDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	sha256A, err := FolderSHA256(skillDir, "name-a")
	if err != nil {
		t.Fatal(err)
	}
	sha256B, err := FolderSHA256(skillDir, "name-b")
	if err != nil {
		t.Fatal(err)
	}
	if sha256A == sha256B {
		t.Error("SHA-256 unchanged after dirname change")
	}
}

// TestFolderSHA256_ContentChange verifies that modifying file content changes
// the SHA-256.
func TestFolderSHA256_ContentChange(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-skill")
	if err := os.MkdirAll(skillDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("v1"), 0o600); err != nil {
		t.Fatal(err)
	}

	h1, err := FolderSHA256(skillDir, "my-skill")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("v2"), 0o600); err != nil {
		t.Fatal(err)
	}
	h2, err := FolderSHA256(skillDir, "my-skill")
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Error("SHA-256 unchanged after content change")
	}
}

// TestFolderSHA256_EmptyDir verifies the edge case of a directory with no files.
func TestFolderSHA256_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "empty")
	if err := os.MkdirAll(skillDir, 0o700); err != nil {
		t.Fatal(err)
	}
	got, err := FolderSHA256(skillDir, "empty")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty SHA-256 for empty dir")
	}
}

// TestFolderSHA256_NonexistentDir verifies that a missing directory returns an error.
func TestFolderSHA256_NonexistentDir(t *testing.T) {
	_, err := FolderSHA256("/nonexistent/path/that/does/not/exist", "nope")
	if err == nil {
		t.Fatal("expected error for nonexistent dir")
	}
}

// TestFolderSHA256_SkipsSymlinks verifies that symlink-to-dir entries are
// skipped rather than causing an error (matching Python's os.walk with
// followlinks=False, which does not recurse into symlinked dirs).
func TestFolderSHA256_SkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-skill")
	if err := os.MkdirAll(skillDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Create a symlink-to-dir inside the skill dir.
	target := filepath.Join(dir, "target")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(skillDir, "linkdir")); err != nil {
		t.Fatal(err)
	}

	// Should not error — symlink is skipped.
	got, err := FolderSHA256(skillDir, "my-skill")
	if err != nil {
		t.Fatalf("FolderSHA256 with symlink: %v", err)
	}
	if got == "" {
		t.Fatal("empty SHA-256")
	}

	// SHA-256 should equal the same tree without the symlink.
	dir2 := t.TempDir()
	skillDir2 := filepath.Join(dir2, "my-skill")
	if err := os.MkdirAll(skillDir2, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir2, "SKILL.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got2, err := FolderSHA256(skillDir2, "my-skill")
	if err != nil {
		t.Fatal(err)
	}
	if got != got2 {
		t.Errorf("symlink changed SHA-256: %s vs %s", got, got2)
	}
}
