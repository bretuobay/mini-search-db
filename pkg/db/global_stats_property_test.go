package db

import (
	"path/filepath"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/minisearchdb/minisearchdb/pkg/index"
	"github.com/minisearchdb/minisearchdb/pkg/storage"
)

func TestProperty_GlobalStatsAggregation(t *testing.T) {
	// Feature: minisearchdb, Property 14: Global Statistics Aggregation
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("globalStats aggregates doc counts and lengths across segments",
		prop.ForAll(
			func(first []uint64, second []uint64) bool {
				root := t.TempDir()
				segmentsDir := filepath.Join(root, "segments")

				if err := writeSegmentFromDocIDs(filepath.Join(segmentsDir, "seg_000001"), "seg_000001", first); err != nil {
					return false
				}
				if err := writeSegmentFromDocIDs(filepath.Join(segmentsDir, "seg_000002"), "seg_000002", second); err != nil {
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

				totalDocs, avgDocLen := idx.globalStats()
				expectedDocs := uint64(len(unique(first)) + len(unique(second)))
				if totalDocs != expectedDocs {
					return false
				}

				totalLen := uint64(0)
				totalLen += uint64(len(unique(first))) * 1
				totalLen += uint64(len(unique(second))) * 1
				expectedAvg := 0.0
				if expectedDocs > 0 {
					expectedAvg = float64(totalLen) / float64(expectedDocs)
				}
				if expectedDocs == 0 {
					return avgDocLen == 0
				}
				return avgDocLen == expectedAvg
			},
			gen.SliceOf(gen.UInt64()),
			gen.SliceOf(gen.UInt64()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

func writeSegmentFromDocIDs(dir, segID string, docIDs []uint64) error {
	mem := index.NewMemIndex(index.MemIndexConfig{})
	seen := make(map[uint64]struct{})
	for _, docID := range docIDs {
		if _, exists := seen[docID]; exists {
			continue
		}
		seen[docID] = struct{}{}
		if err := mem.AddDocument(docID, map[string]string{"title": "x"}); err != nil {
			return err
		}
	}
	_, err := mem.FlushSegment(dir, segID)
	return err
}

func unique(in []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(in))
	out := make([]uint64, 0, len(in))
	for _, v := range in {
		if _, exists := seen[v]; exists {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
