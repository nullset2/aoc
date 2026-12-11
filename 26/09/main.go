package main

import (
	"fmt"
	"slices"

	"github.com/nullset2/aoc/aoc"
)

var times = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

var edges = map[rune][]aoc.Point{
	'|': {aoc.NORTH, aoc.SOUTH}, // N & S
	'-': {aoc.WEST, aoc.EAST},   // W & E
	'F': {aoc.EAST, aoc.SOUTH},  // E & S
	'7': {aoc.SOUTH, aoc.WEST},  // S & W
	'L': {aoc.NORTH, aoc.EAST},  // N & E
	'J': {aoc.WEST, aoc.NORTH},  // W & N
}

func printGrid(grid [][]rune) {
	fmt.Print("\033[H\033[2J")
	for _, l := range grid {
		fmt.Println(string(l))
	}
	//time.Sleep(100 * time.Millisecond)
	//bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func posFactor(row, col int) int {
	return row + 1 + col*1000
}

func canConnect(wants bool, e aoc.Point, neighbor rune) bool {
	neighborConnects := false

	if neighbor == '.' {
		return true
	}

	if neighbor != '#' {
		switch e {
		case aoc.NORTH:
			neighborConnects = slices.Contains(edges[neighbor], aoc.SOUTH)
		case aoc.EAST:
			neighborConnects = slices.Contains(edges[neighbor], aoc.WEST)
		case aoc.SOUTH:
			neighborConnects = slices.Contains(edges[neighbor], aoc.NORTH)
		case aoc.WEST:
			neighborConnects = slices.Contains(edges[neighbor], aoc.EAST)
		}
	}

	if wants {
		if neighbor == '#' {
			return false
		}
		return neighborConnects
	}

	return !neighborConnects
}

func main() {
	input := aoc.MustReadGrid("input.txt")
	for _, line := range input {
		fmt.Println(string(line))
	}
	changed := true
	for changed {
		printGrid(input)
		changed = false
		allDirs := []aoc.Point{aoc.NORTH, aoc.EAST, aoc.SOUTH, aoc.WEST}
		for j, line := range input {
			for i, c := range line {
				if c == '.' {
					possibleTiles := make([]rune, 0)
					for tile := range times {
						pass := true
						for _, e := range allDirs {
							wants := slices.Contains(edges[tile], e)
							inBounds := aoc.Grid.InBounds(input, i+e.X, j+e.Y)

							if !inBounds {
								if wants {
									pass = false
									break
								}
								continue
							}

							neighbor := aoc.Grid.At(input, i+e.X, j+e.Y)
							if !canConnect(wants, e, neighbor) {
								pass = false
								break
							}
						}

						if pass {
							possibleTiles = append(possibleTiles, tile)
						}
					}

					if len(possibleTiles) == 1 {
						aoc.Grid.Set(input, i, j, possibleTiles[0])
						changed = true
					}
				}
			}
		}
	}

	// Calculate score
	score := int64(0)
	for i, l := range input {
		for j, c := range l {
			if _, ok := times[c]; ok {
				score += int64(times[c] * posFactor(i, j))
			}
		}
	}
	fmt.Println(score)
}
