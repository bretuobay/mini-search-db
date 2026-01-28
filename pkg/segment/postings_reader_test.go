package segment

import (
	"bytes"
	"testing"
)

func TestPostingsReaderRoundTrip(t *testing.T) {
	lists := []PostingsList{
		{
			Term: "alpha",
			Postings: []Posting{
				{DocID: 1, TF: 2},
				{DocID: 10, TF: 1},
			},
		},
		{
			Term: "beta",
			Postings: []Posting{
				{DocID: 3, TF: 4},
			},
		},
	}

	var buf bytes.Buffer
	entries, err := WritePostings(&buf, lists)
	if err != nil {
		t.Fatalf("WritePostings error: %v", err)
	}

	for i, entry := range entries {
		got, err := ReadPostingsList(bytes.NewReader(buf.Bytes()), entry)
		if err != nil {
			t.Fatalf("ReadPostingsList error: %v", err)
		}
		if len(got) != len(lists[i].Postings) {
			t.Fatalf("postings length mismatch: got %d want %d", len(got), len(lists[i].Postings))
		}
		for j, posting := range got {
			want := lists[i].Postings[j]
			if posting.DocID != want.DocID || posting.TF != want.TF {
				t.Fatalf("postings mismatch: got %+v want %+v", posting, want)
			}
		}
	}
}
