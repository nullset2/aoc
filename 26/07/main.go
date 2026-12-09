package main

import (
	"fmt"
	"strings"

	z3 "github.com/Z3Prover/z3/src/api/go"
	"github.com/nullset2/aoc/aoc"
)

func main() {
	ctx := z3.NewContext()
	solver := ctx.NewSolver()
	file := aoc.MustReadLines("input.txt")

	for _, line := range file {
		if strings.Contains(line, "is at") {
			var loc string
			var x, y int
			_, err := fmt.Sscanf(line, "%s is at %d,%d", &loc, &x, &y)
			if err != nil {
				panic(err)
			}

			solver.Assert(ctx.MkEq(
				ctx.MkRealConst(loc+"_X"), ctx.MkReal(x, 1)))

			solver.Assert(ctx.MkEq(
				ctx.MkRealConst(loc+"_Y"), ctx.MkReal(y, 1)))

		} else if strings.Contains(line, "from") {
			var loc string
			var dx, dy int
			var loc2 string
			_, err := fmt.Sscanf(line, "%s is %d,%d from %s", &loc, &dx, &dy, &loc2)
			if err != nil {
				panic(err)
			}

			solver.Assert(
				ctx.MkEq(
					ctx.MkRealConst(loc+"_X"),
					ctx.MkAdd(
						ctx.MkRealConst(loc2+"_X"),
						ctx.MkReal(dx, 1))))

			solver.Assert(
				ctx.MkEq(
					ctx.MkRealConst(loc+"_Y"),
					ctx.MkAdd(ctx.MkRealConst(loc2+"_Y"),
						ctx.MkReal(dy, 1))))
		} else if strings.Contains(line, "between") {
			var loc string
			var a, b string
			_, err := fmt.Sscanf(line, "%s is between %s and %s", &loc, &a, &b)
			if err != nil {
				panic(err)
			}

			solver.Assert(ctx.MkEq(
				ctx.MkRealConst(loc+"_X"),
				ctx.MkDiv(
					ctx.MkAdd(
						ctx.MkRealConst(a+"_X"),
						ctx.MkRealConst(b+"_X")),
					ctx.MkReal(2, 1))))

			solver.Assert(ctx.MkEq(
				ctx.MkRealConst(loc+"_Y"),
				ctx.MkDiv(
					ctx.MkAdd(
						ctx.MkRealConst(a+"_Y"),
						ctx.MkRealConst(b+"_Y")),
					ctx.MkReal(2, 1))))
		}
	}

	if solver.Check() == z3.Satisfiable {
		model := solver.Model()
		if v, ok := model.Eval(ctx.MkRealConst("SHOVEL_X"), true); ok {
			fmt.Println("SHOVEL_X =", v.String())
		}
		if v, ok := model.Eval(ctx.MkRealConst("SHOVEL_Y"), true); ok {
			fmt.Println("SHOVEL_Y =", v.String())
		}
		if v, ok := model.Eval(ctx.MkRealConst("X_X"), true); ok {
			fmt.Println("X_X =", v.String())
		}
		if v, ok := model.Eval(ctx.MkRealConst("X_Y"), true); ok {
			fmt.Println("X_Y =", v.String())
		}
	} else {
		fmt.Println("not sat")
	}
}
