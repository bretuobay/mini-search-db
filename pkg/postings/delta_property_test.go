package postings

import (
	"bytes"
	"reflect"
	"sort"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_DeltaEncodingRoundTrip(t *testing.T) {
	// Feature: minisearchdb, Property 35: Postings Delta Encoding
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("delta encoding round-trip preserves sorted docID list",
		prop.ForAll(
			func(docIDs []uint64) bool {
				// Sort and deduplicate to ensure valid input
				if len(docIDs) == 0 {
					return true
				}
				
				sort.Slice(docIDs, func(i, j int) bool {
					return docIDs[i] < docIDs[j]
				})
				
				// Remove duplicates
				unique := []uint64{docIDs[0]}
				for i := 1; i < len(docIDs); i++ {
					if docIDs[i] != docIDs[i-1] {
						unique = append(unique, docIDs[i])
					}
				}
				docIDs = unique
				
				var buf bytes.Buffer
				
				// Encode
				if err := EncodeDeltaDocIDs(&buf, docIDs); err != nil {
					return false
				}
				
				// Decode
				decoded, err := DecodeDeltaDocIDs(&buf, len(docIDs))
				if err != nil {
					return false
				}
				
				return reflect.DeepEqual(decoded, docIDs)
			},
			gen.SliceOf(gen.UInt64()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
