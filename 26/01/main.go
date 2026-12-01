package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/nullset2/aoc/aoc"
)

func part01(counts map[int]int) {
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return counts[b] - counts[a]
	})

	fmt.Println(aoc.Product(sorted[0:3]))
}

func part02(counts map[int]int) {
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return counts[a] - counts[b]
	})

	fmt.Println(aoc.Product(sorted[0:3]))
}

func main() {
	ids := aoc.MustReadLines("input.txt")

	counts := make(map[int]int)

	for _, id := range ids {
		n := aoc.MustAtoi(id)
		counts[n]++
	}
	part01(counts)
	part02(counts)
}
