package builtins

import (
	"fmt"

	"domain/ir"
	"domain/solve"
)

// Nested lists written as text — see solve/nested.go.
//
//	nestedflat(s)     every number with how many lists enclose it
//	nestedcmp(a, b)   -1, 0 or 1 by the packet ordering

func init() {
	register(
		Spec{Name: "nestedflat", Arity: 1,
			Type: func(a []*ir.Type) (*ir.Type, error) {
				if !a[0].Equal(ir.Text()) {
					return nil, fmt.Errorf("nestedflat needs Text, got %s", a[0])
				}
				return ir.List(ir.Tuple(ir.Int(), ir.Int())), nil
			},
			Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
				s, ok := a[0].(string)
				if !ok {
					return nil, fmt.Errorf("nestedflat: expected Text, got %s", ir.DescribeValue(a[0]))
				}
				flat, err := solve.NestedFlat(s)
				if err != nil {
					return nil, fmt.Errorf("nestedflat: %v", err)
				}
				out := make([]ir.Value, len(flat))
				for i, p := range flat {
					out[i] = []ir.Value{p[0], p[1]}
				}
				return out, nil
			}},
		Spec{Name: "nestedcmp", Arity: 2,
			Type: allText("nestedcmp", 2, ir.Int()),
			Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
				x, ok1 := a[0].(string)
				y, ok2 := a[1].(string)
				if !ok1 || !ok2 {
					return nil, fmt.Errorf("nestedcmp: expected Text arguments")
				}
				c, err := solve.NestedCmp(x, y)
				if err != nil {
					return nil, fmt.Errorf("nestedcmp: %v", err)
				}
				return c, nil
			}},
	)
}
