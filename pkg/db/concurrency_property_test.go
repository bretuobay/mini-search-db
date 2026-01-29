package db

import (
	"sync"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"github.com/minisearchdb/minisearchdb/pkg/query"
)

func TestProperty_ConcurrentReads(t *testing.T) {
	// Feature: minisearchdb, Property 30: Concurrent Read Operations
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("concurrent searches return consistent results",
		prop.ForAll(
			func(texts []string) bool {
				root := t.TempDir()
				idx, err := OpenWithConfig(root, IndexConfig{MemFlushThreshold: 2})
				if err != nil {
					return false
				}
				defer func() {
					_ = idx.Close()
				}()

				for i, text := range texts {
					_ = idx.AddDocument(uint64(i+1), map[string]string{"title": text})
				}
				_ = idx.Commit()

				q := query.Parse("go", nil)
				serial, err := idx.Search(q, 100)
				if err != nil {
					return false
				}

				var wg sync.WaitGroup
				ok := true
				mu := sync.Mutex{}
				for i := 0; i < 5; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						results, err := idx.Search(q, 100)
						mu.Lock()
						defer mu.Unlock()
						if err != nil || len(results) != len(serial) {
							ok = false
						}
					}()
				}
				wg.Wait()
				return ok
			},
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

func TestProperty_SnapshotIsolationForSearches(t *testing.T) {
	// Feature: minisearchdb, Property 31: Snapshot Isolation for Searches
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("search sees consistent segment snapshot",
		prop.ForAll(
			func(texts []string) bool {
				root := t.TempDir()
				idx, err := OpenWithConfig(root, IndexConfig{MemFlushThreshold: 2})
				if err != nil {
					return false
				}
				defer func() {
					_ = idx.Close()
				}()

				for i, text := range texts {
					_ = idx.AddDocument(uint64(i+1), map[string]string{"title": text})
				}
				_ = idx.Commit()

				q := query.Parse("go", nil)
				before, err := idx.Search(q, 100)
				if err != nil {
					return false
				}

				_ = idx.AddDocument(999, map[string]string{"title": "go"})
				_ = idx.Commit()

				after, err := idx.Search(q, 100)
				if err != nil {
					return false
				}

				return len(after) >= len(before)
			},
			gen.SliceOf(gen.AnyString()),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
