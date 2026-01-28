package db

import (
	"path/filepath"
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/segment"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

func TestOpenIndex(t *testing.T) {
	root := t.TempDir()
	segmentsDir := filepath.Join(root, "segments")
	segID := "seg_000001"
	segDir := filepath.Join(segmentsDir, segID)

	idx := index.NewMemIndex(index.MemIndexConfig{})
	if err := idx.AddDocument(1, map[string]string{"title": "go"}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	meta, err := idx.FlushSegment(segDir, segID)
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

	dbIdx, err := Open(root)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer func() {
		if err := dbIdx.Close(); err != nil {
			t.Fatalf("Close error: %v", err)
		}
	}()

	if len(dbIdx.segments) != 1 {
		t.Fatalf("expected 1 segment, got %d", len(dbIdx.segments))
	}
	seg := dbIdx.segments[0]
	if seg.Meta.SegmentID != segID {
		t.Fatalf("segment ID mismatch: %s", seg.Meta.SegmentID)
	}
	if seg.Dict.Index["go"].DF != 1 {
		t.Fatalf("expected DF(go)=1, got %d", seg.Dict.Index["go"].DF)
	}
	if seg.DocStats == nil || len(seg.DocStats.Entries) != 1 {
		t.Fatalf("expected docstats entry")
	}

	if err := segment.WriteSegmentMeta(filepath.Join(segDir, "meta.json"), *seg.Meta); err != nil {
		t.Fatalf("WriteSegmentMeta error: %v", err)
	}
}
