package provider

import (
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

// ExtractSkills extracts an embedded skills filesystem (fs.FS) to a
// destination directory on disk, overwriting any existing files. This
// is needed because the standard read/grep/ls tools and skill/fs loader
// operate on the OS filesystem, not embed.FS.
//
// Extraction runs unconditionally on every startup to ensure the disk
// copy always matches the embedded version. This is cheap — 1000+ small
// files write in well under a second.
func ExtractSkills(fsys fs.FS, dst string) error {
	if fsys == nil {
		return nil
	}

	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, path), 0o700)
		}

		target := filepath.Join(dst, path)

		srcFile, err := fsys.Open(path)
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := srcFile.Close(); closeErr != nil {
				slog.Debug("extract skills: close source failed", "path", path, "error", closeErr)
			}
		}()

		dstFile, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := dstFile.Close(); closeErr != nil {
				slog.Debug("extract skills: close target failed", "path", target, "error", closeErr)
			}
		}()

		_, err = io.Copy(dstFile, srcFile)
		return err
	})
}
