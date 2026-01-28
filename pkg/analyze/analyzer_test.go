package analyze

import (
	"reflect"
	"testing"
)

func TestStandardAnalyzer_Analyze_Lowercase(t *testing.T) {
	analyzer := NewStandardAnalyzer(nil)
	
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "uppercase to lowercase",
			input:    "HELLO WORLD",
			expected: []string{"hello", "world"},
		},
		{
			name:     "mixed case",
			input:    "Hello World",
			expected: []string{"hello", "world"},
		},
		{
			name:     "already lowercase",
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analyzer.Analyze(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Analyze() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestStandardAnalyzer_Analyze_Tokenization(t *testing.T) {
	analyzer := NewStandardAnalyzer(nil)
	
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "split on spaces",
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "split on punctuation",
			input:    "hello, world!",
			expected: []string{"hello", "world"},
		},
		{
			name:     "split on special characters",
			input:    "hello@world#test",
			expected: []string{"hello", "world", "test"},
		},
		{
			name:     "preserve alphanumeric",
			input:    "test123 abc456",
			expected: []string{"test123", "abc456"},
		},
		{
			name:     "multiple delimiters",
			input:    "hello...world!!!",
			expected: []string{"hello", "world"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analyzer.Analyze(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Analyze() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestStandardAnalyzer_Analyze_Stopwords(t *testing.T) {
	stopwords := []string{"the", "a", "an", "and", "or"}
	analyzer := NewStandardAnalyzer(stopwords)
	
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "remove stopwords",
			input:    "the quick brown fox",
			expected: []string{"quick", "brown", "fox"},
		},
		{
			name:     "remove multiple stopwords",
			input:    "a cat and a dog",
			expected: []string{"cat", "dog"},
		},
		{
			name:     "no stopwords present",
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			name:     "all stopwords",
			input:    "the and or",
			expected: []string{},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analyzer.Analyze(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Analyze() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestStandardAnalyzer_Analyze_EmptyInput(t *testing.T) {
	analyzer := NewStandardAnalyzer(nil)
	
	result := analyzer.Analyze("")
	expected := []string{}
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Analyze(\"\") = %v, want %v", result, expected)
	}
}

func TestStandardAnalyzer_Analyze_OnlyPunctuation(t *testing.T) {
	analyzer := NewStandardAnalyzer(nil)
	
	result := analyzer.Analyze("!@#$%^&*()")
	expected := []string{}
	
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Analyze() = %v, want %v", result, expected)
	}
}
