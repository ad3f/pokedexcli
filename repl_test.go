package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "  POKÉMON  GO  ",
			expected: []string{"pokémon", "go"},
		},
		{
			input:    "single",
			expected: []string{"single"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "multiple    spaces    between",
			expected: []string{"multiple", "spaces", "between"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		
		// Check length first
		if len(actual) != len(c.expected) {
			t.Errorf("Length mismatch for input '%s': expected %d, got %d", 
				c.input, len(c.expected), len(actual))
			continue
		}

		// Check each word
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Word mismatch for input '%s' at index %d: expected '%s', got '%s'", 
					c.input, i, expectedWord, word)
			}
		}
	}
}
