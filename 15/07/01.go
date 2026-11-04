package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {

	circuit := make(map[string]uint16)

	for _, s := range aoc.MustReadLines("input.txt") {

		parts := strings.Split(s, " -> ")
		operands, assign := parts[0], parts[1]

		if strings.Contains(operands, "AND") {
			ops := strings.Split(operands, " AND ")
			res := circuit[ops[0]] & circuit[ops[1]]
			circuit[assign] = res
		} else if strings.Contains(operands, "OR") {
			ops := strings.Split(operands, " OR ")
			res := circuit[ops[0]] | circuit[ops[1]]
			circuit[assign] = res
		} else if strings.Contains(operands, "LSHIFT") {
			ops := strings.Split(operands, " LSHIFT ")
			n := aoc.MustAtoi(ops[1])
			res := circuit[ops[0]] << n
			circuit[assign] = res
		} else if strings.Contains(operands, "RSHIFT") {
			ops := strings.Split(operands, " RSHIFT ")
			n := aoc.MustAtoi(ops[1])
			res := circuit[ops[0]] >> n
			circuit[assign] = res
		} else if strings.Contains(operands, "NOT") {
			ops := strings.Replace(operands, "NOT ", "", -1)
			res := ^circuit[ops]
			circuit[assign] = res
		} else {
			n, _ := strconv.ParseUint(operands, 10, 16)
			circuit[assign] = uint16(n)
		}
	}
	fmt.Println(circuit["a"])

}
