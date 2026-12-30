package tool

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
)

// cleanupRemove removes a best-effort temporary file and logs failures at
// debug level instead of silently discarding the error.
func cleanupRemove(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		slog.Debug("tool: cleanup remove failed", "path", path, "error", err)
	}
}

// cleanupClose closes a best-effort resource and logs failures at debug level.
func cleanupClose(c io.Closer) {
	if err := c.Close(); err != nil {
		slog.Debug("tool: cleanup close failed", "error", err)
	}
}

// mustMarshalJSON marshals a value used internally; callers only pass
// deterministic map/struct values, so a marshal failure is a programming bug.
func mustMarshalJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic("tool: json marshal: " + err.Error())
	}
	return b
}
