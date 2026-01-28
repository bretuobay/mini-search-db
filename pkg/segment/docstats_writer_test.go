package segment

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestWriteDocStats(t *testing.T) {
	entries := []DocStatsEntry{
		{DocID: 10, DocLen: 120},
		{DocID: 25, DocLen: 80},
	}

	var buf bytes.Buffer
	if err := WriteDocStats(&buf, entries); err != nil {
		t.Fatalf("WriteDocStats error: %v", err)
	}

	var expected bytes.Buffer
	expected.WriteString(docstatsMagic)
	_ = binary.Write(&expected, binary.LittleEndian, docstatsVersion)
	_ = binary.Write(&expected, binary.LittleEndian, docstatsFlags)
	_ = binary.Write(&expected, binary.LittleEndian, uint32(len(entries)))
	_ = binary.Write(&expected, binary.LittleEndian, uint32(0))

	for _, entry := range entries {
		_ = binary.Write(&expected, binary.LittleEndian, entry.DocID)
		_ = binary.Write(&expected, binary.LittleEndian, entry.DocLen)
		_ = binary.Write(&expected, binary.LittleEndian, uint32(0))
	}

	if !bytes.Equal(expected.Bytes(), buf.Bytes()) {
		t.Fatalf("docstats bytes mismatch:\nexpected: %x\nactual:   %x", expected.Bytes(), buf.Bytes())
	}
}
