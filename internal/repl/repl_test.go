package repl

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "    hello    world    ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "   spaces   everywhere   ",
			expected: []string{"spaces", "everywhere"},
		},
		{
			input:    "hello\tworld\ttabs",
			expected: []string{"hello", "world", "tabs"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if !slices.Equal(actual, c.expected) {
			t.Errorf("cleanInput(%q) = %v, expected %v", c.input, actual, c.expected)
		}
	}
}
