package fuzzy

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_TrigramIndexCompleteness(t *testing.T) {
	// Feature: minisearchdb, Property 18: Trigram Index Completeness
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("all term trigrams are indexed",
		prop.ForAll(
			func(terms []string) bool {
				idx := BuildTrigramIndex(terms)
				for _, term := range terms {
					trigrams := GenerateTrigrams(term)
					for _, trigram := range trigrams {
						if _, ok := idx.Index[trigram]; !ok {
							return false
						}
					}
				}
				return true
			},
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
