package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	x, y := 0, 0
	grid := make(map[string]int, 0)
	for _, s := range aoc.MustReadLines("aoc_15_3.txt") {
		curr := fmt.Sprintf("%d,%d", x, y)
		grid[curr]++
		for _, c := range s {
			if c == '>' {
				x++
			} else if c == '^' {
				y--
			} else if c == 'v' {
				y++
			} else if c == '<' {
				x--
			}
			curr = fmt.Sprintf("%d,%d", x, y)
			if _, ok := grid[curr]; !ok {
				grid[curr] = 1
				continue
			}
			grid[curr]++
		}
	}

	fmt.Println(len(slices.Collect(maps.Keys(grid))))
}
