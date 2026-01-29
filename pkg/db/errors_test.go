package db

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCorruptedManifest(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "manifest.json")
	if err := os.WriteFile(manifestPath, []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	_, err := Open(root)
	if err == nil {
		t.Fatalf("expected error for corrupted manifest")
	}
	if !errors.Is(err, ErrCorruptedIndex) {
		t.Fatalf("expected ErrCorruptedIndex, got %v", err)
	}
}
