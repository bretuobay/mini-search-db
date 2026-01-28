package query

import (
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/fuzzy"
)

func TestExpandFuzzyAddsCandidates(t *testing.T) {
	idx := fuzzy.BuildTrigramIndex([]string{"bike", "bikes", "book"})
	q := Parse("biek", nil)
	df := map[string]uint32{"biek": 0}

	expanded := ExpandFuzzy(q, df, idx, 2, 0)
	if len(expanded.WeightedTerms) < 2 {
		t.Fatalf("expected fuzzy expansion to add candidates")
	}
	found := false
	for _, wt := range expanded.WeightedTerms {
		if wt.Term == "bike" && wt.Weight == 0.3 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected 'bike' candidate with weight 0.3")
	}
}
