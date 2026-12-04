package main

import (
	_ "embed"
	"fmt"
	"strings"
)

func solutionLengthPossible(pattern string, l int) bool {
	first := make([]byte, l)
	for i := range pattern {
		if pattern[i] == '?' {
			continue
		}
		if first[i%l] == 0 {
			first[i%l] = pattern[i]
		}
		if first[i%l] != pattern[i] {
			return false
		}
	}

	return true
}

func Solve(pattern string) int {
	for l := 1; l <= len(pattern); l++ {
		if solutionLengthPossible(pattern, l) {
			return l
		}
	}

	panic("unreachable")
}

func cleanInput(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", "")
}

func Part1(input string) (out int) {
	for line := range strings.SplitSeq(input, "\n") {
		out += Solve(cleanInput(line))
	}

	return out
}

func Part2(input string) (out int) {
	return Solve(cleanInput(input))
}

//go:embed input.txt
var input string

func main() {
	fmt.Println("Part 1:", Part1(input))
	fmt.Println("Part 2:", Part2(input))
}
