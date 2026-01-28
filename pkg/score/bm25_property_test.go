package score

import (
	"math"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_BM25FormulaCorrectness(t *testing.T) {
	// Feature: minisearchdb, Property 12: BM25 Score Formula Correctness
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("BM25 score matches formula",
		prop.ForAll(
			func(tf uint32, docLen uint32, avgDocLen float64, totalDocs uint64, docFreq uint64) bool {
				if totalDocs == 0 {
					totalDocs = 1
				}
				if docFreq > totalDocs {
					docFreq = totalDocs
				}
				if avgDocLen <= 0 || math.IsNaN(avgDocLen) || math.IsInf(avgDocLen, 0) {
					avgDocLen = 1
				}

				scorer := NewBM25Scorer(1.2, 0.75)
				score := scorer.Score(tf, docLen, avgDocLen, totalDocs, docFreq)

				idf := math.Log(1.0 + (float64(totalDocs)-float64(docFreq)+0.5)/(float64(docFreq)+0.5))
				tfFloat := float64(tf)
				dl := float64(docLen)
				norm := tfFloat + scorer.K1*(1.0-scorer.B+scorer.B*(dl/avgDocLen))
				expected := 0.0
				if tf != 0 {
					expected = idf * (tfFloat * (scorer.K1 + 1.0) / norm)
				}

				return math.Abs(score-expected) < 1e-9
			},
			gen.UInt32(),
			gen.UInt32(),
			gen.Float64(),
			gen.UInt64(),
			gen.UInt64(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
