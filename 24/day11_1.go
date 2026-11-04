package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	stones := make(map[int]int)

	for _, s := range aoc.MustReadLines("input11.txt") {
		tmp := strings.Split(s, " ")
		for _, c := range tmp {
			parsed, _ := strconv.Atoi(c)
			stones[parsed] = 1
		}
	}

	temp := make(map[int]int)

	for k, v := range stones {
		temp[k] = v
	}

	for i := 0; i < 25; i++ {
		for k, v := range stones {
			if k == 0 {
				temp[1] += v
			} else if len(strconv.Itoa(k))%2 == 0 {
				str := strconv.Itoa(k)
				l, _ := strconv.Atoi(str[:len(str)/2])
				r, _ := strconv.Atoi(str[len(str)/2:])
				temp[l] += v
				temp[r] += v
			} else {
				temp[k*2024] += v
			}
			temp[k] -= v
		}

		for k, v := range temp {
			stones[k] = v
		}
	}

	accum := 0
	for _, v := range stones {
		accum += v
	}
	fmt.Println(accum)
}
