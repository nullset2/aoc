package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	safe := 0
	for _, s := range aoc.MustReadLines("input2.txt") {
		levels := aoc.MustInts(s)

		increasing := false
		sf := false
		increasing = levels[0]-levels[1] < 0
		for i, x := range levels {
			if i+1 == len(levels) {
				break
			}
			diff := x - levels[i+1]
			sf = (increasing && diff < 0 && diff >= -3) || (!increasing && diff > 0 && diff <= 3)
			if !sf {
				break
			}
		}

		if sf {
			safe++
		}
	}
	fmt.Println(safe)
}
