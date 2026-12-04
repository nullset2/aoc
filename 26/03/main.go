package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func less(a, b aoc.Point) bool {
	if a.X != b.X {
		return a.X < b.X
	}
	return a.Y < b.Y
}

func main() {
	grid := aoc.MustReadGrid("input.txt")
	points := make(map[aoc.Point]int)

	for i, r := range grid {
		for j, c := range r {
			if c == '#' {
				points[aoc.Point{X: i, Y: j}] = 0
			}
		}
	}

	part01(points)
	part02(points)
}

func part01(points map[aoc.Point]int) {
	count := 0
	for p := range points {
		for q := range points {
			if p == q {
				continue
			}

			dx := q.X - p.X
			dy := q.Y - p.Y

			if dx != 0 && dy != 0 {
				continue
			}

			r := aoc.Point{X: p.X - dy, Y: p.Y + dx}
			s := aoc.Point{X: q.X - dy, Y: q.Y + dx}

			if _, ok := points[r]; !ok {
				continue
			}

			if _, ok := points[s]; !ok {
				continue
			}

			if less(q, p) || less(r, p) || less(s, p) {
				continue
			}
			count++
		}
	}

	fmt.Println(count)
}

func part02(points map[aoc.Point]int) {
	count := 0
	for p := range points {
		for q := range points {
			if p == q {
				continue
			}

			dx := q.X - p.X
			dy := q.Y - p.Y

			r := aoc.Point{X: p.X - dy, Y: p.Y + dx}
			s := aoc.Point{X: q.X - dy, Y: q.Y + dx}

			if _, ok := points[r]; !ok {
				continue
			}

			if _, ok := points[s]; !ok {
				continue
			}

			if less(q, p) || less(r, p) || less(s, p) {
				continue
			}
			count++
		}
	}

	fmt.Println(count)
}
