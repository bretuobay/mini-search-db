package postings

import (
	"bytes"
	"testing"
)

func TestVarintRoundTrip(t *testing.T) {
	testCases := []uint64{
		0,
		1,
		127,
		128,
		255,
		256,
		16383,
		16384,
		1<<32 - 1,
		1<<63 - 1,
	}

	for _, tc := range testCases {
		var buf bytes.Buffer
		
		// Encode
		err := EncodeUvarint(&buf, tc)
		if err != nil {
			t.Fatalf("EncodeUvarint(%d) failed: %v", tc, err)
		}
		
		// Decode
		decoded, err := DecodeUvarint(&buf)
		if err != nil {
			t.Fatalf("DecodeUvarint failed for %d: %v", tc, err)
		}
		
		if decoded != tc {
			t.Errorf("Round-trip failed: expected %d, got %d", tc, decoded)
		}
	}
}
