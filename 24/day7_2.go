package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func aux(i int, size int, accumulator string, set []string) []string {
	if size == len(accumulator) {
		set = append(set, accumulator)
		return set
	}

	for _, l := range "+*|" {
		current := accumulator + string(l)
		set = aux(i+1, size, current, set)
		current = current[:len(current)-1]
	}
	return set
}

func generateOperators(size int) []string {
	return aux(0, size, "", []string{})
}

func main() {
	passes := make(map[int]int)
	accum := 0

	for _, s := range aoc.MustReadLines("input7.txt") {
		numbers := strings.Split(s, ": ")
		result, _ := strconv.Atoi(numbers[0])
		tmp := strings.Split(numbers[1], " ")
		operands := make([]int, len(tmp))
		for i, n := range tmp {
			operands[i], _ = strconv.Atoi(n)
		}

		operators := generateOperators(len(operands) - 1)

		for _, op := range operators {
			k := 0
			total := operands[k]
			for _, o := range op {
				k = k + 1
				if k == len(operands) {
					break
				} else if o == '+' {
					total += operands[k]
				} else if o == '*' {
					total *= operands[k]
				} else if o == '|' {
					var sb strings.Builder
					sb.WriteString(strconv.Itoa(total))
					sb.WriteString(strconv.Itoa(operands[k]))
					tmpstring := sb.String()
					parsedint, _ := strconv.Atoi(tmpstring)
					total = parsedint
				}
			}
			if total == result {
				passes[result] = 1
			}
		}
	}

	for k, _ := range passes {
		accum += k
	}

	fmt.Println(accum)
}
