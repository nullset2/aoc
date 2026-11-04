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
		a1 := l * w
		a2 := w * h
		a3 := h * l

		areas := []int{a1, a2, a3}
		slices.Sort(areas)

		res += 2*(a1+a2+a3) + areas[0]
	}
	fmt.Println(res)
	return
}
