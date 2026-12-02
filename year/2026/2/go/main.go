package main

import (
	_ "embed"
	"fmt"
	"slices"
)

const pattern = "roygbv"

type Node struct {
	Val  byte
	Next *Node
}

func CreateLoop(s string) (start, end *Node) {
	start = &Node{Val: s[0]}
	end = start
	for i := 1; i < len(s); i++ {
		next := &Node{Val: s[i]}
		end.Next = next
		end = next
	}

	end.Next = start
	return
}

func Part1(program []byte) (distance int) {
	start, _ := CreateLoop(pattern)
	for _, next := range program {
		start = start.Next
		distance++
		for start.Val != next {
			start = start.Next
			distance++
		}
	}

	return distance
}

func Part2(program []byte) (distance int) {
	remaining := map[byte]int{}
	for _, b := range program {
		remaining[b]++
	}

	reversed := []byte(pattern)
	slices.Reverse(reversed)
	_, end := CreateLoop(string(reversed))

	for len(remaining) > 0 {
		candidate := end
		bad := 0
		for remaining[candidate.Val] == 0 {
			candidate = candidate.Next
			bad += 1
		}

		remaining[candidate.Val] -= 1
		if remaining[candidate.Val] == 0 {
			delete(remaining, candidate.Val)
		}

		distance += len(pattern) - bad
		end = candidate
	}

	return distance
}

//go:embed input.txt
var input []byte

func main() {
	fmt.Println("Part 1:", Part1(input))
	fmt.Println("Part 2:", Part2(input))
}
