package score

import (
	"container/heap"
	"sort"
)

// ScoredDoc represents a document score pair.
type ScoredDoc struct {
	DocID uint64
	Score float64
}

// TopKHeap tracks the top K scoring documents.
type TopKHeap struct {
	k    int
	data scoredDocHeap
}

// NewTopKHeap constructs a TopKHeap for the given k.
func NewTopKHeap(k int) *TopKHeap {
	h := &TopKHeap{
		k:    k,
		data: scoredDocHeap{},
	}
	heap.Init(&h.data)
	return h
}

// Push inserts a scored document and keeps only the top K entries.
func (h *TopKHeap) Push(doc ScoredDoc) {
	if h.k <= 0 {
		return
	}
	if h.data.Len() < h.k {
		heap.Push(&h.data, doc)
		return
	}
	if h.data.Len() == 0 || doc.Score <= h.data[0].Score {
		return
	}
	h.data[0] = doc
	heap.Fix(&h.data, 0)
}

// Results returns the stored documents sorted by descending score.
func (h *TopKHeap) Results() []ScoredDoc {
	out := make([]ScoredDoc, len(h.data))
	copy(out, h.data)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].DocID < out[j].DocID
		}
		return out[i].Score > out[j].Score
	})
	return out
}

type scoredDocHeap []ScoredDoc

func (h scoredDocHeap) Len() int           { return len(h) }
func (h scoredDocHeap) Less(i, j int) bool { return h[i].Score < h[j].Score }
func (h scoredDocHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *scoredDocHeap) Push(x interface{}) {
	*h = append(*h, x.(ScoredDoc))
}

func (h *scoredDocHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
