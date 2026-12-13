package main

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func contains(s []aoc.Point, t aoc.Point) bool {
	for _, a := range s {
		if a.X == t.X && a.Y == t.Y {
			return true
		}
	}
	return false
}

func main() {
	var totals []int
	input := string(bytes.TrimSpace(aoc.MustReadFile("input.txt")))
	regions := strings.Split(input, "\n\n")

	for _, region := range regions {
		var scores []int
		var ROBOTS []aoc.Point
		grid := aoc.ParseGrid(strings.Split(region, "\n"))
		grid.PrintGrid()
		for i, line := range grid {
			for j, c := range line {
				if c == '@' {
					ROBOTS = append(ROBOTS, aoc.Point{X: j, Y: i})
				}
			}
		}

		for _, r := range ROBOTS {
			queue := make([]aoc.Point, 0)
			visited := make([]aoc.Point, 0)
			possibleRoutes := make([]int, 0)
			queue = append(queue, r)

			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				visited = append(visited, curr)
				if grid.AtPoint(curr) == 'S' {
					possibleRoutes = append(possibleRoutes, curr.Steps)
					continue
				}
				for _, d := range grid.Neighbors4(curr.X, curr.Y) {
					if !contains(visited, d) && (grid.AtPoint(d) == '.' || grid.AtPoint(d) == 'S') {
						queue = append(queue, aoc.Point{X: d.X, Y: d.Y, Steps: curr.Steps + 1})
					}
				}
			}

			min := math.MaxInt

			for _, r := range possibleRoutes {
				if r < min {
					min = r
				}
			}

			scores = append(scores, min)
		}

		totals = append(totals, aoc.Sum(scores))
	}
	fmt.Println(aoc.Product(totals))
}
