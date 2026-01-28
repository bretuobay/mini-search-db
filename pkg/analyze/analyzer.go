package analyze

import (
	"regexp"
	"strings"
)

// Analyzer defines the interface for text analysis and tokenization.
type Analyzer interface {
	Analyze(text string) []string
}

// StandardAnalyzer implements the Analyzer interface with lowercase normalization,
// tokenization on non-alphanumeric boundaries, and optional stopword filtering.
type StandardAnalyzer struct {
	stopwords map[string]bool
	tokenizer *regexp.Regexp
}

// NewStandardAnalyzer creates a new StandardAnalyzer with the given stopwords.
func NewStandardAnalyzer(stopwords []string) *StandardAnalyzer {
	stopwordMap := make(map[string]bool)
	for _, word := range stopwords {
		stopwordMap[strings.ToLower(word)] = true
	}
	
	return &StandardAnalyzer{
		stopwords: stopwordMap,
		tokenizer: regexp.MustCompile(`[^a-zA-Z0-9]+`),
	}
}

// Analyze tokenizes and normalizes the input text.
// It converts text to lowercase, splits on non-alphanumeric characters,
// and removes stopwords if configured.
func (a *StandardAnalyzer) Analyze(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)
	
	// Split on non-alphanumeric characters
	tokens := a.tokenizer.Split(text, -1)
	
	// Filter out empty tokens and stopwords
	result := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if token == "" {
			continue
		}
		if a.stopwords[token] {
			continue
		}
		result = append(result, token)
	}
	
	return result
}
