package db

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_SegmentIDUniqueness(t *testing.T) {
	// Feature: minisearchdb, Property 27: Segment ID Uniqueness and Sequentiality
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("nextSegmentID always returns unique IDs",
		prop.ForAll(
			func(existing []uint8) bool {
				root := t.TempDir()
				idx, err := Open(root)
				if err != nil {
					return false
				}
				defer func() {
					_ = idx.Close()
				}()

				for _, v := range existing {
					segID := fmt.Sprintf("seg_%06d", int(v))
					if err := os.MkdirAll(filepath.Join(idx.segmentsDir, segID), 0o755); err != nil {
						return false
					}
				}

				seen := make(map[string]struct{})
				for i := 0; i < 5; i++ {
					segID, err := idx.nextSegmentID()
					if err != nil {
						return false
					}
					if _, ok := seen[segID]; ok {
						return false
					}
					seen[segID] = struct{}{}
				}
				return true
			},
			gen.SliceOf(gen.UInt8()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
