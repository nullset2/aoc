package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func generatePermutations(items []string, k int) [][]string {
	var res [][]string
	curr := make([]string, k)
	generate(items, 0, curr, &res)
	return res
}

/* generate produces all Permutations P(n,k) with repetition of an []string */
func generate(items []string, i int, curr []string, res *[][]string) {
	if i == len(curr) {
		tmp := make([]string, len(curr))
		copy(tmp, curr)
		*res = append(*res, tmp)
		return
	}

	for j := 0; j < len(items); j++ {
		curr[i] = items[j]
		generate(items, i+1, curr, res)
	}
}

func part02(instructions []string) {
	var permutations [][]string
	for i := 0; i < len(instructions); i++ {
		permutations = append(permutations, generatePermutations(instructions, i+1)...)
	}
	sum := 0

	totals := make(map[int]int)

	for _, c := range permutations {
		fmt.Println(c)
		total := 0
		for _, i := range c {
			prevTotal := total
			if i == "oct" {
				tmp := strconv.FormatInt(int64(total), 8)
				num := aoc.MustAtoi(tmp)
				total = num
			} else if strings.Contains(i, "->") {
				parts := strings.ReplaceAll(i, "->", " ")
				ints := aoc.MustInts(parts)
				tmp := strings.ReplaceAll(fmt.Sprintf("%d", total), strconv.Itoa(ints[0]), strconv.Itoa(ints[1]))
				total = aoc.MustAtoi(tmp)
			} else if strings.Contains(i, "*") {
				operand := aoc.MustAtoi(strings.ReplaceAll(i, "*", ""))
				total *= operand
			} else if strings.Contains(i, "/") {
				operand := aoc.MustAtoi(strings.ReplaceAll(i, "/", ""))
				total /= operand
			} else if i == "bksp" {
				if total != 0 {
					str := fmt.Sprintf("%d", total)
					newStr := str[:len(str)-1]
					if newStr == "" {
						total = 0
					} else {
						total = aoc.MustAtoi(newStr)
					}
				}
			} else {
				total = aoc.MustAtoi(fmt.Sprintf("%d%s", total, i))
			}

			if total >= 10000 {
				total = prevTotal
			}
			fmt.Println(total)
		}

		totals[total] = 1
	}

	for k, _ := range totals {
		sum += k
	}
	fmt.Println(sum)

}

func part01(instructions []string) {
	var permutations [][]string
	for i := 0; i < 3; i++ {
		permutations = append(permutations, generatePermutations(instructions, i+1)...)
	}
	sum := 0

	totals := make(map[int]int)

	for _, p := range permutations {
		fmt.Println(p)
		total := 0
		for _, i := range p {
			if i == "oct" {
				tmp := strconv.FormatInt(int64(total), 8)
				num := aoc.MustAtoi(tmp)
				total = num
			} else if strings.Contains(i, "->") {
				parts := strings.ReplaceAll(i, "->", " ")
				ints := aoc.MustInts(parts)
				tmp := strings.ReplaceAll(fmt.Sprintf("%d", total), strconv.Itoa(ints[0]), strconv.Itoa(ints[1]))
				total = aoc.MustAtoi(tmp)
			} else if strings.Contains(i, "*") {
				operand := aoc.MustAtoi(strings.ReplaceAll(i, "*", ""))
				total *= operand
			} else if strings.Contains(i, "/") {
				operand := aoc.MustAtoi(strings.ReplaceAll(i, "/", ""))
				total /= operand
			} else if i == "bksp" {
				if total != 0 {
					str := fmt.Sprintf("%d", total)
					newStr := str[:len(str)-1]
					if newStr == "" {
						total = 0
					} else {
						total = aoc.MustAtoi(newStr)
					}
				}
			} else {
				total = aoc.MustAtoi(fmt.Sprintf("%d%s", total, i))
			}
		}
		if total == 0 {
			continue
		}
		totals[total] = 1
	}

	for k, _ := range totals {
		sum += k
	}
	fmt.Println(sum)
}

func main() {
	input := string(bytes.TrimSpace(aoc.MustReadFile("input.txt")))
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")
	instructions := strings.Split(input, " ")
	part01(instructions)
	part02(instructions)
}
