//go:build !windows

package config

import "os"

// WriteExampleConfig creates an example configuration file without replacing
// an existing filesystem entry.
func WriteExampleConfig(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}

	if _, err := file.WriteString(ExampleConfig); err != nil {
		_ = file.Close()
		return err
	}

	return file.Close()
}
