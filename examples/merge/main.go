package main

import (
	"fmt"

	"github.com/bretuobay/mini-search-db/pkg/db"
	"github.com/bretuobay/mini-search-db/pkg/query"
)

func main() {
	idx, err := db.OpenWithConfig("./example-index-merge", db.IndexConfig{MemFlushThreshold: 2})
	if err != nil {
		panic(err)
	}
	defer idx.Close()

	_ = idx.AddDocument(1, map[string]string{"title": "go lang"})
	_ = idx.AddDocument(2, map[string]string{"title": "go tool"})
	_ = idx.Commit()

	_ = idx.AddDocument(3, map[string]string{"title": "lang only"})
	_ = idx.AddDocument(4, map[string]string{"title": "go lang"})
	_ = idx.Commit()

	if err := idx.Merge(); err != nil {
		panic(err)
	}

	results, err := idx.Search(query.Parse("lang", nil), 10)
	if err != nil {
		panic(err)
	}

	for _, res := range results {
		fmt.Printf("doc=%d score=%.4f\n", res.DocID, res.Score)
	}
}
