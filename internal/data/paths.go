package data

import (
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
)

func dataDir() string {
	return filepath.Join(xdg.DataHome, "crustdown")
}

// EnsureDataDir creates the data directory if it doesn't exist.
func EnsureDataDir() error {
	return os.MkdirAll(dataDir(), 0o755)
}

func dataPath(name string) string {
	return filepath.Join(dataDir(), name)
}
