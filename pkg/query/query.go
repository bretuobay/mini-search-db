package query

import "github.com/minisearchdb/minisearchdb/pkg/analyze"

// Query represents a parsed query.
type Query struct {
	Raw   string
	Terms []string
}

// Parse analyzes the raw query text into terms with AND semantics.
func Parse(raw string, analyzer analyze.Analyzer) Query {
	if analyzer == nil {
		analyzer = analyze.NewStandardAnalyzer(nil)
	}
	terms := analyzer.Analyze(raw)
	unique := make([]string, 0, len(terms))
	seen := make(map[string]struct{}, len(terms))
	for _, term := range terms {
		if _, exists := seen[term]; exists {
			continue
		}
		seen[term] = struct{}{}
		unique = append(unique, term)
	}
	return Query{
		Raw:   raw,
		Terms: unique,
	}
}
