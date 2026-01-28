package fuzzy

import "testing"

func TestGenerateTrigrams(t *testing.T) {
	trigrams := GenerateTrigrams("go")
	if len(trigrams) == 0 {
		t.Fatalf("expected trigrams for short term")
	}
	if trigrams[0] != "^go" || trigrams[len(trigrams)-1] != "go$" {
		t.Fatalf("unexpected trigram padding: %+v", trigrams)
	}
}

func TestJaccardSimilarity(t *testing.T) {
	a := []string{"abc", "bcd", "cde"}
	b := []string{"bcd", "cde", "def"}
	sim := JaccardSimilarity(a, b)
	if sim <= 0 || sim >= 1 {
		t.Fatalf("expected similarity between 0 and 1, got %f", sim)
	}
	if JaccardSimilarity(a, a) != 1 {
		t.Fatalf("expected identical sets to have similarity 1")
	}
}
