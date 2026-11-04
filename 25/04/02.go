package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := 0
	grid := aoc.MustReadGrid("input.txt")
	copygrid := grid.Clone()

	found := false
	oldRes := 0

	for !found {
		fmt.Print("\033[H\033[2J")
		for i := range grid {
			grid[i] = copygrid[i]
		}
		oldRes = res
		for i := range grid {
			fmt.Println(string(grid[i]))
		}
		for i := range grid {
			fmt.Println(string(grid[i]))
			for j := range grid[i] {
				if grid[i][j] == '@' && grid.CountNeighbors8(j, i, '@') < 4 {
					copygrid[i][j] = '.'
					res++
					found = true
					break
				}
			}
			if found {
				found = false
				break
			}
		}

		if res == oldRes {
			break
		}
	}
	fmt.Println(res)
}
