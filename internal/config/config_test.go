package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shravansumanthanan/hot-reload-engine-go/internal/config"
)

func TestLoadConfig(t *testing.T) {
	// Test loading non-existent file (should return nil, nil)
	cfg, err := config.LoadConfig("nonexistent.yaml")
	if err != nil {
		t.Fatalf("Expected no error for missing file, got: %v", err)
	}
	if cfg != nil {
		t.Fatal("Expected nil config for missing file")
	}

	// Create a temporary config file
	tmpFile := t.TempDir() + "/test_config.yaml"

	content := `root: ./testdir
build: "make build"
exec: "./bin/app"
extensions:
  - .go
  - .mod
ignore:
  - vendor
  - tmp
proxy: "3000:3001"
log_level: info
`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Load the config
	cfg, err = config.LoadConfig(tmpFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	if cfg == nil {
		t.Fatal("Expected non-nil config")
	}

	// Verify values
	if cfg.Root != "./testdir" {
		t.Errorf("Expected root './testdir', got '%s'", cfg.Root)
	}
	if cfg.Build != "make build" {
		t.Errorf("Expected build 'make build', got '%s'", cfg.Build)
	}
	if cfg.Exec != "./bin/app" {
		t.Errorf("Expected exec './bin/app', got '%s'", cfg.Exec)
	}
	if len(cfg.Extensions) != 2 {
		t.Errorf("Expected 2 extensions, got %d", len(cfg.Extensions))
	}
	if len(cfg.Ignore) != 2 {
		t.Errorf("Expected 2 ignore patterns, got %d", len(cfg.Ignore))
	}
	if cfg.Proxy != "3000:3001" {
		t.Errorf("Expected proxy '3000:3001', got '%s'", cfg.Proxy)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("Expected log_level 'info', got '%s'", cfg.LogLevel)
	}
}

func TestMergeWithFlags(t *testing.T) {
	cfg := &config.Config{
		Root:       "./config-root",
		Build:      "config-build",
		Exec:       "config-exec",
		Extensions: []string{".go", ".mod"},
		Ignore:     []string{"vendor"},
		Proxy:      "8080:8081",
		LogLevel:   "info",
	}

	// Flags with default values (should use config)
	rootFlag := config.DefaultRootPath
	buildFlag := ""
	execFlag := ""
	extFlag := config.DefaultWatchExtensions
	ignoreFlag := ""
	proxyFlag := ""
	logLevelFlag := "debug"

	// No CLI flags were explicitly set — config file values should win.
	explicitFlags := map[string]bool{}
	cfg.MergeWithFlags(&rootFlag, &buildFlag, &execFlag, &extFlag, &ignoreFlag, &proxyFlag, &logLevelFlag, explicitFlags)

	if rootFlag != "./config-root" {
		t.Errorf("Expected root from config, got '%s'", rootFlag)
	}
	if buildFlag != "config-build" {
		t.Errorf("Expected build from config, got '%s'", buildFlag)
	}
	if execFlag != "config-exec" {
		t.Errorf("Expected exec from config, got '%s'", execFlag)
	}
	if extFlag != ".go,.mod" {
		t.Errorf("Expected extensions from config, got '%s'", extFlag)
	}
	if ignoreFlag != "vendor" {
		t.Errorf("Expected ignore from config, got '%s'", ignoreFlag)
	}

	// Test CLI flags override config
	cfg2 := &config.Config{
		Root:  "./config-root",
		Build: "config-build",
		Exec:  "config-exec",
	}

	rootFlag2 := "./cli-root"
	buildFlag2 := "cli-build"
	execFlag2 := "cli-exec"
	extFlag2 := config.DefaultWatchExtensions
	ignoreFlag2 := ""
	proxyFlag2 := ""
	logLevelFlag2 := "debug"

	// root, build, exec were explicitly set from CLI — they should override config.
	explicitFlags2 := map[string]bool{"root": true, "build": true, "exec": true}
	cfg2.MergeWithFlags(&rootFlag2, &buildFlag2, &execFlag2, &extFlag2, &ignoreFlag2, &proxyFlag2, &logLevelFlag2, explicitFlags2)

	if rootFlag2 != "./cli-root" {
		t.Errorf("Expected CLI root to override config, got '%s'", rootFlag2)
	}
	if buildFlag2 != "cli-build" {
		t.Errorf("Expected CLI build to override config, got '%s'", buildFlag2)
	}
	if execFlag2 != "cli-exec" {
		t.Errorf("Expected CLI exec to override config, got '%s'", execFlag2)
	}
}

func TestWriteExampleConfig(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "test_example.yaml")

	if err := config.WriteExampleConfig(tmpFile); err != nil {
		t.Fatalf("Failed to write example config: %v", err)
	}

	// Verify file exists and has content
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("Failed to read example config: %v", err)
	}
	info, err := os.Lstat(tmpFile)
	if err != nil {
		t.Fatalf("Failed to inspect example config: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("Example config is not a regular file: %v", info.Mode())
	}

	content := string(data)
	if content != config.ExampleConfig {
		t.Fatal("Example config content does not match the template")
	}

	// Should contain key sections
	if !strings.Contains(content, "root:") {
		t.Error("Example config missing 'root' field")
	}
	if !strings.Contains(content, "build:") {
		t.Error("Example config missing 'build' field")
	}
	if !strings.Contains(content, "exec:") {
		t.Error("Example config missing 'exec' field")
	}
}

func TestWriteExampleConfigRejectsExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.yaml")
	original := []byte("keep: this\n")
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}

	if err := config.WriteExampleConfig(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("Expected os.ErrExist for an existing config file, got: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(original) {
		t.Fatalf("Existing config was modified: got %q", data)
	}
}

func TestWriteExampleConfigRejectsSymlink(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "target.yaml")
	link := filepath.Join(tmpDir, "config.yaml")
	original := []byte("keep: target\n")
	if err := os.WriteFile(target, original, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("Symlinks are not supported: %v", err)
	}

	if err := config.WriteExampleConfig(link); !errors.Is(err, os.ErrExist) {
		t.Fatalf("Expected os.ErrExist for a config symlink, got: %v", err)
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(original) {
		t.Fatalf("Symlink target was modified: got %q", data)
	}
}

func TestWriteExampleConfigRejectsDanglingSymlink(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "missing-target.yaml")
	link := filepath.Join(tmpDir, "config.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("Symlinks are not supported: %v", err)
	}

	if err := config.WriteExampleConfig(link); !errors.Is(err, os.ErrExist) {
		t.Fatalf("Expected os.ErrExist for a dangling config symlink, got: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("Dangling symlink target was created: %v", err)
	}
}

func TestConfigValidate(t *testing.T) {
	t.Run("valid empty config passes", func(t *testing.T) {
		cfg := &config.Config{}
		if err := cfg.Validate(); err != nil {
			t.Errorf("Expected no error for empty config, got: %v", err)
		}
	})

	t.Run("valid proxy format passes", func(t *testing.T) {
		cfg := &config.Config{Proxy: "8080:8081"}
		if err := cfg.Validate(); err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
	})

	t.Run("invalid proxy format fails", func(t *testing.T) {
		for _, bad := range []string{"8080", "abc:def", "8080:8081:extra", ":8081"} {
			cfg := &config.Config{Proxy: bad}
			if err := cfg.Validate(); err == nil {
				t.Errorf("Expected error for proxy %q, got nil", bad)
			}
		}
	})

	t.Run("valid log levels pass", func(t *testing.T) {
		for _, level := range []string{"debug", "info", "warn", "error"} {
			cfg := &config.Config{LogLevel: level}
			if err := cfg.Validate(); err != nil {
				t.Errorf("Unexpected error for log level %q: %v", level, err)
			}
		}
	})

	t.Run("invalid log level fails", func(t *testing.T) {
		cfg := &config.Config{LogLevel: "verbose"}
		if err := cfg.Validate(); err == nil {
			t.Error("Expected error for invalid log level, got nil")
		}
	})

	t.Run("valid health_check URL passes", func(t *testing.T) {
		cfg := &config.Config{HealthCheck: "http://localhost:8081/healthz"}
		if err := cfg.Validate(); err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
	})

	t.Run("invalid health_check URL fails", func(t *testing.T) {
		cfg := &config.Config{HealthCheck: "localhost:8081/healthz"}
		if err := cfg.Validate(); err == nil {
			t.Error("Expected error for health_check without scheme, got nil")
		}
	})

	t.Run("non-existent root fails", func(t *testing.T) {
		cfg := &config.Config{Root: "/tmp/hotreload-nonexistent-dir-xyz"}
		if err := cfg.Validate(); err == nil {
			t.Error("Expected error for non-existent root, got nil")
		}
	})

	t.Run("existing root passes", func(t *testing.T) {
		cfg := &config.Config{Root: t.TempDir()}
		if err := cfg.Validate(); err != nil {
			t.Errorf("Unexpected error for existing root: %v", err)
		}
	})
}
