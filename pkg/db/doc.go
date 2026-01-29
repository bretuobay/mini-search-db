// Package db provides the public MiniSearchDB API for indexing and search.
//
// Example:
//
//   idx, _ := db.Open("my-index")
//   defer idx.Close()
//   _ = idx.AddDocument(1, map[string]string{"title": "go lang"})
//   _ = idx.Commit()
//   results, _ := idx.Search(query.Parse("go", nil), 10)
//   _ = results
package db
