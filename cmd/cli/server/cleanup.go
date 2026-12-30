package server

import (
	"log/slog"
	"os"
)

func removeFileQuietly(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		slog.Debug("server: remove file failed", "path", path, "error", err)
	}
}

func removeAllQuietly(path string) {
	if err := os.RemoveAll(path); err != nil {
		slog.Debug("server: remove path failed", "path", path, "error", err)
	}
}
