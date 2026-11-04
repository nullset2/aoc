// Package aoc contains helpers shared by the Advent of Code solutions in
// this repository. It handles the small chores that every puzzle needs:
// reading input, parsing numbers, and working with two-dimensional grids.
package aoc

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ReadLines returns the lines in path without their trailing newlines.
func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Most puzzle input files end with a blank line. Drop trailing blank
	// lines so callers can treat every returned line as data.
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}

// MustReadLines is like ReadLines but panics if the file cannot be read.
func MustReadLines(path string) []string {
	lines, err := ReadLines(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	return lines
}

// ReadBlocks splits a file into blank-line-separated blocks of lines.
func ReadBlocks(path string) ([][]string, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	var blocks [][]string
	var block []string
	for _, line := range lines {
		if line == "" {
			if len(block) > 0 {
				blocks = append(blocks, block)
				block = nil
			}
			continue
		}
		block = append(block, line)
	}
	if len(block) > 0 {
		blocks = append(blocks, block)
	}
	return blocks, nil
}

// MustReadBlocks is like ReadBlocks but panics if the file cannot be read.
func MustReadBlocks(path string) [][]string {
	blocks, err := ReadBlocks(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	return blocks
}

// ReadFile returns the contents of path.
func ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// MustReadFile is like ReadFile but panics if the file cannot be read.
func MustReadFile(path string) []byte {
	data, err := ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read %s: %w", path, err))
	}
	return data
}

// ReadInts reads each non-empty line of path as an integer.
func ReadInts(path string) ([]int, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	ints := make([]int, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n, err := Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("parse %q from %s: %w", line, path, err)
		}
		ints = append(ints, n)
	}
	return ints, nil
}

// MustReadInts is like ReadInts but panics if the file cannot be read or
// contains something that is not an integer.
func MustReadInts(path string) []int {
	ints, err := ReadInts(path)
	if err != nil {
		panic(err)
	}
	return ints
}
