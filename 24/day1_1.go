package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	var left, right []int

	for _, s := range aoc.MustReadLines("input1.txt") {

		parts := strings.Split(s, "   ")
		leftval, _ := strconv.Atoi(parts[0])
		left = append(left, leftval)
		rightval, _ := strconv.Atoi(parts[1])
		right = append(right, rightval)
	}

	sort.Ints(left)
	sort.Ints(right)

	sum := 0

	for i := 0; i < len(left); i++ {
		sum += int(math.Abs(float64(left[i] - right[i])))
	}

	fmt.Println(sum)
}
