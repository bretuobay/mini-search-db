package segment

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_LittleEndianEncoding(t *testing.T) {
	// Feature: minisearchdb, Property 32: Little-Endian Integer Encoding
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("uint32 encodes as little-endian bytes",
		prop.ForAll(
			func(x uint32) bool {
				var buf bytes.Buffer
				if err := binary.Write(&buf, binary.LittleEndian, x); err != nil {
					return false
				}
				b := buf.Bytes()
				if len(b) != 4 {
					return false
				}
				return b[0] == byte(x) &&
					b[1] == byte(x>>8) &&
					b[2] == byte(x>>16) &&
					b[3] == byte(x>>24)
			},
			gen.UInt32(),
		))

	properties.Property("uint64 encodes as little-endian bytes",
		prop.ForAll(
			func(x uint64) bool {
				var buf bytes.Buffer
				if err := binary.Write(&buf, binary.LittleEndian, x); err != nil {
					return false
				}
				b := buf.Bytes()
				if len(b) != 8 {
					return false
				}
				return b[0] == byte(x) &&
					b[1] == byte(x>>8) &&
					b[2] == byte(x>>16) &&
					b[3] == byte(x>>24) &&
					b[4] == byte(x>>32) &&
					b[5] == byte(x>>40) &&
					b[6] == byte(x>>48) &&
					b[7] == byte(x>>56)
			},
			gen.UInt64(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
