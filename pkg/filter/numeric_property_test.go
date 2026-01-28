package filter

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_NumericRangeCorrectness(t *testing.T) {
	// Feature: minisearchdb, Property 22: Numeric Range Filter Correctness
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("numeric range matches values within bounds",
		prop.ForAll(
			func(fieldID uint16, base int64, delta uint16) bool {
				value := float64(base)
				lower := value - float64(delta)
				upper := value + float64(delta)
				ctx := EvalContext{
					NumericValue: func(id uint16) (float64, bool) {
						if id != fieldID {
							return 0, false
						}
						return value, true
					},
				}

				inRange := NumericRange{
					FieldID:      fieldID,
					Min:          &lower,
					Max:          &upper,
					MinInclusive: true,
					MaxInclusive: true,
				}
				outRange := NumericRange{
					FieldID:      fieldID,
					Min:          &upper,
					Max:          nil,
					MinInclusive: false,
					MaxInclusive: true,
				}

				return inRange.Evaluate(ctx) && !outRange.Evaluate(ctx)
			},
			gen.UInt16(),
			gen.Int64(),
			gen.UInt16(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
