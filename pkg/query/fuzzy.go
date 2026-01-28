package query

import (
	"sort"

	"github.com/minisearchdb/minisearchdb/pkg/fuzzy"
)

// ExpandFuzzy expands low-DF terms with trigram candidates.
// df maps term -> document frequency; terms with df <= threshold are expanded.
func ExpandFuzzy(q Query, df map[string]uint32, trigramIndex *fuzzy.TrigramIndex, topM int, threshold uint32) Query {
	if trigramIndex == nil || topM <= 0 {
		return q
	}
	if df == nil {
		df = map[string]uint32{}
	}

	weighted := make([]WeightedTerm, 0, len(q.Terms))
	seenWeighted := make(map[string]struct{}, len(q.Terms))

	for _, term := range q.Terms {
		if _, ok := seenWeighted[term]; !ok {
			weighted = append(weighted, WeightedTerm{Term: term, Weight: 1.0})
			seenWeighted[term] = struct{}{}
		}

		if df[term] > threshold {
			continue
		}

		candidates := rankCandidates(term, trigramIndex, topM)
		for _, cand := range candidates {
			if _, ok := seenWeighted[cand]; ok {
				continue
			}
			weighted = append(weighted, WeightedTerm{Term: cand, Weight: 0.3})
			seenWeighted[cand] = struct{}{}
		}
	}

	q.WeightedTerms = weighted
	return q
}

type candidate struct {
	term string
	sim  float64
}

func rankCandidates(term string, idx *fuzzy.TrigramIndex, topM int) []string {
	termTrigrams := fuzzy.GenerateTrigrams(term)
	if len(termTrigrams) == 0 {
		return nil
	}

	seen := make(map[string]struct{})
	cands := make([]candidate, 0)
		for _, trigram := range termTrigrams {
			terms := idx.Index[trigram]
			for _, cand := range terms {
				if _, ok := seen[cand]; ok {
					continue
			}
			seen[cand] = struct{}{}
			sim := fuzzy.JaccardSimilarity(termTrigrams, fuzzy.GenerateTrigrams(cand))
			cands = append(cands, candidate{term: cand, sim: sim})
		}
	}

	sort.Slice(cands, func(i, j int) bool {
		if cands[i].sim == cands[j].sim {
			return cands[i].term < cands[j].term
		}
		return cands[i].sim > cands[j].sim
	})

	if topM > len(cands) {
		topM = len(cands)
	}
	out := make([]string, 0, topM)
	for i := 0; i < topM; i++ {
		out = append(out, cands[i].term)
	}
	return out
}
