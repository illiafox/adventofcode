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

func TestDay4(t *testing.T) {
	t.Run("Part1", func(t *testing.T) {
		cases := []struct {
			input    string
			expected int
		}{
			{
				input:    "?rv",
				expected: 2,
			},
			{
				input:    "rgbrgbrgbr",
				expected: 3,
			},
			{
				input:    "o??v???y",
				expected: 5,
			},
			{
				input:    "??bg?v??",
				expected: 4,
			},
			{
				input:    "??b?????",
				expected: 1,
			},
			{
				input:    "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???",
				expected: 16,
			},
			{
				input:    testInput,
				expected: 8076,
			},
		}

		for _, tc := range cases {
			t.Run(trim(tc.input), func(t *testing.T) {
				res := Part1(tc.input)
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
				input:    "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r",
				expected: 16,
			},
			{
				input:    testInput,
				expected: 1520,
			},
		}

		for _, tc := range cases {
			t.Run(trim(tc.input), func(t *testing.T) {
				res := Part2(tc.input)
				if res != tc.expected {
					t.Errorf("got %d, want %d", res, tc.expected)
				}
			})
		}
	})
}
