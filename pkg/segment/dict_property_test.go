package segment

import (
	"bytes"
	"encoding/binary"
	"sort"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_DictionaryTermSorting(t *testing.T) {
	// Feature: minisearchdb, Property 34: Dictionary Term Sorting
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("dict.bin entries are sorted lexicographically by term",
		prop.ForAll(
			func(terms []string) bool {
				unique := make(map[string]struct{}, len(terms))
				filtered := make([]string, 0, len(terms))
				for _, term := range terms {
					if term == "" {
						continue
					}
					if _, exists := unique[term]; exists {
						continue
					}
					unique[term] = struct{}{}
					filtered = append(filtered, term)
				}

				entries := make([]DictEntry, 0, len(filtered))
				for i, term := range filtered {
					entries = append(entries, DictEntry{
						Term:           term,
						PostingsOffset: uint64(i * 10),
						PostingsLen:    5,
						DF:             1,
					})
				}

				var buf bytes.Buffer
				if err := WriteDict(&buf, entries); err != nil {
					return false
				}

				data := buf.Bytes()
				if len(data) < 24 {
					return false
				}
				termCount := binary.LittleEndian.Uint32(data[16:20])

				offset := 24
				decoded := make([]string, 0, termCount)
				for i := uint32(0); i < termCount; i++ {
					if offset+2 > len(data) {
						return false
					}
					termLen := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
					offset += 2
					if offset+termLen > len(data) {
						return false
					}
					decoded = append(decoded, string(data[offset:offset+termLen]))
					offset += termLen
					if offset+8+4+4 > len(data) {
						return false
					}
					offset += 8 + 4 + 4
				}

				if !sort.StringsAreSorted(decoded) {
					return false
				}
				return len(decoded) == len(entries)
			},
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
