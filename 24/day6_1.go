package main

import (
	"fmt"
	"os/exec"

	"github.com/nullset2/aoc/aoc"
)

func printMatrix(mat aoc.Grid) {
	exec.Command("clear").Run()
	for _, row := range mat {
		for _, char := range row {
			fmt.Printf("%c", char)
		}
		fmt.Println()
	}
	//bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func main() {
	mat := aoc.MustReadGrid("input6.txt")
	N := mat.Height()

	start, _ := mat.Find('^')
	startx := start.X
	starty := start.Y

	direction := 0

	x := startx
	y := starty

	count := 0

	for x < N && y < N {
		if mat[y][x] != 'X' {
			count++
		}
		mat[y][x] = 'X'

		if direction == 0 {
			if y-1 == N {
				break
			}
			if mat[y-1][x] == '#' {
				direction = 1
				continue
			}
			y = y - 1
		} else if direction == 1 {
			if x+1 == N {
				break
			}
			if mat[y][x+1] == '#' {
				direction = 2
				continue
			}
			x = x + 1
		} else if direction == 2 {
			if y+1 == N {
				break
			}
			if mat[y+1][x] == '#' {
				direction = 3
				continue
			}
			y = y + 1
		} else if direction == 3 {
			if x-1 == N {
				break
			}
			if mat[y][x-1] == '#' {
				direction = 0
				continue
			}
			x = x - 1
		}
		printMatrix(mat)
	}

	fmt.Println(count)
}
