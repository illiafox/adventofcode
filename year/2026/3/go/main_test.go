package main

import (
	"bytes"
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

func TestDay3(t *testing.T) {
	t.Run("Part1", func(t *testing.T) {
		cases := []struct {
			input    string
			expected int
		}{
			{
				input:    "#####\n#####\n#####\n#####\n#####",
				expected: 30,
			},
			{
				input:    "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
				expected: 5,
			},
			{
				input:    "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
				expected: 2,
			},
			{
				input:    testInput,
				expected: 316,
			},
		}

		for _, tc := range cases {
			forest := bytes.Split([]byte(tc.input), []byte("\n"))
			t.Run(trim(tc.input), func(t *testing.T) {
				res := Part1(forest)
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
				input:    "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
				expected: 6,
			},
			{
				input:    "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
				expected: 6,
			},
			{
				input:    "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
				expected: 5,
			},
			{
				input:    "#######\n#######\n#######\n#######\n#######\n#######\n#######",
				expected: 196,
			},
			{
				input:    testInput,
				expected: 1273,
			},
		}

		for _, tc := range cases {
			forest := bytes.Split([]byte(tc.input), []byte("\n"))
			t.Run(trim(tc.input), func(t *testing.T) {
				res := Part2(forest)
				if res != tc.expected {
					t.Errorf("got %d, want %d", res, tc.expected)
				}
			})
		}
	})
}
