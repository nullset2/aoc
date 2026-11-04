package main

import (
	"fmt"
	"math"
	"strconv"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	var output []int

	for _, s := range aoc.MustReadLines("input22.txt") {
		n, _ := strconv.Atoi(s)
		for i := 0; i < 2000; i++ {
			s1 := ((n * 64) ^ n) % 16777216
			s2 := ((int(math.Round(float64(s1 / 32)))) ^ s1) % 16777216
			s3 := (s2*2048 ^ s2) % 16777216
			fmt.Println(s3)
			n = s3
		}

		output = append(output, n)
	}

	sum := 0
	for _, x := range output {
		sum += x
	}

	fmt.Println(sum)

}
