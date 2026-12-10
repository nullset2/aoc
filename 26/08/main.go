package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func tri(n int64) int64 {
	return (n * (n + 1)) / 2
}

func charAt(seed string, p int64) byte {
	n0 := int64(len(seed))

	for p >= n0 {
		x := p - n0
		i := int64(math.Sqrt(float64(2 * x)))
		for tri(i) > x {
			i--
		}

		for tri(i+1) <= x {
			i++
		}

		j := x - tri(i)
		p = 2*i - j
	}

	return seed[p]
}

func main() {
	input := aoc.MustReadLines("input.txt")

	seed := strings.Split(input[0], ": ")[1]
	start := int64(aoc.MustAtoi(strings.Split(input[1], ": ")[1]))
	start += 1e14
	length := aoc.MustAtoi(strings.Split(input[2], ": ")[1])
	res := make([]byte, length)

	for i := range length {
		res[i] = charAt(seed, start-1+int64(i))
	}

	fmt.Println(string(res))
}
