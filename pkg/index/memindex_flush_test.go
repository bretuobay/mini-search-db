package index

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/analyze"
	"github.com/minisearchdb/minisearchdb/pkg/segment"
)

func TestMemIndexFlushSegment(t *testing.T) {
	dir := t.TempDir()
	segDir := filepath.Join(dir, "seg_000001")

	idx := NewMemIndex(MemIndexConfig{
		Analyzer: analyze.NewStandardAnalyzer(nil),
		FieldBoosts: map[string]float64{
			"title": 2.0,
			"body":  1.0,
		},
	})

	if err := idx.AddDocument(10, map[string]string{
		"title": "Go Go",
		"body":  "lang",
	}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := idx.AddDocument(20, map[string]string{
		"title": "go",
		"body":  "tool",
	}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}

	meta, err := idx.FlushSegment(segDir, "seg_000001")
	if err != nil {
		t.Fatalf("FlushSegment error: %v", err)
	}
	if meta.DocCountTotal != 2 || meta.DocCountLive != 2 {
		t.Fatalf("meta doc counts mismatch: %+v", meta)
	}
	if meta.Stats.TotalDocLen == 0 {
		t.Fatalf("meta total doc length should be > 0")
	}

	for _, name := range []string{"dict.bin", "postings.bin", "docstats.bin", "meta.json"} {
		if _, err := os.Stat(filepath.Join(segDir, name)); err != nil {
			t.Fatalf("expected %s to exist: %v", name, err)
		}
	}

	dict, err := segment.ReadDictFile(filepath.Join(segDir, "dict.bin"))
	if err != nil {
		t.Fatalf("ReadDictFile error: %v", err)
	}
	if dict.Index["go"].DF != 2 {
		t.Fatalf("expected DF(go)=2, got %d", dict.Index["go"].DF)
	}

	postingsFile, err := segment.OpenPostingsFile(filepath.Join(segDir, "postings.bin"))
	if err != nil {
		t.Fatalf("OpenPostingsFile error: %v", err)
	}
	goPostings, err := postingsFile.ReadPostingsList(dict.Index["go"])
	if err != nil {
		t.Fatalf("ReadPostingsList error: %v", err)
	}
	if len(goPostings) != 2 {
		t.Fatalf("expected 2 postings for go, got %d", len(goPostings))
	}

	stats, err := segment.ReadDocStatsFile(filepath.Join(segDir, "docstats.bin"))
	if err != nil {
		t.Fatalf("ReadDocStatsFile error: %v", err)
	}
	if len(stats.Entries) != 2 {
		t.Fatalf("expected 2 docstats entries, got %d", len(stats.Entries))
	}
}
