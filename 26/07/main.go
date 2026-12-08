package main

import (
	"fmt"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

type Instr struct {
	content string
	applied bool
}

func main() {
	file := aoc.MustReadLines("input.txt")

	var fromInstructions []Instr
	var betweenInstructions []Instr

	points := make(map[string]aoc.Point)

	for _, line := range file {
		if strings.Contains(line, " at ") {
			var loc string
			var x, y int
			_, err := fmt.Sscanf(line, "%s is at %d,%d", &loc, &x, &y)
			if err != nil {
				panic(err)
			}

			points[loc] = aoc.Point{X: x, Y: y}
		} else if strings.Contains(line, " from ") {
			fromInstructions = append(fromInstructions, Instr{content: line})
		} else if strings.Contains(line, " between ") {
			betweenInstructions = append(betweenInstructions, Instr{content: line})
		}
	}

	for {
		changed := false
		for i, _ := range fromInstructions {
			if fromInstructions[i].applied {
				continue
			}

			var loc string
			var dx, dy int
			var loc2 string
			_, err := fmt.Sscanf(fromInstructions[i].content, "%s is %d,%d from %s", &loc, &dx, &dy, &loc2)
			if err != nil {
				panic(err)
			}

			if secondPoint, ok := points[loc2]; ok {
				x := secondPoint.X + dx
				y := secondPoint.Y + dy

				fmt.Println(loc, x, y)
				points[loc] = aoc.Point{X: x, Y: y}
				fromInstructions[i].applied = true
				changed = true
			}
		}

		for i, _ := range betweenInstructions {
			if betweenInstructions[i].applied {
				continue
			}
			var loc string
			var loc2, loc3 string
			_, err := fmt.Sscanf(betweenInstructions[i].content, "%s is between %s and %s", &loc, &loc2, &loc3)
			if err != nil {
				panic(err)
			}

			firstPoint, ok := points[loc2]
			secondPoint, ok2 := points[loc3]

			if ok && ok2 {
				x := (firstPoint.X + secondPoint.X) / 2
				y := (firstPoint.Y + secondPoint.Y) / 2

				points[loc] = aoc.Point{X: x, Y: y}
				betweenInstructions[i].applied = true
				changed = true
			}
		}

		if _, ok := points["X"]; ok || !changed {
			break
		}
	}

	fmt.Println(points["SHOVEL"])
	fmt.Println(points["X"])
}
