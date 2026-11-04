package main

import (
	"fmt"
	"strings"

	"github.com/nullset2/aoc/aoc"
	"gonum.org/v1/gonum/stat/combin"
)

func main() {
	res := 0
	input := `33
14
18
20
45
35
16
35
1
13
18
13
50
44
48
6
24
41
30
42`

	min := 20
	lines := strings.Split(input, "\n")
	fmt.Println(lines)
	containers := aoc.MustInts(input)
	filtered := make([][]int, 0)

	n := len(containers)
	combinations := make([][]int, 0)

	for k := 0; k < n; k++ {
		combinations = append(combinations, combin.Combinations(n, k)...)
	}

	for _, c := range combinations {
		sum := 0
		for _, i := range c {
			sum += containers[i]
		}
		if sum == 150 {
			if len(c) < min {
				min = len(c)
			}
		}
	}

	for _, c := range combinations {
		if len(c) == min {
			filtered = append(filtered, c)
		}
	}

	for _, c := range filtered {
		sum := 0
		for _, i := range c {
			sum += containers[i]
		}
		if sum == 150 {
			res++
		}
	}

	fmt.Println(res)
}
