package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	input := aoc.MustReadLines("input.txt")

	seed := strings.Split(input[0], ": ")[1]
	start := aoc.MustAtoi(strings.Split(input[1], ": ")[1])
	length := aoc.MustAtoi(strings.Split(input[2], ": ")[1])
	var res strings.Builder
	res.WriteString(seed)

	for i := 0; len(seed) < start+length; i++ {
		chunk := []rune(seed[i : 2*i+1])
		slices.Reverse(chunk)
		res.WriteString(string(chunk))
		seed = res.String()
	}
	fmt.Println(seed[start-1 : start-1+length])
}
