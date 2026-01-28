package query

import (
	"testing"

	"github.com/minisearchdb/minisearchdb/pkg/analyze"
)

func TestParseQuery(t *testing.T) {
	analyzer := analyze.NewStandardAnalyzer(nil)
	q := Parse("Go go! Lang", analyzer)
	if q.Raw != "Go go! Lang" {
		t.Fatalf("raw mismatch: %s", q.Raw)
	}
	if len(q.Terms) != 2 {
		t.Fatalf("expected 2 terms, got %d: %+v", len(q.Terms), q.Terms)
	}
	if q.Terms[0] != "go" || q.Terms[1] != "lang" {
		t.Fatalf("unexpected terms: %+v", q.Terms)
	}
}
