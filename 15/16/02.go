package main

import (
	"fmt"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func mapIsContained(p, q map[string]int) bool {
	for k, v := range p {
		vv, ok := q[k]
		if !ok {
			return false
		}
		if k == "cats" || k == "trees" {
			if vv >= v {
				return false
			}
		} else if k == "pomeranians" || k == "goldfish" {
			if vv <= v {
				return false
			}
		} else if vv != v {
			return false
		}
	}
	return true
}

func main() {

	aunts := make(map[int]map[string]int, 0)

	for _, s := range aoc.MustReadLines("input.txt") {
		parts := strings.SplitN(s, ": ", 2)
		n := aoc.MustAtoi(strings.TrimPrefix(parts[0], "Sue "))
		fields := strings.Split(parts[1], ", ")
		for _, f := range fields {
			parsed := strings.Split(f, ": ")
			x := parsed[0]
			y := aoc.MustAtoi(parsed[1])
			if _, ok := aunts[n]; !ok {
				aunts[n] = make(map[string]int, 0)
			}
			aunts[n][x] = y
		}
	}

	data := map[string]int{
		"children":    3,
		"cats":        7,
		"samoyeds":    2,
		"pomeranians": 3,
		"akitas":      0,
		"vizslas":     0,
		"goldfish":    5,
		"trees":       3,
		"cars":        2,
		"perfumes":    1,
	}

	for k, v := range aunts {
		if mapIsContained(v, data) {
			fmt.Println(k)
		}
	}
}
