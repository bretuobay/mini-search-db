package storage

import (
	"path/filepath"
	"testing"
)

func TestTombstoneLogPersistLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tombstones.log")

	log, err := NewTombstoneLog(path)
	if err != nil {
		t.Fatalf("NewTombstoneLog error: %v", err)
	}
	log.Delete(10)
	log.Delete(25)

	if err := log.Persist(); err != nil {
		t.Fatalf("Persist error: %v", err)
	}

	reloaded, err := NewTombstoneLog(path)
	if err != nil {
		t.Fatalf("reload NewTombstoneLog error: %v", err)
	}
	if !reloaded.Deleted(10) || !reloaded.Deleted(25) {
		t.Fatalf("expected docIDs to be deleted after reload")
	}
	if reloaded.Deleted(99) {
		t.Fatalf("unexpected deleted docID")
	}
}
