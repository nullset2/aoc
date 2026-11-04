package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	set := make(map[int]int, 0)
	ranges := make([][]int, 0)
	ids := make([]int, 0)
	blocks := aoc.MustReadBlocks("input.txt")

	for _, s := range blocks[0] {
		ranges = append(ranges, aoc.MustSplitInts(s, "-"))
	}

	for _, s := range blocks[1] {
		ids = append(ids, aoc.MustAtoi(s))
	}

	for _, id := range ids {
		for _, r := range ranges {
			if id >= r[0] && id <= r[1] {
				set[id] = 1
			}
		}
	}

	fmt.Println(len(set))

}
