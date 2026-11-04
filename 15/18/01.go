package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	grid := aoc.MustReadGrid("input.txt")
	N := grid.Height()

	for x := 0; x < N; x++ {
		newGrid := aoc.NewGrid(N, N, '.')

		fmt.Println("Old:")
		for i := 0; i < N; i++ {
			fmt.Println(string(grid[i]))
		}

		reader := bufio.NewReader(os.Stdin)
		reader.ReadRune()

		for i := 0; i < N; i++ {
			for j := 0; j < N; j++ {
				neighborsOn := grid.CountNeighbors8(j, i, '#')

				if grid[i][j] == '#' && (neighborsOn == 2 || neighborsOn == 3) {
					newGrid[i][j] = '#'
				} else if grid[i][j] == '.' && neighborsOn == 3 {
					newGrid[i][j] = '#'
				} else {
					newGrid[i][j] = '.'
				}

			}
		}

		fmt.Println("New:")
		for i := 0; i < N; i++ {
			fmt.Println(string(newGrid[i]))
		}

		for i := 0; i < N; i++ {
			for j := 0; j < N; j++ {
				grid[i][j] = newGrid[i][j]
			}
		}

		reader.ReadRune()
	}

	res := grid.Count('#')

	fmt.Println(res)
}
