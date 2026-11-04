package main

import (
	"fmt"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := 0
	machines := make(map[string][]string)

	for _, s := range aoc.MustReadLines("input.txt") {

		parts := strings.Split(s, ": ")
		destinations := strings.Split(parts[1], " ")
		machines[parts[0]] = destinations
	}

	var stack []string
	curr := "you"
	stack = append(stack, curr)

	for len(stack) != 0 {
		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if curr == "out" {
			res++
		}

		if children, ok := machines[curr]; ok {
			stack = append(stack, children...)
		}
	}
	fmt.Println(res)
}
