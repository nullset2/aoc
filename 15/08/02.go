package main

import (
	"fmt"
	"strconv"

	"github.com/nullset2/aoc/aoc"
)

func main() {

	res := 0
	for _, s := range aoc.MustReadLines("input.txt") {
		escaped := strconv.Quote(s)
		res += len(escaped) - len(s)
	}
	fmt.Println(res)
	return
}
