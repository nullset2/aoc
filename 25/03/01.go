package main

import (
	"fmt"
	"math"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := 0
	banks := make([][]int, 0)
	for _, s := range aoc.MustReadLines("input.txt") {
		bank := make([]int, 0)
		for _, c := range s {
			bank = append(bank, int(c-'0'))
		}
		banks = append(banks, bank)
	}

	for _, b := range banks {
		max := math.MinInt
		for i := range b {
			for _, c := range b[i+1:] {
				curr := 10*b[i] + c
				if curr > max {
					max = curr
				}
			}
		}
		fmt.Println(max)
		res += max
	}
	fmt.Println(res)
}
