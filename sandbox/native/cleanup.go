package native

import (
	"io"
	"log/slog"
)

func logWaitError(err error) {
	slog.Debug("native sandbox: process wait failed", "error", err)
}

func closePipeQuietly(c io.Closer) {
	if err := c.Close(); err != nil {
		slog.Debug("native sandbox: close pipe failed", "error", err)
	}
}

func drainQuietly(r io.Reader) {
	if _, err := io.Copy(io.Discard, r); err != nil {
		slog.Debug("native sandbox: drain output failed", "error", err)
	}
}
