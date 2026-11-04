package main

import (
	"fmt"

	"github.com/nullset2/aoc/aoc"
)

func main() {
	WORD := "XMAS"
	count := 0

	mat := aoc.MustReadGrid("input4.txt")
	N := mat.Width()

	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			if mat[i][j] == 'X' {
				// n
				for k := 0; i-k >= 0 && k < len(WORD); k++ {
					if mat[i-k][j] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i-k][j] == 'S' {
						count++
					}
				}

				// ne
				for k := 0; i-k >= 0 && j+k < N && k < len(WORD); k++ {
					if mat[i-k][j+k] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i-k][j+k] == 'S' {
						count++
					}
				}
				// e
				for k := 0; j+k < N && k < len(WORD); k++ {
					if mat[i][j+k] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i][j+k] == 'S' {
						count++
					}
				}
				// se
				for k := 0; i+k < N && j+k < N && k < len(WORD); k++ {
					if mat[i+k][j+k] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i+k][j+k] == 'S' {
						count++
					}
				}

				// s
				for k := 0; i+k < N && k < len(WORD); k++ {
					if mat[i+k][j] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i+k][j] == 'S' {
						count++
					}
				}

				// sw
				for k := 0; i+k < N && j-k >= 0 && k < len(WORD); k++ {
					if mat[i+k][j-k] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i+k][j-k] == 'S' {
						count++
					}
				}

				// w
				for k := 0; j-k >= 0 && k < len(WORD); k++ {
					if mat[i][j-k] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i][j-k] == 'S' {
						count++
					}
				}

				// nw
				for k := 0; i-k >= 0 && j-k >= 0 && k < len(WORD); k++ {
					if mat[i-k][j-k] != rune(WORD[k]) {
						break
					}
					if k == 3 && mat[i-k][j-k] == 'S' {
						count++
					}
				}
			}
		}
	}
	fmt.Println(count)
}
