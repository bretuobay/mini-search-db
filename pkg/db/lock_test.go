package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIndexLocking(t *testing.T) {
	root := t.TempDir()

	first, err := Open(root)
	if err != nil {
		t.Fatalf("first Open error: %v", err)
	}
	defer func() {
		_ = first.Close()
	}()

	_, err = Open(root)
	if err == nil {
		t.Fatalf("expected lock error on second Open")
	}
	if err != ErrIndexLocked {
		t.Fatalf("expected ErrIndexLocked, got %v", err)
	}

	if err := first.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}
	first = nil

	second, err := Open(root)
	if err != nil {
		t.Fatalf("Open after release error: %v", err)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	lockPath := filepath.Join(root, "LOCK")
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("expected lock file to exist: %v", err)
	}
}
