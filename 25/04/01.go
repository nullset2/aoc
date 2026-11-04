package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := 0
	grid := aoc.MustReadGrid("input.txt")

	for i := range grid {
		fmt.Println(string(grid[i]))
		for j := range grid[i] {
			if grid[i][j] == '@' && grid.CountNeighbors8(j, i, '@') < 4 {
				res++
			}
		}
	}
	fmt.Println(res)
}
