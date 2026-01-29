package query

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/minisearchdb/minisearchdb/pkg/fuzzy"
)

func TestProperty_FuzzyExpansionTrigramSharing(t *testing.T) {
	// Feature: minisearchdb, Property 19: Fuzzy Expansion Trigram Sharing
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("expanded terms share at least one trigram with the query term",
		prop.ForAll(
			func(term string, candidates []string) bool {
				if term == "" {
					return true
				}
				idx := fuzzy.BuildTrigramIndex(candidates)
				q := Parse(term, nil)
				df := map[string]uint32{term: 0}
				expanded := ExpandFuzzy(q, df, idx, 5, 0)
				queryTrigrams := fuzzy.GenerateTrigrams(term)
				querySet := make(map[string]struct{}, len(queryTrigrams))
				for _, trigram := range queryTrigrams {
					querySet[trigram] = struct{}{}
				}

				for _, wt := range expanded.WeightedTerms {
					if wt.Term == term {
						continue
					}
					candTrigrams := fuzzy.GenerateTrigrams(wt.Term)
					shared := false
					for _, trigram := range candTrigrams {
						if _, ok := querySet[trigram]; ok {
							shared = true
							break
						}
					}
					if !shared {
						return false
					}
				}
				return true
			},
			gen.AnyString(),
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
