package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	zeroes := 0
	dial := 50

	for _, s := range aoc.MustReadLines("input.txt") {
		fmt.Println(s)
		if len(s) == 0 {
			break
		}
		direction := s[0]
		size := aoc.MustAtoi(s[1:])
		if direction == 'L' {
			dial -= size
		} else if direction == 'R' {
			dial += size
		}
		dial = dial % 100
		if dial < 0 {
			dial = 100 - (dial * -1)
		}
		fmt.Println(dial)
		if dial == 0 {
			zeroes++
		}
	}

	// ReadLines drops the trailing blank line that ended the input, but the
	// original scanner loop printed it before stopping.
	fmt.Println()
	fmt.Println(zeroes)

}
