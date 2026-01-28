package filter

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_FilterAndSemantics(t *testing.T) {
	// Feature: minisearchdb, Property 23: Multiple Filter AND Semantics
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("AND requires all filters to match",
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
				exprs := And{
					Exprs: []Expr{
						KeywordEq{FieldID: fieldID, ValueID: value},
						KeywordEq{FieldID: fieldID, ValueID: other},
					},
				}
				if value == other {
					return exprs.Evaluate(ctx)
				}
				return !exprs.Evaluate(ctx)
			},
			gen.UInt16(),
			gen.UInt32(),
			gen.UInt32(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
