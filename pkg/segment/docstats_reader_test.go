package segment

import (
	"bytes"
	"testing"
)

func TestReadDocStats(t *testing.T) {
	entries := []DocStatsEntry{
		{DocID: 10, DocLen: 120},
		{DocID: 25, DocLen: 80},
	}

	var buf bytes.Buffer
	if err := WriteDocStats(&buf, entries); err != nil {
		t.Fatalf("WriteDocStats error: %v", err)
	}

	table, err := ReadDocStats(&buf)
	if err != nil {
		t.Fatalf("ReadDocStats error: %v", err)
	}

	if len(table.Entries) != len(entries) {
		t.Fatalf("entry count mismatch: got %d want %d", len(table.Entries), len(entries))
	}
	for i, entry := range table.Entries {
		if entry != entries[i] {
			t.Fatalf("entry mismatch at %d: got %+v want %+v", i, entry, entries[i])
		}
	}
}
