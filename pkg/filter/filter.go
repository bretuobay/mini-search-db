package filter

// EvalContext provides accessors for keyword and numeric values.
type EvalContext struct {
	KeywordValue func(fieldID uint16) (uint32, bool)
	NumericValue func(fieldID uint16) (float64, bool)
}

// Expr represents a filter expression.
type Expr interface {
	Evaluate(ctx EvalContext) bool
}

// KeywordEq matches keyword field equality.
type KeywordEq struct {
	FieldID uint16
	ValueID uint32
}

// Evaluate returns true if the keyword field equals the expected value.
func (k KeywordEq) Evaluate(ctx EvalContext) bool {
	if ctx.KeywordValue == nil {
		return false
	}
	val, ok := ctx.KeywordValue(k.FieldID)
	return ok && val == k.ValueID
}

// NumericRange matches numeric fields within a range.
type NumericRange struct {
	FieldID      uint16
	Min          *float64
	Max          *float64
	MinInclusive bool
	MaxInclusive bool
}

// Evaluate returns true if the numeric field is within range.
func (r NumericRange) Evaluate(ctx EvalContext) bool {
	if ctx.NumericValue == nil {
		return false
	}
	val, ok := ctx.NumericValue(r.FieldID)
	if !ok {
		return false
	}
	if r.Min != nil {
		if r.MinInclusive {
			if val < *r.Min {
				return false
			}
		} else if val <= *r.Min {
			return false
		}
	}
	if r.Max != nil {
		if r.MaxInclusive {
			if val > *r.Max {
				return false
			}
		} else if val >= *r.Max {
			return false
		}
	}
	return true
}

// And requires all sub-expressions to match.
type And struct {
	Exprs []Expr
}

// Evaluate returns true if all sub-expressions evaluate to true.
func (a And) Evaluate(ctx EvalContext) bool {
	for _, expr := range a.Exprs {
		if expr == nil {
			return false
		}
		if !expr.Evaluate(ctx) {
			return false
		}
	}
	return true
}
