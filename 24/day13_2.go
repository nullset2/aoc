package main

import (
	"fmt"
	"math/big"

	"github.com/nullset2/aoc/aoc"
)

func solveSystemOfEquations(a, b, c, d, e, f *big.Float) (*big.Float, *big.Float, error) {
	det := new(big.Float).Sub(new(big.Float).Mul(a, d), new(big.Float).Mul(b, c))

	if det.Cmp(big.NewFloat(0)) == 0 {
		return nil, nil, fmt.Errorf("")
	}

	detX := new(big.Float).Sub(new(big.Float).Mul(e, d), new(big.Float).Mul(b, f))
	detY := new(big.Float).Sub(new(big.Float).Mul(a, f), new(big.Float).Mul(e, c))

	x := new(big.Float).Quo(detX, det)
	y := new(big.Float).Quo(detY, det)

	return x, y, nil
}

func main() {
	blocks := aoc.MustReadBlocks("input13.txt")
	tokens := int64(0)

	for _, block := range blocks {
		var a, b, c, d, e, f float64
		fmt.Sscanf(block[0], "Button A: X+%v, Y+%v", &a, &c)
		fmt.Sscanf(block[1], "Button B: X+%v, Y+%v", &b, &d)
		fmt.Sscanf(block[2], "Prize: X=%v, Y=%v", &e, &f)

		e = e + 10000000000000
		f = f + 10000000000000

		ab := big.NewFloat(a)
		bb := big.NewFloat(b)
		cb := big.NewFloat(c)
		db := big.NewFloat(d)
		eb := big.NewFloat(e)
		fb := big.NewFloat(f)

		x, y, err := solveSystemOfEquations(ab, bb, cb, db, eb, fb)
		if err != nil {
			fmt.Println(err)
			return
		}

		if x.IsInt() && y.IsInt() {
			i, _ := x.Int64()
			tokens += 3 * i
			j, _ := y.Int64()
			tokens += j
		}
	}

	fmt.Println(tokens)

}
