package db

import (
	"path/filepath"
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/query"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

func TestMergeCombinesPostingsAndExcludesTombstones(t *testing.T) {
	root := t.TempDir()
	segmentsDir := filepath.Join(root, "segments")

	mem1 := index.NewMemIndex(index.MemIndexConfig{})
	_ = mem1.AddDocument(1, map[string]string{"title": "go lang"})
	_ = mem1.AddDocument(2, map[string]string{"title": "go"})
	seg1 := "seg_000001"
	_, err := mem1.FlushSegment(filepath.Join(segmentsDir, seg1), seg1)
	if err != nil {
		t.Fatalf("FlushSegment seg1 error: %v", err)
	}

	mem2 := index.NewMemIndex(index.MemIndexConfig{})
	_ = mem2.AddDocument(3, map[string]string{"title": "lang"})
	_ = mem2.AddDocument(4, map[string]string{"title": "go lang"})
	seg2 := "seg_000002"
	_, err = mem2.FlushSegment(filepath.Join(segmentsDir, seg2), seg2)
	if err != nil {
		t.Fatalf("FlushSegment seg2 error: %v", err)
	}

	manifest := &storage.Manifest{
		Version:       1,
		Segments:      []string{seg1, seg2},
		NextSegmentID: 3,
		DocCountLive:  4,
		AvgDocLen:     2,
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

	idx.tombstone.Delete(2)
	if err := idx.Merge(); err != nil {
		t.Fatalf("Merge error: %v", err)
	}

	if len(idx.segments) != 1 {
		t.Fatalf("expected 1 segment after merge, got %d", len(idx.segments))
	}

	results, err := idx.Search(query.Parse("go", nil), 10)
	if err != nil {
		t.Fatalf("Search error: %v", err)
	}
	for _, res := range results {
		if res.DocID == 2 {
			t.Fatalf("tombstoned docID 2 should be excluded")
		}
	}
}
