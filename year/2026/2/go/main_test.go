package main

import (
	_ "embed"
	"testing"
)

func trim(s string) string {
	if len(s) > 10 {
		return s[:10] + "...."
	}

	return s
}

//go:embed input.txt
var testInput string

func TestDay2(t *testing.T) {
	t.Run("Part1", func(t *testing.T) {
		cases := []struct {
			input    string
			expected int
		}{
			{
				input:    "roygbv",
				expected: 11,
			},
			{
				input:    "vbgyor",
				expected: 30,
			},
			{
				input:    "vvvvvv",
				expected: 35,
			},
			{
				input:    testInput,
				expected: 3697,
			},
		}

		for _, tc := range cases {
			t.Run(trim(tc.input), func(t *testing.T) {
				res := Part1([]byte(tc.input))
				if res != tc.expected {
					t.Errorf("got %d, want %d", res, tc.expected)
				}
			})
		}
	})

	t.Run("Part2", func(t *testing.T) {
		cases := []struct {
			input    string
			expected int
		}{
			{
				input:    "vrvbvg",
				expected: 33,
			},
			{
				input:    "groovyyoyo",
				expected: 55,
			},
			{
				input:    "roygbvroygbvroygbv",
				expected: 103,
			},
			{
				input:    testInput,
				expected: 6109,
			},
		}

		for _, tc := range cases {
			t.Run(trim(tc.input), func(t *testing.T) {
				res := Part2([]byte(tc.input))
				if res != tc.expected {
					t.Errorf("got %d, want %d", res, tc.expected)
				}
			})
		}
	})
}
