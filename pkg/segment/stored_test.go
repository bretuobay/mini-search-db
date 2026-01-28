package segment

import (
	"bytes"
	"testing"
)

func TestStoredRoundTrip(t *testing.T) {
	records := []StoredRecord{
		{DocID: 1, Payload: []byte("hello")},
		{DocID: 2, Payload: []byte("world")},
	}

	var buf bytes.Buffer
	if err := WriteStored(&buf, records); err != nil {
		t.Fatalf("WriteStored error: %v", err)
	}

	reader, err := ReadStoredIndex(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("ReadStoredIndex error: %v", err)
	}

	got, ok, err := reader.Get(1)
	if err != nil || !ok {
		t.Fatalf("Get error: %v ok=%v", err, ok)
	}
	if string(got) != "hello" {
		t.Fatalf("payload mismatch: %s", string(got))
	}
}
