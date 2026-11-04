package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/nullset2/aoc/aoc"
)

func StaggeredReplace(input, from, to string) []string {
	if from == "" {
		return []string{input}
	}

	var results []string
	searchStart := 0

	for {
		idx := strings.Index(input[searchStart:], from)
		if idx == -1 {
			break
		}

		absIdx := searchStart + idx
		replaced := input[:absIdx] + to + input[absIdx+len(from):]
		results = append(results, replaced)
		searchStart = absIdx + len(from)
	}

	return results
}

func main() {
	blocks := aoc.MustReadBlocks("input.txt")
	transformations := make([][]string, 0)

	for _, s := range blocks[0] {
		parts := strings.Split(s, " => ")
		transformations = append(transformations, parts)
	}

	molecule := blocks[1][0]
	m := make(map[string]int, 0)

	for _, t := range transformations {
		res := StaggeredReplace(molecule, t[0], t[1])

		for _, r := range res {
			m[r] = 1
		}
	}

	fmt.Println(len(slices.Collect(maps.Keys(m))))

}
