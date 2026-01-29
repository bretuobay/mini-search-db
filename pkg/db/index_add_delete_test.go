package db

import (
	"path/filepath"
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

func TestIndexAddDeleteAndFlush(t *testing.T) {
	root := t.TempDir()
	idx, err := OpenWithConfig(root, IndexConfig{
		MemFlushThreshold: 2,
	})
	if err != nil {
		t.Fatalf("OpenWithConfig error: %v", err)
	}
	defer func() {
		if err := idx.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	if err := idx.AddDocument(1, map[string]string{"title": "go"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := idx.AddDocument(2, map[string]string{"title": "lang"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}

	if len(idx.segments) != 1 {
		t.Fatalf("expected 1 segment after flush, got %d", len(idx.segments))
	}
	if idx.mem.DocCount() != 0 {
		t.Fatalf("expected mem index to be cleared after flush")
	}

	if err := idx.Delete(1); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	if !idx.tombstone.Deleted(1) {
		t.Fatalf("expected docID 1 to be tombstoned")
	}

	if err := idx.AddDocument(1, map[string]string{"title": "go go"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if idx.tombstone.Deleted(1) {
		t.Fatalf("expected docID 1 to be undeleted on re-add")
	}

	tombstonePath := filepath.Join(root, "tombstones.log")
	log, err := storage.NewTombstoneLog(tombstonePath)
	if err != nil {
		t.Fatalf("NewTombstoneLog error: %v", err)
	}
	if log.Deleted(1) {
		t.Fatalf("expected tombstones not to persist without commit")
	}

	if err := idx.Delete(2); err != nil {
		t.Fatalf("Delete error: %v", err)
	}
	if err := idx.Commit(); err != nil {
		t.Fatalf("Commit error: %v", err)
	}
	reloaded, err := storage.NewTombstoneLog(tombstonePath)
	if err != nil {
		t.Fatalf("reload NewTombstoneLog error: %v", err)
	}
	if !reloaded.Deleted(2) {
		t.Fatalf("expected docID 2 to be persisted after commit")
	}
}

func TestIndexValidationErrors(t *testing.T) {
	root := t.TempDir()
	idx, err := Open(root)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer func() {
		_ = idx.Close()
	}()

	if err := idx.AddDocument(0, map[string]string{"title": "go"}); err != ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput for docID 0, got %v", err)
	}
	if err := idx.AddDocument(1, map[string]string{}); err != ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput for empty fields, got %v", err)
	}
	if err := idx.Delete(0); err != ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput for delete docID 0, got %v", err)
	}
}
