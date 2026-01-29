package main

import (
	"fmt"

	"github.com/bretuobay/mini-search-db/pkg/db"
	"github.com/bretuobay/mini-search-db/pkg/query"
)

func main() {
	idx, err := db.Open("./example-index-basic")
	if err != nil {
		panic(err)
	}
	defer idx.Close()

	_ = idx.AddDocument(1, map[string]string{"title": "Go programming"})
	_ = idx.AddDocument(2, map[string]string{"title": "Rust language"})
	_ = idx.AddDocument(3, map[string]string{"title": "Go concurrency"})
	_ = idx.Commit()

	results, err := idx.Search(query.Parse("go", nil), 10)
	if err != nil {
		panic(err)
	}

	for _, res := range results {
		fmt.Printf("doc=%d score=%.4f\n", res.DocID, res.Score)
	}
}
