package main

import (
	"fmt"
	"sort"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := int64(0)
	ranges := make([][]int, 0)
	for _, s := range aoc.MustReadBlocks("input.txt")[0] {
		ranges = append(ranges, aoc.MustSplitInts(s, "-"))
	}

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i][0] < ranges[j][0]
	})

	result := make([][]int, 0)

	for _, i := range ranges {
		if len(result) == 0 || result[len(result)-1][1] < i[0] {
			result = append(result, i)
		} else {
			peek := result[len(result)-1]
			peek[1] = max(i[1], peek[1])
		}
	}

	for _, r := range result {
		res += int64(r[1] + 1 - r[0])
	}
	fmt.Println(res)
}
