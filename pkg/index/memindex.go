package index

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/minisearchdb/minisearchdb/pkg/analyze"
	"github.com/minisearchdb/minisearchdb/pkg/fuzzy"
	"github.com/minisearchdb/minisearchdb/pkg/segment"
)

// MemIndexConfig configures MemIndex.
type MemIndexConfig struct {
	Analyzer    analyze.Analyzer
	FieldBoosts map[string]float64
}

// MemIndex provides in-memory indexing before flushing to a segment.
type MemIndex struct {
	analyzer    analyze.Analyzer
	fieldBoosts map[string]float64

	postings  map[string]map[uint64]float64
	docLens   map[uint64]uint32
	docOrder  []uint64
	docCount  uint64
	docFreq   map[string]uint32
}

// NewMemIndex constructs a MemIndex with the provided configuration.
func NewMemIndex(cfg MemIndexConfig) *MemIndex {
	analyzer := cfg.Analyzer
	if analyzer == nil {
		analyzer = analyze.NewStandardAnalyzer(nil)
	}
	boosts := make(map[string]float64, len(cfg.FieldBoosts))
	for field, boost := range cfg.FieldBoosts {
		boosts[field] = boost
	}

	return &MemIndex{
		analyzer:    analyzer,
		fieldBoosts: boosts,
		postings:    make(map[string]map[uint64]float64),
		docLens:     make(map[uint64]uint32),
		docOrder:    make([]uint64, 0),
		docFreq:     make(map[string]uint32),
	}
}

// AddDocument indexes the provided text fields for docID.
func (m *MemIndex) AddDocument(docID uint64, textFields map[string]string) error {
	if _, exists := m.docLens[docID]; exists {
		return fmt.Errorf("docID %d already indexed", docID)
	}

	docTermTF := make(map[string]float64)
	seenTerms := make(map[string]struct{})
	var docLen float64

	for field, value := range textFields {
		if value == "" {
			continue
		}
		tokens := m.analyzer.Analyze(value)
		if len(tokens) == 0 {
			continue
		}
		boost := m.fieldBoosts[field]
		if boost == 0 {
			boost = 1.0
		}

		docLen += boost * float64(len(tokens))

		fieldCounts := make(map[string]uint32)
		for _, token := range tokens {
			fieldCounts[token]++
		}
		for term, count := range fieldCounts {
			docTermTF[term] += boost * float64(count)
			seenTerms[term] = struct{}{}
		}
	}

	for term, tf := range docTermTF {
		postingsMap, ok := m.postings[term]
		if !ok {
			postingsMap = make(map[uint64]float64)
			m.postings[term] = postingsMap
		}
		postingsMap[docID] = tf
	}
	for term := range seenTerms {
		m.docFreq[term]++
	}

	m.docLens[docID] = uint32(math.Round(docLen))
	m.docOrder = append(m.docOrder, docID)
	m.docCount++
	return nil
}

// TermPostings returns weighted term frequencies for the term.
func (m *MemIndex) TermPostings(term string) map[uint64]float64 {
	return m.postings[term]
}

// DocLength returns the stored document length for docID.
func (m *MemIndex) DocLength(docID uint64) (uint32, bool) {
	dl, ok := m.docLens[docID]
	return dl, ok
}

// DocFrequency returns the document frequency for a term.
func (m *MemIndex) DocFrequency(term string) uint32 {
	return m.docFreq[term]
}

// DocIDs returns docIDs in insertion order.
func (m *MemIndex) DocIDs() []uint64 {
	return append([]uint64(nil), m.docOrder...)
}

// DocCount returns the number of indexed documents.
func (m *MemIndex) DocCount() uint64 {
	return m.docCount
}

// FlushSegment writes the in-memory index to a segment directory.
func (m *MemIndex) FlushSegment(dir string, segmentID string) (*segment.SegmentMeta, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	terms := make([]string, 0, len(m.postings))
	for term := range m.postings {
		terms = append(terms, term)
	}
	sort.Strings(terms)

	lists := make([]segment.PostingsList, 0, len(terms))
	for _, term := range terms {
		postingsMap := m.postings[term]
		docIDs := make([]uint64, 0, len(postingsMap))
		for docID := range postingsMap {
			docIDs = append(docIDs, docID)
		}
		sort.Slice(docIDs, func(i, j int) bool { return docIDs[i] < docIDs[j] })

		postingsList := make([]segment.Posting, 0, len(docIDs))
		for _, docID := range docIDs {
			tfFloat := postingsMap[docID]
			tf := uint32(math.Round(tfFloat))
			if tf == 0 {
				tf = 1
			}
			postingsList = append(postingsList, segment.Posting{
				DocID: docID,
				TF:    tf,
			})
		}

		lists = append(lists, segment.PostingsList{
			Term:     term,
			Postings: postingsList,
		})
	}

	postingsPath := filepath.Join(dir, "postings.bin")
	dictEntries, err := segment.WritePostingsFile(postingsPath, lists)
	if err != nil {
		return nil, err
	}

	dictPath := filepath.Join(dir, "dict.bin")
	if err := segment.WriteDictFile(dictPath, dictEntries); err != nil {
		return nil, err
	}

	if err := writeTrigrams(dir, terms); err != nil {
		return nil, err
	}

	docstats := make([]segment.DocStatsEntry, 0, len(m.docOrder))
	var totalDocLen uint64
	for _, docID := range m.docOrder {
		docLen, ok := m.docLens[docID]
		if !ok {
			return nil, fmt.Errorf("missing doc length for docID %d", docID)
		}
		docstats = append(docstats, segment.DocStatsEntry{
			DocID:  docID,
			DocLen: docLen,
		})
		totalDocLen += uint64(docLen)
	}

	docstatsPath := filepath.Join(dir, "docstats.bin")
	if err := segment.WriteDocStatsFile(docstatsPath, docstats); err != nil {
		return nil, err
	}

	meta := segment.SegmentMeta{
		SegmentID:     segmentID,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339Nano),
		DocCountTotal: uint64(len(m.docOrder)),
		DocCountLive:  uint64(len(m.docOrder)),
		Stats: segment.SegmentStats{
			TotalDocLen: totalDocLen,
		},
	}

	metaPath := filepath.Join(dir, "meta.json")
	if err := segment.WriteSegmentMeta(metaPath, meta); err != nil {
		return nil, err
	}

	return &meta, nil
}

func writeTrigrams(dir string, terms []string) error {
	if len(terms) == 0 {
		return nil
	}
	trigramMap := make(map[[3]byte][]uint32)
	for termID, term := range terms {
		for _, trigram := range fuzzy.GenerateTrigrams(term) {
			var key [3]byte
			copy(key[:], trigram)
			trigramMap[key] = append(trigramMap[key], uint32(termID))
		}
	}
	path := filepath.Join(dir, "trigrams.bin")
	return segment.WriteTrigramIndexFile(path, trigramMap)
}
