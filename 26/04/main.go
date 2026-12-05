package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/nullset2/aoc/aoc"
	"gonum.org/v1/gonum/stat/combin"
)

const letters = "roygbv"

/*
isMatch checks if a given substring sub can be concatenated an indeterminate number of times to produce a string that satisfies s as a regex, where ? is equivalent to '.'.
*/
func isMatch(s, sub string) bool {
	pattern := "^" + strings.ReplaceAll(s, "?", ".")
	r := regexp.MustCompile(pattern)
	var curr string
	var sb strings.Builder
	for len(curr) < len(s) {
		sb.WriteString(sub)
		curr = sb.String()
		if r.MatchString(curr) {
			return true
		}
	}
	return false
}

func findMinMatch(s string) int {
	n := len(letters)
	maxLen := len(s)

	for k := 1; k <= maxLen; k++ {
		lens := make([]int, k)
		for i := range lens {
			lens[i] = n
		}

		for _, p := range combin.Cartesian(lens) {
			tmp := make([]byte, k)
			for j, idx := range p {
				tmp[j] = letters[idx]
			}

			if isMatch(s, string(tmp)) {
				fmt.Println("Match:", string(tmp))
				return k
			}
		}
	}
	return 0
}

func part01(input []string) {
	sum := 0
	for _, s := range input {
		sum += findMinMatch(s)
	}

	fmt.Println(sum)
}

func main() {
	input := aoc.MustReadLines("input.txt")
	part01(input)
	//part02(input)
}
