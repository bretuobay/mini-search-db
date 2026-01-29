package db

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_DocumentAdditionDurability(t *testing.T) {
	// Feature: minisearchdb, Property 1: Document Addition and Commit Durability
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("documents survive commit and reopen",
		prop.ForAll(
			func(docIDs []uint64) bool {
				root := t.TempDir()
				idx, err := OpenWithConfig(root, IndexConfig{
					MemFlushThreshold: 5,
				})
				if err != nil {
					return false
				}
				defer func() {
					_ = idx.Close()
				}()

				seen := make(map[uint64]struct{})
				for _, docID := range docIDs {
					if _, exists := seen[docID]; exists {
						continue
					}
					seen[docID] = struct{}{}
					if err := idx.AddDocument(docID, map[string]string{"title": "go"}); err != nil {
						return false
					}
				}
				if err := idx.Commit(); err != nil {
					return false
				}
				if err := idx.Close(); err != nil {
					return false
				}

				reopened, err := Open(root)
				if err != nil {
					return false
				}
				defer func() {
					_ = reopened.Close()
				}()

				if len(seen) == 0 {
					return len(reopened.segments) == 0
				}
				return len(reopened.segments) > 0
			},
			gen.SliceOf(gen.UInt64()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
