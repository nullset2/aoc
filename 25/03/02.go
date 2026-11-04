package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"

	"gonum.org/v1/gonum/stat/combin"
)

func main() {
	res := int64(0)
	banks := make([]string, 0)
	for _, s := range aoc.MustReadLines("input.txt") {
		banks = append(banks, s)
	}

	for _, b := range banks {
		n := len(b)
		max := math.MinInt64
		gen := combin.NewCombinationGenerator(n, 12)
		for gen.Next() {
			combination := gen.Combination(nil)
			sb := strings.Builder{}
			for _, x := range combination {
				sb.WriteByte(b[x])
			}
			str := sb.String()
			fmt.Println(str)
			conv, _ := strconv.Atoi(str)
			if conv > max {
				max = conv
			}
		}
		res += int64(max)
	}
	fmt.Println(res)
}
