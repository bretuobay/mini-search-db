package index

import (
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/minisearchdb/minisearchdb/pkg/analyze"
)

type testDoc struct {
	ID   uint64
	Text string
}

func TestProperty_PostingsListCorrectness(t *testing.T) {
	// Feature: minisearchdb, Property 9: Postings Lists Contain Correct DocIDs and Term Frequencies
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	docGen := gen.Struct(reflect.TypeOf(testDoc{}), map[string]gopter.Gen{
		"ID":   gen.UInt64(),
		"Text": gen.AnyString(),
	})

	properties.Property("postings lists reflect per-doc term frequencies",
		prop.ForAll(
			func(docs []testDoc) bool {
				analyzer := analyze.NewStandardAnalyzer(nil)
				idx := NewMemIndex(MemIndexConfig{Analyzer: analyzer})

				expected := make(map[string]map[uint64]uint32)
				seen := make(map[uint64]struct{})
				for _, doc := range docs {
					if _, exists := seen[doc.ID]; exists {
						continue
					}
					seen[doc.ID] = struct{}{}
					if err := idx.AddDocument(doc.ID, map[string]string{"body": doc.Text}); err != nil {
						return false
					}
					for _, token := range analyzer.Analyze(doc.Text) {
						termMap, ok := expected[token]
						if !ok {
							termMap = make(map[uint64]uint32)
							expected[token] = termMap
						}
						termMap[doc.ID]++
					}
				}

				for term, termMap := range expected {
					postings := idx.TermPostings(term)
					if len(postings) != len(termMap) {
						return false
					}
					for docID, count := range termMap {
						if postings[docID] != float64(count) {
							return false
						}
					}
				}
				return true
			},
			gen.SliceOf(docGen),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
