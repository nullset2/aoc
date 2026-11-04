package main

import (
	"fmt"
	"math"

	"github.com/nullset2/aoc/aoc"
	"gonum.org/v1/gonum/mat"
)

func isInteger(f float64) bool {
	rounded := math.Round(f)
	return math.Abs(f-rounded) < 1e-9
}

func main() {
	blocks := aoc.MustReadBlocks("input13.txt")
	tokens := 0

	for _, block := range blocks {
		var a, b, c, d, e, f float64
		fmt.Sscanf(block[0], "Button A: X+%v, Y+%v", &a, &c)
		fmt.Sscanf(block[1], "Button B: X+%v, Y+%v", &b, &d)
		fmt.Sscanf(block[2], "Prize: X=%v, Y=%v", &e, &f)

		coef := mat.NewDense(2, 2, []float64{a, b, c, d})
		res := mat.NewVecDense(2, []float64{e, f})

		var x mat.VecDense
		err := x.SolveVec(coef, res)
		if err != nil {
			fmt.Println(err)
			continue
		}
		var ans []int
		failed := false
		for _, root := range x.RawVector().Data {
			if isInteger(root) {
				ans = append(ans, int(math.Round(root)))
			} else {
				failed = true
				break
			}
		}
		if failed {
			continue
		}

		tokens += 3 * ans[0]
		tokens += ans[1]
	}

	fmt.Println(tokens)

}
