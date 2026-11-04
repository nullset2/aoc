package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/nullset2/aoc/aoc"
)

func main() {

	accum := 0
	enabled := true
	r := regexp.MustCompile(`(do\(\)|don\'t\(\))|mul\((?P<n1>\d+),(?P<n2>\d+)\)`)
	for _, s := range aoc.MustReadLines("input3.txt") {
		m := r.FindAllStringSubmatch(s, -1)
		for _, cur := range m {
			if cur[0] == "do()" {
				enabled = true
			} else if cur[0] == "don't()" {
				enabled = false
			} else if enabled {
				p, _ := strconv.Atoi(cur[2])
				q, _ := strconv.Atoi(cur[3])
				accum += p * q
			}
		}
	}
	fmt.Println(accum)
}
