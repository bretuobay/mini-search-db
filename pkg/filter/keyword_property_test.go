package filter

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_KeywordFilterCorrectness(t *testing.T) {
	// Feature: minisearchdb, Property 21: Keyword Filter Correctness
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("keyword equality matches only the expected value",
		prop.ForAll(
			func(fieldID uint16, value uint32, other uint32) bool {
				ctx := EvalContext{
					KeywordValue: func(id uint16) (uint32, bool) {
						if id != fieldID {
							return 0, false
						}
						return value, true
					},
				}

				match := KeywordEq{FieldID: fieldID, ValueID: value}.Evaluate(ctx)
				miss := KeywordEq{FieldID: fieldID, ValueID: other}.Evaluate(ctx)

				return match && (value == other || !miss)
			},
			gen.UInt16(),
			gen.UInt32(),
			gen.UInt32(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
