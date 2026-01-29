package db

import (
	"path/filepath"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/query"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

func TestProperty_MergePostingsCombination(t *testing.T) {
	// Feature: minisearchdb, Property 28: Segment Merge Postings Combination
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("merge preserves term presence across segments",
		prop.ForAll(
			func(seg1 []string, seg2 []string) bool {
				root := t.TempDir()
				segmentsDir := filepath.Join(root, "segments")

				seg1IDs := make([]uint64, len(seg1))
				for i := range seg1 {
					seg1IDs[i] = uint64(i + 1)
				}
				seg2IDs := make([]uint64, len(seg2))
				for i := range seg2 {
					seg2IDs[i] = uint64(1000 + i + 1)
				}

				if err := writeSegmentFromTexts(filepath.Join(segmentsDir, "seg_000001"), "seg_000001", seg1, seg1IDs); err != nil {
					return false
				}
				if err := writeSegmentFromTexts(filepath.Join(segmentsDir, "seg_000002"), "seg_000002", seg2, seg2IDs); err != nil {
					return false
				}

				manifest := &storage.Manifest{
					Version:       1,
					Segments:      []string{"seg_000001", "seg_000002"},
					NextSegmentID: 3,
				}
				if err := manifest.Save(filepath.Join(root, "manifest.json")); err != nil {
					return false
				}

				idx, err := Open(root)
				if err != nil {
					return false
				}
				defer func() {
					_ = idx.Close()
				}()

				if err := idx.Merge(); err != nil {
					return false
				}

				results, err := idx.Search(query.Parse("go", nil), 100)
				if err != nil {
					return false
				}

				// Expect docs containing "go" from either segment (after merge).
				expected := countDocsContaining(seg1, "go") + countDocsContaining(seg2, "go")
				return len(results) == expected
			},
			gen.SliceOf(gen.AnyString()),
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

func writeSegmentFromTexts(dir, segID string, docs []string, docIDs []uint64) error {
	mem := index.NewMemIndex(index.MemIndexConfig{})
	for i, text := range docs {
		docID := docIDs[i]
		if err := mem.AddDocument(docID, map[string]string{"title": text}); err != nil {
			return err
		}
	}
	_, err := mem.FlushSegment(dir, segID)
	return err
}

func countDocsContaining(docs []string, term string) int {
	count := 0
	for _, text := range docs {
		q := query.Parse(text, nil)
		for _, t := range q.Terms {
			if t == term {
				count++
				break
			}
		}
	}
	return count
}
