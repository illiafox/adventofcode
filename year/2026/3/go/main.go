package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"fmt"
	"slices"
)

const (
	tree byte = '#'
)

func Part1(forest [][]byte) (squares int) {
	rows := len(forest)
	cols := len(forest[0])

	for i := range rows {
		for j := range cols {
			if forest[i][j] != tree {
				continue
			}

			for step := 1; i+step < rows && j+step < cols; step++ {
				down := forest[i+step][j]
				diag := forest[i+step][j+step]
				right := forest[i][j+step]
				if down == tree && right == tree && diag == tree {
					squares++
				}
			}
		}
	}

	return squares
}

type Point struct {
	x, y int
}

func Part2(forest [][]byte) (squares int) {
	rows := len(forest)
	cols := len(forest[0])

	var trees []Point
	treeSet := make(map[Point]struct{})
	for i := range rows {
		for j := range cols {
			if forest[i][j] == tree {
				p := Point{j, i}
				trees = append(trees, p)
				treeSet[p] = struct{}{}
			}
		}
	}

	seen := make(map[[4]Point]struct{})

	checkQuad := func(p1, p2, p3, p4 Point) {
		if _, ok := treeSet[p3]; !ok {
			return
		}
		if _, ok := treeSet[p4]; !ok {
			return
		}

		key := [4]Point{p1, p2, p3, p4}
		slices.SortFunc(key[:], func(m, z Point) int {
			if m.x != z.x {
				if m.x < z.x {
					return -1
				}
				return 1
			}

			return cmp.Compare(m.y, z.y)
		})

		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			squares++
		}
	}

	for i := range trees {
		for j := i + 1; j < len(trees); j++ {
			a := trees[i]
			b := trees[j]

			dx := b.x - a.x
			dy := b.y - a.y

			c1 := Point{a.x - dy, a.y + dx}
			d1 := Point{b.x - dy, b.y + dx}
			checkQuad(a, b, c1, d1)

			c2 := Point{a.x + dy, a.y - dx}
			d2 := Point{b.x + dy, b.y - dx}
			checkQuad(a, b, c2, d2)
		}
	}

	return squares
}

//go:embed input.txt
var input []byte

func main() {
	forest := bytes.Split(input, []byte("\n"))

	fmt.Println("Part 1:", Part1(forest))
	fmt.Println("Parallel")
	fmt.Println("Part 2:", Part2(forest))
}
