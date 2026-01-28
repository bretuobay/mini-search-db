package score

import (
	"sort"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_TopKConstraints(t *testing.T) {
	// Feature: minisearchdb, Property 16: Top-K Result Constraints
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("TopK returns highest scores in descending order",
		prop.ForAll(
			func(scores []float64, k uint8) bool {
				kk := int(k % 20)
				h := NewTopKHeap(kk)
				for i, score := range scores {
					h.Push(ScoredDoc{DocID: uint64(i + 1), Score: score})
				}

				results := h.Results()
				if len(results) > kk {
					return false
				}
				for i := 1; i < len(results); i++ {
					if results[i].Score > results[i-1].Score {
						return false
					}
				}

				all := make([]ScoredDoc, 0, len(scores))
				for i, score := range scores {
					all = append(all, ScoredDoc{DocID: uint64(i + 1), Score: score})
				}
				sort.Slice(all, func(i, j int) bool {
					if all[i].Score == all[j].Score {
						return all[i].DocID < all[j].DocID
					}
					return all[i].Score > all[j].Score
				})
				expectedCount := kk
				if expectedCount > len(all) {
					expectedCount = len(all)
				}
				for i := 0; i < expectedCount; i++ {
					if results[i] != all[i] {
						return false
					}
				}
				return true
			},
			gen.SliceOf(gen.Float64()),
			gen.UInt8(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
