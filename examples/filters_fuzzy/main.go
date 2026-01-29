package main

import (
	"fmt"

	"github.com/bretuobay/mini-search-db/pkg/db"
	"github.com/bretuobay/mini-search-db/pkg/filter"
	"github.com/bretuobay/mini-search-db/pkg/query"
)

func main() {
	idx, err := db.Open("./example-index-filters")
	if err != nil {
		panic(err)
	}
	defer idx.Close()

	// Add docs with stored payloads (for example purposes).
	_ = idx.AddDocumentWithStored(1, map[string]string{"title": "Bike helmet"}, []byte(`{"id":1}`))
	_ = idx.AddDocumentWithStored(2, map[string]string{"title": "Bike lock"}, []byte(`{"id":2}`))
	_ = idx.Commit()

	// Example filter expressions (field IDs are schema-defined).
	filters := []filter.Expr{
		filter.KeywordEq{FieldID: 1, ValueID: 42},
		filter.NumericRange{FieldID: 2, Min: floatPtr(10), Max: floatPtr(200), MinInclusive: true, MaxInclusive: true},
	}

	results, err := idx.SearchWithStored(query.Parse("bike", nil), 10, filters...)
	if err != nil {
		panic(err)
	}
	for _, res := range results {
		fmt.Printf("doc=%d score=%.4f stored=%s\n", res.DocID, res.Score, string(res.Stored))
	}

	_ = idx.Merge()
}

func floatPtr(v float64) *float64 { return &v }
