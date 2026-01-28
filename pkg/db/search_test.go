package db

import (
	"path/filepath"
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/query"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

func TestSearchANDSemanticsAndTombstones(t *testing.T) {
	root := t.TempDir()
	segmentsDir := filepath.Join(root, "segments")

	mem := index.NewMemIndex(index.MemIndexConfig{})
	if err := mem.AddDocument(1, map[string]string{"title": "go lang"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := mem.AddDocument(2, map[string]string{"title": "go tool"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := mem.AddDocument(3, map[string]string{"title": "lang only"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}

	segID := "seg_000001"
	segDir := filepath.Join(segmentsDir, segID)
	meta, err := mem.FlushSegment(segDir, segID)
	if err != nil {
		t.Fatalf("FlushSegment error: %v", err)
	}

	manifest := &storage.Manifest{
		Version:       1,
		Segments:      []string{segID},
		NextSegmentID: 2,
		DocCountLive:  meta.DocCountLive,
		AvgDocLen:     float64(meta.Stats.TotalDocLen) / float64(meta.DocCountLive),
	}
	if err := manifest.Save(filepath.Join(root, "manifest.json")); err != nil {
		t.Fatalf("Save manifest error: %v", err)
	}

	idx, err := Open(root)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer func() {
		_ = idx.Close()
	}()

	q := query.Parse("go lang", nil)
	results, err := idx.Search(q, 10)
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(results) != 1 || results[0].DocID != 1 {
		t.Fatalf("expected only doc 1, got %+v", results)
	}

	idx.tombstone.Delete(1)
	results, err = idx.Search(q, 10)
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected tombstoned doc excluded, got %+v", results)
	}
}
