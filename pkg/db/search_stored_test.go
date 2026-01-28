package db

import (
	"path/filepath"
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/query"
)

func TestSearchWithStored(t *testing.T) {
	root := t.TempDir()
	idx, err := OpenWithConfig(root, IndexConfig{MemFlushThreshold: 1})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer func() {
		_ = idx.Close()
	}()

	if err := idx.AddDocumentWithStored(1, map[string]string{"title": "go lang"}, []byte(`{"id":1}`)); err != nil {
		t.Fatalf("AddDocumentWithStored error: %v", err)
	}
	if err := idx.Commit(); err != nil {
		t.Fatalf("Commit error: %v", err)
	}

	results, err := idx.SearchWithStored(query.Parse("go", nil), 10)
	if err != nil {
		t.Fatalf("SearchWithStored error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if string(results[0].Stored) != `{"id":1}` {
		t.Fatalf("stored payload mismatch: %s", string(results[0].Stored))
	}

	if _, err := filepath.Glob(filepath.Join(root, "segments", "*", "stored.bin")); err != nil {
		t.Fatalf("expected stored.bin to be written: %v", err)
	}
}
