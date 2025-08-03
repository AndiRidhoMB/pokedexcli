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
		input: "  hello  world  ",
		expected: []string{"hello", "world"},
		},
		{
		input: "HELLO World",
		expected: []string{"hello", "world"},
		},
	}

	for _,c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("slice size is incorrect")
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("ouput doesn't match the expected word")
			}
		}
	}
}