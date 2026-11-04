package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func isSafe(levels []int) bool {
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
			return false
		}
	}
	return true
}

func isSafeWithDampener(levels []int) bool {
	if isSafe(levels) {
		return true
	}
	for i := 0; i < len(levels); i++ {
		temp := append([]int{}, levels[:i]...)
		temp = append(temp, levels[i+1:]...)
		if isSafe(temp) {
			return true
		}
	}
	return false
}

func main() {
	safe := 0
	for _, s := range aoc.MustReadLines("input2.txt") {
		levels := aoc.MustInts(s)

		if isSafeWithDampener(levels) {
			safe++
		}
	}
	fmt.Println(safe)
}
