package segment

import (
	"bytes"
	"testing"
)

func TestReadDict(t *testing.T) {
	entries := []DictEntry{
		{Term: "beta", PostingsOffset: 10, PostingsLen: 5, DF: 2},
		{Term: "alpha", PostingsOffset: 20, PostingsLen: 7, DF: 1},
	}

	var buf bytes.Buffer
	if err := WriteDict(&buf, entries); err != nil {
		t.Fatalf("WriteDict error: %v", err)
	}

	dict, err := ReadDict(&buf)
	if err != nil {
		t.Fatalf("ReadDict error: %v", err)
	}

	if len(dict.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(dict.Entries))
	}
	if dict.Entries[0].Term != "alpha" || dict.Entries[1].Term != "beta" {
		t.Fatalf("entries not sorted: %+v", dict.Entries)
	}
	alpha := dict.Index["alpha"]
	if alpha.PostingsOffset != 20 || alpha.PostingsLen != 7 || alpha.DF != 1 {
		t.Fatalf("alpha entry mismatch: %+v", alpha)
	}
}
