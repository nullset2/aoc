package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

type Entry struct {
	To   string
	Dist int
}

func main() {
	graph := make(map[string][]Entry)

	for _, s := range aoc.MustReadLines("input.txt") {
		parts := strings.Split(s, " = ")
		dist := aoc.MustAtoi(parts[1])
		points := strings.Split(parts[0], " to ")
		from, to := points[0], points[1]

		graph[from] = append(graph[from], Entry{To: to, Dist: dist})
	}

	min := math.MaxInt

	fmt.Println(min)

}
