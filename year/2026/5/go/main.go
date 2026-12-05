package main

import (
	_ "embed"
	"fmt"
	"strconv"

	"strings"
)

type op func(int) int

func appendOp(b int) op {
	return func(a int) int {
		return a*10 + b
	}
}

func multiplyOp(b int) op {
	return func(a int) int {
		return a * b
	}
}

func divideOp(b int) op {
	return func(a int) int {
		return a / b
	}
}

func replaceOp(from string, to string) op {
	return func(num int) int {
		num, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(num), from, to))
		if err != nil {
			panic(err)
		}

		return num
	}
}

func octOp() op {
	return func(a int) int {
		num, err := strconv.Atoi(strconv.FormatInt(int64(a), 8))
		if err != nil {
			panic(err)
		}

		return num
	}
}

func bkspOp() op {
	return divideOp(10)
}

func Run(ops ...op) (n int) {
	for _, o := range ops {
		n = o(n)
	}

	return
}

func Part1(ops []op) int {
	distinct := map[int]struct{}{}
	run := func(ops ...op) {
		distinct[Run(ops...)] = struct{}{}
	}

	for _, a := range ops {
		run(a)
		for _, b := range ops {
			run(a, b)
			for _, c := range ops {
				run(a, b, c)
			}
		}
	}

	s := 0
	for k := range distinct {
		s += k
	}

	return s
}

func Part2(ops []op) int {
	// fancy microwave's screen can only display at most four digits
	const maxLimit = 9999
	distinct := map[int]struct{}{}

	var process func(int)
	process = func(n int) {
		if _, ok := distinct[n]; ok {
			return
		}
		distinct[n] = struct{}{}

		for _, o := range ops {
			if newN := o(n); newN <= maxLimit && newN != n {
				process(newN)
			}
		}
	}

	process(0)

	s := 0
	for k := range distinct {
		s += k
	}

	return s
}

// [9] [*9] [/2] [1->9] [oct] [bksp]
var exampleOps = []op{
	appendOp(9),
	multiplyOp(9),
	divideOp(2),
	replaceOp("1", "9"),
	octOp(), bkspOp(),
}

// [9] [bksp] [oct] [1->9] [4] [/3] [*7] [*9] [0->7]
var inputOps = []op{
	appendOp(4), appendOp(9),
	multiplyOp(7), multiplyOp(9),
	divideOp(3),
	replaceOp("1", "9"), replaceOp("0", "7"),
	octOp(), bkspOp(),
}

func main() {
	fmt.Println("Part 1 example:", Part1(exampleOps))
	fmt.Println("Part 1:", Part1(inputOps))

	fmt.Println("Part 2 example:", Part2(exampleOps))
	fmt.Println("Part 2:", Part2(inputOps))
}
