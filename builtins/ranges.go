package builtins

import (
	"fmt"

	"domain/ir"
	"domain/solve"
)

// mapranges(ranges, rules) sends inclusive ranges through [destination,
// source, length] rules — see solve/ranges.go. It is a builtin rather than an
// expansion because it has two inputs, and as a builtin it is a Fold's step:
// fold the seed ranges through each block of rules.

func init() {
	register(Spec{Name: "mapranges", Arity: 2,
		Type: func(a []*ir.Type) (*ir.Type, error) {
			if !rangeListType(a[0]) {
				return nil, fmt.Errorf("mapranges needs ranges as a List<(Int, Int)> or List<List<Int>> of [lo, hi], got %s", a[0])
			}
			if !a[1].Equal(ir.List(ir.List(ir.Int()))) {
				return nil, fmt.Errorf("mapranges needs rules as a List<List<Int>> of [destination, source, length], got %s", a[1])
			}
			return a[0], nil
		},
		Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
			rs, err := ir.AsList(a[0])
			if err != nil {
				return nil, fmt.Errorf("mapranges: %v", err)
			}
			ranges := make([][2]int64, len(rs))
			for i, r := range rs {
				p, ok := r.([]ir.Value)
				if !ok || len(p) != 2 {
					return nil, fmt.Errorf("mapranges: range %d is not a [lo, hi] pair", i)
				}
				lo, err1 := ir.AsInt(p[0])
				hi, err2 := ir.AsInt(p[1])
				if err1 != nil || err2 != nil {
					return nil, fmt.Errorf("mapranges: range %d is not a [lo, hi] pair", i)
				}
				ranges[i] = [2]int64{lo, hi}
			}
			rl, err := ir.AsList(a[1])
			if err != nil {
				return nil, fmt.Errorf("mapranges: %v", err)
			}
			rules := make([][]int64, len(rl))
			for i, r := range rl {
				xs, err := ir.AsList(r)
				if err != nil {
					return nil, fmt.Errorf("mapranges: %v", err)
				}
				rules[i] = make([]int64, len(xs))
				for j, x := range xs {
					if rules[i][j], err = ir.AsInt(x); err != nil {
						return nil, fmt.Errorf("mapranges: %v", err)
					}
				}
			}
			out, err := solve.MapRanges(ranges, rules)
			if err != nil {
				return nil, fmt.Errorf("mapranges: %v", err)
			}
			vs := make([]ir.Value, len(out))
			for i, r := range out {
				vs[i] = []ir.Value{r[0], r[1]}
			}
			return vs, nil
		}})
}

func rangeListType(t *ir.Type) bool {
	return t.Equal(ir.List(ir.Tuple(ir.Int(), ir.Int()))) || t.Equal(ir.List(ir.List(ir.Int())))
}
