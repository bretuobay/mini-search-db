package segment

import (
	"bytes"
	"testing"
)

func TestTrigramIndexRoundTrip(t *testing.T) {
	postings := map[[3]byte][]uint32{
		{'^', 'g', 'o'}: {1, 3, 10},
		{'g', 'o', '$'}: {2},
	}

	var buf bytes.Buffer
	if err := WriteTrigramIndex(&buf, postings); err != nil {
		t.Fatalf("WriteTrigramIndex error: %v", err)
	}

	idx, err := ReadTrigramIndex(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ReadTrigramIndex error: %v", err)
	}
	if len(idx.Entries) != len(postings) {
		t.Fatalf("expected %d entries, got %d", len(postings), len(idx.Entries))
	}

	for trigram, terms := range postings {
		entry, ok := idx.Index[trigram]
		if !ok {
			t.Fatalf("missing trigram %q", string(trigram[:]))
		}
		readTerms, err := ReadTrigramPostings(bytes.NewReader(buf.Bytes()), entry)
		if err != nil {
			t.Fatalf("ReadTrigramPostings error: %v", err)
		}
		if len(readTerms) != len(terms) {
			t.Fatalf("term count mismatch for %q", string(trigram[:]))
		}
		for i := range readTerms {
			if readTerms[i] != terms[i] {
				t.Fatalf("term mismatch for %q: %v vs %v", string(trigram[:]), readTerms, terms)
			}
		}
	}
}
