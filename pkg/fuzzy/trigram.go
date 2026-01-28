package fuzzy

import "sort"

// GenerateTrigrams creates trigrams with padding (^term$).
func GenerateTrigrams(term string) []string {
	padded := "^" + term + "$"
	if len(padded) < 3 {
		return []string{}
	}
	trigrams := make([]string, 0, len(padded)-2)
	for i := 0; i+3 <= len(padded); i++ {
		trigrams = append(trigrams, padded[i:i+3])
	}
	return trigrams
}

// JaccardSimilarity computes the Jaccard similarity for two trigram sets.
func JaccardSimilarity(a, b []string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	setA := make(map[string]struct{}, len(a))
	for _, t := range a {
		setA[t] = struct{}{}
	}
	setB := make(map[string]struct{}, len(b))
	for _, t := range b {
		setB[t] = struct{}{}
	}

	intersection := 0
	for t := range setA {
		if _, ok := setB[t]; ok {
			intersection++
		}
	}
	union := len(setA) + len(setB) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}

// TrigramIndex maps trigrams to terms that contain them.
type TrigramIndex struct {
	Index map[string][]string
}

// BuildTrigramIndex builds a trigram index from unique terms.
func BuildTrigramIndex(terms []string) *TrigramIndex {
	index := make(map[string][]string)
	seenTerms := make(map[string]struct{})
	for _, term := range terms {
		if _, ok := seenTerms[term]; ok {
			continue
		}
		seenTerms[term] = struct{}{}
		for _, trigram := range GenerateTrigrams(term) {
			index[trigram] = append(index[trigram], term)
		}
	}
	for trigram := range index {
		terms := index[trigram]
		sort.Strings(terms)
		index[trigram] = terms
	}
	return &TrigramIndex{Index: index}
}
