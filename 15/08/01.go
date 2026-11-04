package main

import (
	"fmt"
	"strconv"

	"github.com/nullset2/aoc/aoc"
)

func main() {

	res := 0
	for _, s := range aoc.MustReadLines("input.txt") {
		escaped, err := strconv.Unquote(s)
		if err != nil {
			panic(err)
		}
		res += len(s) - len(escaped)
	}
	fmt.Println(res)
	return
}
