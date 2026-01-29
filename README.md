# MiniSearchDB

MiniSearchDB is a lightweight, embedded text search database with a focus on simple, deterministic behavior and a clear on-disk format.

## Quickstart

```bash
# run the basic example

go run ./examples/basic
```

## Basic usage

```go
package main

import (
  "github.com/bretuobay/mini-search-db/pkg/db"
  "github.com/bretuobay/mini-search-db/pkg/query"
)

func main() {
  idx, _ := db.Open("./my-index")
  defer idx.Close()

  _ = idx.AddDocument(1, map[string]string{"title": "go lang"})
  _ = idx.Commit()

  results, _ := idx.Search(query.Parse("go", nil), 10)
  _ = results
}
```

## Docs

- Product requirements: `PRODUCT_REQUIREMENTS_DOCUMENT.md`
- Technical design: `TECHNICAL_DESIGN_DOCUMENT.md`
- File formats: `FILE_FORMAT_SPECIFICATION.md`

## Examples

- `examples/basic`
- `examples/filters_fuzzy`
- `examples/merge`
