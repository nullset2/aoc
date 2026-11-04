package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	zeroes := 0
	dial := 50

	for _, s := range aoc.MustReadLines("input.txt") {
		direction := s[0]
		size := aoc.MustAtoi(s[1:])
		if direction == 'L' {
			for i := 0; i < size; i++ {
				dial -= 1
				if dial < 0 {
					dial = 99
				}
				if dial == 0 {
					zeroes++
				}
			}
		} else if direction == 'R' {
			for i := 0; i < size; i++ {
				dial += 1
				if dial > 99 {
					dial = 0
				}
				if dial == 0 {
					zeroes++
				}
			}
		}
	}

	fmt.Println(zeroes)

}
