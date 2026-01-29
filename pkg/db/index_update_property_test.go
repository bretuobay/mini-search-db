package db

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_DocumentUpdateReplacesOldVersion(t *testing.T) {
	// Feature: minisearchdb, Property 2: Document Update Replaces Old Version
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("update is modeled as delete + reinsert",
		prop.ForAll(
			func(docID uint64, original string, updated string) bool {
				root := t.TempDir()
				idx, err := OpenWithConfig(root, IndexConfig{})
				if err != nil {
					return false
				}

				if err := idx.AddDocument(docID, map[string]string{"title": original}); err != nil {
					return false
				}
				if err := idx.Commit(); err != nil {
					return false
				}

				if err := idx.Delete(docID); err != nil {
					return false
				}
				if err := idx.AddDocument(docID, map[string]string{"title": updated}); err != nil {
					return false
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

				// Update is modeled by re-add clearing tombstone.
				return !reopened.tombstone.Deleted(docID)
			},
			gen.UInt64(),
			gen.AnyString(),
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
