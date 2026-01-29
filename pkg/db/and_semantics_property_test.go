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

func TestProperty_ANDQuerySemantics(t *testing.T) {
	// Feature: minisearchdb, Property 15: AND Query Semantics
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("only documents containing all terms are returned",
		prop.ForAll(
			func(docs []string) bool {
				root := t.TempDir()
				segmentsDir := filepath.Join(root, "segments")

				mem := index.NewMemIndex(index.MemIndexConfig{})
				for i, text := range docs {
					docID := uint64(i + 1)
					if err := mem.AddDocument(docID, map[string]string{"title": text}); err != nil {
						return false
					}
				}
				segments := []string{}
				docCount := uint64(len(docs))
				var avgDocLen float64
				if docCount > 0 {
					segID := "seg_000001"
					segDir := filepath.Join(segmentsDir, segID)
					meta, err := mem.FlushSegment(segDir, segID)
					if err != nil {
						return false
					}
					segments = append(segments, segID)
					docCount = meta.DocCountLive
					if docCount > 0 {
						avgDocLen = float64(meta.Stats.TotalDocLen) / float64(docCount)
					}
				}

				manifest := &storage.Manifest{
					Version:       1,
					Segments:      segments,
					NextSegmentID: 2,
					DocCountLive:  docCount,
					AvgDocLen:     avgDocLen,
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

				q := query.Parse("go lang", nil)
				results, err := idx.Search(q, 100)
				if err != nil {
					return false
				}

				// Expected: docs that contain both "go" and "lang" tokens.
				for _, res := range results {
					text := docs[int(res.DocID)-1]
					terms := query.Parse(text, nil).Terms
					hasGo := contains(terms, "go")
					hasLang := contains(terms, "lang")
					if !hasGo || !hasLang {
						return false
					}
				}
				return true
			},
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

func contains(terms []string, term string) bool {
	for _, t := range terms {
		if t == term {
			return true
		}
	}
	return false
}
