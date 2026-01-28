package analyze

import (
	"strings"
	"testing"
	"unicode"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestProperty_AnalyzerProducesLowercaseTokens(t *testing.T) {
	// Feature: minisearchdb, Property 5: Analyzer Produces Lowercase Tokens
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("all tokens produced by analyzer are lowercase",
		prop.ForAll(
			func(text string) bool {
				analyzer := NewStandardAnalyzer(nil)
				tokens := analyzer.Analyze(text)
				
				// For each token, verify all characters are lowercase
				for _, token := range tokens {
					for _, char := range token {
						// Check if character is a letter and if so, verify it's lowercase
						if unicode.IsLetter(char) && !unicode.IsLower(char) {
							return false
						}
					}
				}
				
				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

func TestProperty_AnalyzerLowercaseWithUppercaseInput(t *testing.T) {
	// Feature: minisearchdb, Property 5: Analyzer Produces Lowercase Tokens
	// This property specifically tests that uppercase input produces lowercase output
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("uppercase input produces lowercase tokens",
		prop.ForAll(
			func(text string) bool {
				// Skip if text has no uppercase letters
				hasUppercase := false
				for _, char := range text {
					if unicode.IsUpper(char) {
						hasUppercase = true
						break
					}
				}
				
				if !hasUppercase {
					return true // Skip this test case
				}
				
				analyzer := NewStandardAnalyzer(nil)
				tokens := analyzer.Analyze(text)
				
				// Verify all tokens are lowercase
				for _, token := range tokens {
					if token != strings.ToLower(token) {
						return false
					}
				}
				
				return true
			},
			gen.AnyString(),
		))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}

