package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	res := int64(0)
	banks := make([]string, 0)

	for _, s := range aoc.MustReadLines("input.txt") {
		banks = append(banks, s)
	}

	for _, b := range banks {
		maxStr := findMaxSubsequence(b, 12)
		fmt.Println(maxStr)

		conv, _ := strconv.ParseInt(maxStr, 10, 64)
		res += conv
	}

	fmt.Println(res)
}

func findMaxSubsequence(s string, k int) string {
	n := len(s)
	result := strings.Builder{}
	startIdx := 0

	for i := 0; i < k; i++ {
		// How many digits we still need after this one
		remaining := k - i - 1

		// We can look up to position where we still have enough digits left
		maxPos := n - remaining

		// Find the maximum digit in the valid range
		maxDigit := byte('0')
		maxIdx := startIdx

		for j := startIdx; j < maxPos; j++ {
			if s[j] > maxDigit {
				maxDigit = s[j]
				maxIdx = j
			}
		}

		result.WriteByte(maxDigit)
		startIdx = maxIdx + 1
	}

	return result.String()
}
