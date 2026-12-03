package main

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

const sequence = "roygbv"

func part01(file []byte) {
	fmt.Println(calculateDistance(file))
}

func part02(file []byte) {
	// sort corpus in this order
	rank := map[byte]int{'r': 0,
		'v': 1,
		'b': 2,
		'g': 3,
		'y': 4,
		'o': 5,
	}

	rankOf := func(b byte) int {
		if i, ok := rank[b]; ok {
			return i
		}
		return len(rank)
	}

	slices.SortFunc(file, func(a, b byte) int {
		if c := cmp.Compare(rankOf(a), rankOf(b)); c != 0 {
			return c
		}

		return cmp.Compare(a, b)
	})
	fmt.Println(calculateDistance(file))
}

func calculateDistance(file []byte) int {
	total := 0
	n := len(file)
	for i := 0; i < n; i++ {
		var curr string
		if i+1 < n {
			curr = string(file[i : i+2])
			dist := strings.IndexRune(sequence, rune(curr[1])) - strings.IndexRune(sequence, rune(curr[0]))

			// wrap around
			if dist == 0 {
				dist = 6
			} else if dist < 0 {
				dist = 6 + dist
			}
			total += dist
		}

	}

	return total
}

func main() {
	file := bytes.TrimSpace(aoc.MustReadFile("input.txt"))
	file = append([]byte{byte('r')}, file...)

	part01(file)
	part02(file)

}
