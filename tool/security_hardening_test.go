package tool

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyLimitedRejectsOversizedSource(t *testing.T) {
	var dst bytes.Buffer
	if _, err := copyLimited(&dst, strings.NewReader("123456"), 5); err == nil {
		t.Fatal("expected oversize copy to fail")
	}
	dst.Reset()
	if _, err := copyLimited(&dst, strings.NewReader("12345"), 5); err != nil {
		t.Fatalf("exact-limit copy failed: %v", err)
	}
}

func TestSafeZipEntryPathRejectsEscapes(t *testing.T) {
	dest := t.TempDir()
	for _, name := range []string{"../escape", "a/../../escape", "/etc/passwd", ""} {
		if _, err := safeZipEntryPath(dest, name); err == nil {
			t.Errorf("safeZipEntryPath(%q) succeeded, want rejection", name)
		}
	}
	got, err := safeZipEntryPath(dest, "chrome-linux64/chrome")
	if err != nil {
		t.Fatalf("safe relative entry rejected: %v", err)
	}
	if !strings.HasPrefix(got, dest+string(filepath.Separator)) {
		t.Fatalf("path %q escaped dest %q", got, dest)
	}
}

func TestExtractZipSafeRejectsSymlinkEscape(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "bad.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: "link", Method: zip.Store}
	h.SetMode(os.ModeSymlink | 0o777)
	w, err := zw.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("../../outside")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := extractZipSafe(zipPath, filepath.Join(dir, "out")); err == nil {
		t.Fatal("expected escaping symlink to be rejected")
	}
}

func TestExtractZipSafeAppliesOwnerOnlyPermissions(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "ok.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("chrome-linux64/chrome")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("bin")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out")
	if err := extractZipSafe(zipPath, dest); err != nil {
		t.Fatalf("extract: %v", err)
	}
	target := filepath.Join(dest, "chrome-linux64", "chrome")
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("extracted mode %v grants group/other access", info.Mode().Perm())
	}
}

func TestValidateBrowserURLBlocksPrivateTargets(t *testing.T) {
	for _, raw := range []string{
		"http://127.0.0.1:8080/admin",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/",
		"http://100.64.0.1/",
		"file:///etc/passwd",
		"http://user:pass@localhost/",
	} {
		if err := validateBrowserURL(raw); err == nil {
			t.Errorf("validateBrowserURL(%q) succeeded, want rejection", raw)
		}
	}
}

func TestGrepRejectsOverlongPattern(t *testing.T) {
	g := NewGrep(t.TempDir())
	out := g.Execute(context.Background(), []byte(`{"pattern":"`+strings.Repeat("a", maxPatternLen+1)+`"}`))
	if out.Error == nil || !strings.Contains(out.Error.Message, "pattern too long") {
		t.Fatalf("expected pattern-too-long error, got %+v", out.Error)
	}
}
