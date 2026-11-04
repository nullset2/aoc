package aoc

import (
	"fmt"
	"strconv"
	"strings"
)

// Atoi parses an integer and wraps any error with the offending value.
func Atoi(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("parse %q as int: %w", s, err)
	}
	return n, nil
}

// MustAtoi parses an integer and panics if it is not valid.
func MustAtoi(s string) int {
	n, err := Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

// SplitInts splits s by sep and parses every part as an integer.
func SplitInts(s, sep string) ([]int, error) {
	parts := strings.Split(s, sep)
	ints := make([]int, len(parts))
	for i, part := range parts {
		n, err := Atoi(part)
		if err != nil {
			return nil, err
		}
		ints[i] = n
	}
	return ints, nil
}

// MustSplitInts is like SplitInts but panics on invalid input.
func MustSplitInts(s, sep string) []int {
	ints, err := SplitInts(s, sep)
	if err != nil {
		panic(err)
	}
	return ints
}

// Ints parses whitespace-separated integers from s.
func Ints(s string) ([]int, error) {
	fields := strings.Fields(s)
	ints := make([]int, len(fields))
	for i, field := range fields {
		n, err := Atoi(field)
		if err != nil {
			return nil, err
		}
		ints[i] = n
	}
	return ints, nil
}

// MustInts is like Ints but panics on invalid input.
func MustInts(s string) []int {
	ints, err := Ints(s)
	if err != nil {
		panic(err)
	}
	return ints
}
