package main

import (
	"path/filepath"
	"testing"
)

func TestDefaultSocketPath(t *testing.T) {
	t.Run("default under home directory", func(t *testing.T) {
		homeDir := t.TempDir()
		t.Setenv("HOME", homeDir)
		t.Setenv("VPOK_SOCKET", "")

		// Must match the default used by the vpok CLI (cmd/vpok/main.go)
		expected := filepath.Join(homeDir, ".vpok", "vpokd.sock")
		if got := defaultSocketPath(); got != expected {
			t.Errorf("expected default socket path %s, got %s", expected, got)
		}
	})

	t.Run("VPOK_SOCKET override", func(t *testing.T) {
		customPath := filepath.Join(t.TempDir(), "custom.sock")
		t.Setenv("VPOK_SOCKET", customPath)

		if got := defaultSocketPath(); got != customPath {
			t.Errorf("expected socket path from VPOK_SOCKET %s, got %s", customPath, got)
		}
	})
}
