package postings

import (
	"bytes"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_VarintRoundTrip(t *testing.T) {
	// Feature: minisearchdb, Property 33: Varint Encoding Round-Trip
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("varint encoding round-trip preserves value",
		prop.ForAll(
			func(x uint64) bool {
				var buf bytes.Buffer
				
				// Encode
				if err := EncodeUvarint(&buf, x); err != nil {
					return false
				}
				
				// Decode
				decoded, err := DecodeUvarint(&buf)
				if err != nil {
					return false
				}
				
				return decoded == x
			},
			gen.UInt64(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
