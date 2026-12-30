package wasmhost

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	skillfs "github.com/yusheng-g/openagent-go/skill/fs"
)

// osFS implements FS over the host filesystem with NO sandbox boundary.
// The trust model is explicit: whoever can place a .wasm in the plugin
// directory already has the process's capabilities (keyring, exec,
// env) — fs_* adds file access to the same trust domain. Deployments
// that need a boundary substitute their own FS implementation (chroot,
// container, allowlist) via HostAPI.WithFS.
type osFS struct{}

// NewOSFS returns an unrestricted filesystem-backed FS.
func NewOSFS() FS { return osFS{} }

func (osFS) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (osFS) WriteFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

func (osFS) ReadDir(path string) ([]os.DirEntry, error) {
	return os.ReadDir(path)
}

func (osFS) FileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (osFS) DirectorySHA256(path string) (string, error) {
	return skillfs.FolderSHA256(path, filepath.Base(path))
}
