package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := 0
	var presents []int
	var areas []string
	var reqs [][]int

	lines := aoc.MustReadLines("input.txt")
	for i := 0; i < len(lines); {
		s := lines[i]

		//Section 1
		if strings.Contains(s, "#") {
			count := 0
			for i < len(lines) && lines[i] != "" {
				for _, c := range lines[i] {
					if c == '#' {
						count++
					}
				}
				i++
			}
			presents = append(presents, count)
			continue
		}

		if strings.Contains(s, "x") {
			//section 2
			parts := strings.Split(s, ": ")
			var arr []int
			requirements := strings.Split(parts[1], " ")
			for _, r := range requirements {
				conv, err := strconv.Atoi(r)
				if err != nil {
					panic(err)
				}
				arr = append(arr, conv)
			}
			areas = append(areas, parts[0])
			reqs = append(reqs, arr)
		}
		i++
	}

	//check if available #s required can fit within the space
	for i := range areas {
		dimensions := areas[i]
		requirement := reqs[i]
		totalPresents := 0

		parts := strings.Split(dimensions, "x")
		m, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil {
			panic(err)
		}
		available := m * n
		spaceNecessary := 0

		for j, r := range requirement {
			spaceNecessary += r * presents[j]
			totalPresents += r
		}

		if spaceNecessary <= available {
			res++
			continue
		}
	}
	fmt.Println(res)
}
