package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/nullset2/aoc/aoc"
)

func main() {

	accum := 0
	r := regexp.MustCompile(`mul\((?P<n1>\d+),(?P<n2>\d+)\)`)
	for _, s := range aoc.MustReadLines("input3.txt") {
		m := r.FindAllStringSubmatch(s, -1)
		for _, cur := range m {
			p, _ := strconv.Atoi(cur[1])
			q, _ := strconv.Atoi(cur[2])
			accum += p * q
		}
	}
	fmt.Println(accum)
}
