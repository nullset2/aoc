package main

import (
	"fmt"
	"slices"

	"github.com/nullset2/aoc/aoc"
)

func main() {

	res := 0
	for _, s := range aoc.MustReadLines("aoc_15_2.txt") {
		dims := aoc.MustSplitInts(s, "x")
		l, w, h := dims[0], dims[1], dims[2]
		p1 := 2 * (l + w)
		p2 := 2 * (w + h)
		p3 := 2 * (h + l)
		r := l * w * h

		perimeters := []int{p1, p2, p3}
		slices.Sort(perimeters)

		res += r + perimeters[0]
	}
	fmt.Println(res)
	return
}
