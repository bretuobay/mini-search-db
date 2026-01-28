package postings

import (
	"bytes"
	"reflect"
	"testing"
)

func TestDeltaEncodingRoundTrip(t *testing.T) {
	testCases := [][]uint64{
		{},
		{1},
		{1, 2, 3, 4, 5},
		{10, 20, 30, 40, 50},
		{1, 100, 200, 1000, 10000},
		{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024},
	}

	for _, tc := range testCases {
		var buf bytes.Buffer
		
		// Encode
		err := EncodeDeltaDocIDs(&buf, tc)
		if err != nil {
			t.Fatalf("EncodeDeltaDocIDs(%v) failed: %v", tc, err)
		}
		
		// Decode
		decoded, err := DecodeDeltaDocIDs(&buf, len(tc))
		if err != nil {
			t.Fatalf("DecodeDeltaDocIDs failed for %v: %v", tc, err)
		}
		
		if !reflect.DeepEqual(decoded, tc) {
			t.Errorf("Round-trip failed: expected %v, got %v", tc, decoded)
		}
	}
}
