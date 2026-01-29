package db

import (
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/query"
)

func TestIntegrationFullWorkflow(t *testing.T) {
	root := t.TempDir()
	idx, err := OpenWithConfig(root, IndexConfig{MemFlushThreshold: 2})
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	if err := idx.AddDocument(1, map[string]string{"title": "go lang"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := idx.AddDocument(2, map[string]string{"title": "go tool"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := idx.Commit(); err != nil {
		t.Fatalf("Commit error: %v", err)
	}

	results, err := idx.Search(query.Parse("go", nil), 10)
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	if err := idx.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	reopened, err := Open(root)
	if err != nil {
		t.Fatalf("Reopen error: %v", err)
	}
	defer func() {
		_ = reopened.Close()
	}()

	results, err = reopened.Search(query.Parse("go", nil), 10)
	if err != nil {
		t.Fatalf("Search after reopen error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results after reopen, got %d", len(results))
	}

	if err := reopened.AddDocument(3, map[string]string{"title": "lang only"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := reopened.AddDocument(4, map[string]string{"title": "go lang"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := reopened.Commit(); err != nil {
		t.Fatalf("Commit error: %v", err)
	}

	if err := reopened.Merge(); err != nil {
		t.Fatalf("Merge error: %v", err)
	}

	results, err = reopened.Search(query.Parse("lang", nil), 10)
	if err != nil {
		t.Fatalf("Search after merge error: %v", err)
	}
	if len(results) < 2 {
		t.Fatalf("expected at least 2 results after merge, got %d", len(results))
	}
}
