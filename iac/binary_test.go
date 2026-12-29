package iac

import (
	"archive/zip"
	"bytes"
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
	if dst.String() != "12345" {
		t.Fatalf("copied %q, want %q", dst.String(), "12345")
	}
}

func TestUnzipExtractsTerraformWithOwnerOnlyMode(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "terraform.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("terraform")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("binary")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "terraform")
	if err := unzip(zipPath, dest); err != nil {
		t.Fatalf("unzip: %v", err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "binary" {
		t.Fatalf("content = %q", got)
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("binary mode %v grants group/other access", info.Mode().Perm())
	}
}

func TestUnzipRejectsSymlinkEntry(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "terraform.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: "terraform", Method: zip.Store}
	h.SetMode(os.ModeSymlink | 0o777)
	w, err := zw.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("../../etc/passwd")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := unzip(zipPath, filepath.Join(dir, "terraform")); err == nil {
		t.Fatal("expected symlink zip entry to be rejected")
	}
}
