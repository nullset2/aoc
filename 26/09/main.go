package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

type Dir struct {
	dr, dc int
	opp    int
}

var dirs = [4]Dir{
	{dr: -1, dc: 0, opp: 1}, // U
	{dr: 1, dc: 0, opp: 0},  // D
	{dr: 0, dc: -1, opp: 3}, // L
	{dr: 0, dc: 1, opp: 2},  // R
}

const (
	U = 0
	D = 1
	L = 2
	R = 3
)

var shapeMask = map[byte][4]bool{
	'|': {U: true, D: true, L: false, R: false},
	'-': {U: false, D: false, L: true, R: true},
	'F': {U: false, D: true, L: false, R: true},
	'7': {U: false, D: true, L: true, R: false},
	'L': {U: true, D: false, L: false, R: true},
	'J': {U: true, D: false, L: true, R: false},
}

var shapes = []byte{'|', '-', 'F', '7', 'L', 'J'}

func inb(r, c, h, w int) bool {
	return r >= 0 && r < h && c >= 0 && c < w
}

func possible(grid [][]byte, r, c int) []byte {
	if grid[r][c] != '.' {
		return []byte{grid[r][c]}
	}
	h := len(grid)
	w := len(grid[0])
	out := []byte{}
	for _, s := range shapes {
		ok := true
		for d := 0; d < 4; d++ {
			wants := shapeMask[s][d]
			nr := r + dirs[d].dr
			nc := c + dirs[d].dc
			if wants {
				if !inb(nr, nc, h, w) {
					ok = false
					break
				}
				n := grid[nr][nc]
				if n == '#' {
					ok = false
					break
				}
				if n != '.' {
					if !shapeMask[n][dirs[d].opp] {
						ok = false
						break
					}
				}
			} else {
				if inb(nr, nc, h, w) {
					n := grid[nr][nc]
					if n != '.' && n != '#' {
						if shapeMask[n][dirs[d].opp] {
							ok = false
							break
						}
					}
				}
			}
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
}

// refine removes a candidate if it makes any adjacent unknown cell impossible.
func refine(grid [][]byte, r, c int, cand []byte) []byte {
	h := len(grid)
	w := len(grid[0])
	out := []byte{}
	for _, s := range cand {
		ok := true
		for d := 0; d < 4; d++ {
			nr := r + dirs[d].dr
			nc := c + dirs[d].dc
			if !inb(nr, nc, h, w) || grid[nr][nc] != '.' {
				continue
			}
			wants := shapeMask[s][d]
			// check neighbor has any shape consistent with this edge
			has := false
			for _, ns := range shapes {
				if shapeMask[ns][dirs[d].opp] != wants {
					continue
				}
				// local consistency of ns against known neighbors
				localOk := true
				for d2 := 0; d2 < 4; d2++ {
					nr2 := nr + dirs[d2].dr
					nc2 := nc + dirs[d2].dc
					wants2 := shapeMask[ns][d2]
					if wants2 {
						if !inb(nr2, nc2, h, w) {
							localOk = false
							break
						}
						n2 := grid[nr2][nc2]
						if n2 == '#' {
							localOk = false
							break
						}
						if n2 != '.' && !shapeMask[n2][dirs[d2].opp] {
							localOk = false
							break
						}
					} else {
						if inb(nr2, nc2, h, w) {
							n2 := grid[nr2][nc2]
							if n2 != '.' && n2 != '#' && shapeMask[n2][dirs[d2].opp] {
								localOk = false
								break
							}
						}
					}
				}
				if localOk {
					has = true
					break
				}
			}
			if !has {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
}

func main() {
	lines := aoc.MustReadLines("input.txt")
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	h := len(grid)
	w := len(grid[0])

	changed := true
	for changed {
		changed = false
		for r := 0; r < h; r++ {
			for c := 0; c < w; c++ {
				if grid[r][c] != '.' {
					continue
				}
				cand := possible(grid, r, c)
				cand = refine(grid, r, c, cand)
				if len(cand) == 1 {
					grid[r][c] = cand[0]
					changed = true
				}
			}
		}
	}

	base := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	total := 0
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			b, ok := base[grid[r][c]]
			if !ok {
				continue
			}
			pos := 1 + r + c*1000
			total += b * pos
		}
	}

	for _, row := range grid {
		fmt.Println(string(row))
	}
	fmt.Println(total)
}
