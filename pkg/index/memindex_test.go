package index

import (
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/analyze"
)

func TestMemIndexAddDocument(t *testing.T) {
	idx := NewMemIndex(MemIndexConfig{
		Analyzer: analyze.NewStandardAnalyzer(nil),
		FieldBoosts: map[string]float64{
			"title": 2.0,
			"body":  1.0,
		},
	})

	if err := idx.AddDocument(1, map[string]string{
		"title": "Go Go",
		"body":  "lang",
	}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := idx.AddDocument(2, map[string]string{
		"title": "go",
		"body":  "tool",
	}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}

	if idx.DocCount() != 2 {
		t.Fatalf("expected doc count 2, got %d", idx.DocCount())
	}

	docLen, ok := idx.DocLength(1)
	if !ok || docLen != 5 {
		t.Fatalf("doc 1 length mismatch: got %d (ok=%v)", docLen, ok)
	}
	docLen, ok = idx.DocLength(2)
	if !ok || docLen != 3 {
		t.Fatalf("doc 2 length mismatch: got %d (ok=%v)", docLen, ok)
	}

	goPostings := idx.TermPostings("go")
	if goPostings[1] != 4 || goPostings[2] != 2 {
		t.Fatalf("go postings mismatch: %+v", goPostings)
	}
	langPostings := idx.TermPostings("lang")
	if langPostings[1] != 1 {
		t.Fatalf("lang postings mismatch: %+v", langPostings)
	}
	toolPostings := idx.TermPostings("tool")
	if toolPostings[2] != 1 {
		t.Fatalf("tool postings mismatch: %+v", toolPostings)
	}

	if idx.DocFrequency("go") != 2 {
		t.Fatalf("go df mismatch: %d", idx.DocFrequency("go"))
	}
	if idx.DocFrequency("lang") != 1 {
		t.Fatalf("lang df mismatch: %d", idx.DocFrequency("lang"))
	}
	if idx.DocFrequency("tool") != 1 {
		t.Fatalf("tool df mismatch: %d", idx.DocFrequency("tool"))
	}

	docIDs := idx.DocIDs()
	if len(docIDs) != 2 || docIDs[0] != 1 || docIDs[1] != 2 {
		t.Fatalf("doc order mismatch: %+v", docIDs)
	}
}

func TestMemIndexAddDocumentDuplicateDocID(t *testing.T) {
	idx := NewMemIndex(MemIndexConfig{
		Analyzer: analyze.NewStandardAnalyzer(nil),
	})

	if err := idx.AddDocument(1, map[string]string{
		"title": "go",
	}); err != nil {
		t.Fatalf("AddDocument error: %v", err)
	}
	if err := idx.AddDocument(1, map[string]string{
		"title": "again",
	}); err == nil {
		t.Fatal("expected duplicate docID error")
	}
}
