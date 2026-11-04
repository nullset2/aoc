package main

import (
	"fmt"
	"slices"

	"github.com/nullset2/aoc/aoc"
)

func contains(matrix [][]int, target []int) bool {
	for _, row := range matrix {
		if slices.Equal(row, target) {
			return true
		}
	}
	return false
}

func main() {
	rules := make([][]int, 0)
	orders := make([][]int, 0)
	blocks := aoc.MustReadBlocks("input5.txt")

	for _, line := range blocks[0] {
		rules = append(rules, aoc.MustSplitInts(line, "|"))
	}

	for _, line := range blocks[1] {
		orders = append(orders, aoc.MustSplitInts(line, ","))
	}

	accum := 0
	for _, order := range orders {
		valid := true
		a := order[:len(order)-1]
		b := order[1:]
		for i := 0; i < len(a); i++ {
			cur := []int{a[i], b[i]}
			if !contains(rules, cur) {
				valid = false
				break
			}
		}
		if valid {
			accum += order[len(order)/2]
		}
	}
	fmt.Println(accum)
}
