package main

import "testing"

func TestDay5(t *testing.T) {
	t.Run("Part1", func(t *testing.T) {
		cases := []struct {
			name     string
			ops      []op
			expected int
		}{
			{
				name:     "example",
				ops:      exampleOps,
				expected: 4268,
			},
			{
				name:     "input",
				ops:      inputOps,
				expected: 24359,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				res := Part1(tc.ops)
				if res != tc.expected {
					t.Errorf("got %d, want %d", res, tc.expected)
				}
			})
		}
	})
	t.Run("Part2", func(t *testing.T) {
		cases := []struct {
			name     string
			ops      []op
			expected int
		}{
			{
				name:     "example",
				ops:      exampleOps,
				expected: 35332647,
			},
			{
				name:     "input",
				ops:      inputOps,
				expected: 37891524,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				res := Part2(tc.ops)
				if res != tc.expected {
					t.Errorf("got %d, want %d", res, tc.expected)
				}
			})
		}
	})
}
