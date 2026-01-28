package score

import "math"

// BM25Scorer computes BM25 scores for documents.
type BM25Scorer struct {
	K1 float64
	B  float64
}

// NewBM25Scorer constructs a BM25 scorer with defaults if zero values are provided.
func NewBM25Scorer(k1, b float64) BM25Scorer {
	if k1 == 0 {
		k1 = 1.2
	}
	if b == 0 {
		b = 0.75
	}
	return BM25Scorer{K1: k1, B: b}
}

// IDF computes the BM25 inverse document frequency.
func (s BM25Scorer) IDF(totalDocs, docFreq uint64) float64 {
	n := float64(totalDocs)
	df := float64(docFreq)
	return math.Log(1.0 + (n-df+0.5)/(df+0.5))
}

// Score computes the BM25 score contribution for a term in a document.
func (s BM25Scorer) Score(tf uint32, docLen uint32, avgDocLen float64, totalDocs, docFreq uint64) float64 {
	if tf == 0 || totalDocs == 0 {
		return 0
	}
	if avgDocLen <= 0 {
		avgDocLen = 1
	}
	idf := s.IDF(totalDocs, docFreq)
	tfFloat := float64(tf)
	dl := float64(docLen)
	norm := tfFloat + s.K1*(1.0-s.B+s.B*(dl/avgDocLen))
	return idf * (tfFloat * (s.K1 + 1.0) / norm)
}
