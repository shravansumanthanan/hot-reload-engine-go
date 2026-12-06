package config

import (
	"os"
	"path/filepath"
)

// WriteExampleConfig creates an example configuration file without replacing
// an existing filesystem entry.
func WriteExampleConfig(path string) error {
	// Older Go versions on Windows can follow a dangling symlink even with
	// O_EXCL. Publishing a hard link creates only a new directory entry.
	file, err := os.CreateTemp(filepath.Dir(path), ".hotreload-init-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	if _, err := file.WriteString(ExampleConfig); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Link(file.Name(), path)
}
