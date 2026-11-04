package main

import (
	"fmt"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	reg := map[rune]int{
		'a': 0,
		'b': 0,
	}

	inst := make([]string, 0)
	for _, s := range aoc.MustReadLines("input.txt") {
		inst = append(inst, s)
	}

	i := 0

	for i >= 0 && i < len(inst) {
		in := inst[i]
		parts := strings.SplitN(in, " ", 2)
		p := parts[0]
		r := rune(parts[1][0])
		if p == "hlf" {
			reg[r] /= 2
		} else if p == "tpl" {
			reg[r] *= 3
		} else if p == "inc" {
			reg[r]++
		} else if p == "jmp" {
			i += aoc.MustAtoi(parts[1])
			continue
		} else if p == "jie" && reg[r]%2 == 0 {
			off := strings.Split(parts[1], ", ")
			i += aoc.MustAtoi(off[1])
			continue
		} else if p == "jio" && reg[r] == 1 {
			fmt.Println(parts[1])
			off := strings.Split(parts[1], ", ")
			i += aoc.MustAtoi(off[1])
			continue
		}
		if reg[r] < 0 {
			reg[r] = 0
		}
		i++
	}

	fmt.Println(reg['a'])
	fmt.Println(reg['b'])

}
