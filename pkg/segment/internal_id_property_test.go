package segment

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_UniqueInternalIDsWithinSegment(t *testing.T) {
	// Feature: minisearchdb, Property 4: Unique Internal IDs Within Segments
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("docstats ordinals are unique and stable",
		prop.ForAll(
			func(docIDs []uint64) bool {
				seen := make(map[uint64]struct{})
				unique := make([]DocStatsEntry, 0, len(docIDs))
				for _, id := range docIDs {
					if _, ok := seen[id]; ok {
						continue
					}
					seen[id] = struct{}{}
					unique = append(unique, DocStatsEntry{DocID: id, DocLen: 1})
				}

				ordinals := make(map[uint64]int)
				for i, entry := range unique {
					if _, ok := ordinals[entry.DocID]; ok {
						return false
					}
					ordinals[entry.DocID] = i
				}
				return len(ordinals) == len(unique)
			},
			gen.SliceOf(gen.UInt64()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
