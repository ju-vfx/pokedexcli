package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "    hello  world   ",
			expected: []string{"hello", "world"},
		},
		{
			input: "    ",
			expected: []string{},
		},
		{
			input: " Hello  woRld  ",
			expected: []string{"hello", "world"},
		},
		{
			input: "    hello ",
			expected: []string{"hello"},
		},
	}


	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Length mismatch. Expected %d, got %d", len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Words do not match. Expected %s, got %s", expectedWord, word)
			}
		}
	}
}