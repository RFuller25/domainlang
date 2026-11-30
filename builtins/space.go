package builtins

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"

	"domain/ir"
)

// Distances in any number of dimensions, and md5.
//
// point/manhattan/chebyshev are 2-D, because grids are. Puzzles in space —
// junction boxes in 3-D, nanobots with a radius — carry three or four numbers
// a point, as a List<Int> from Extract Integers or a tuple. These take either,
// of any length, as long as both sides match:
//
//	sqdist(a, b)    Σ (aᵢ - bᵢ)²  — squared Euclidean, exact, for ordering by distance
//	taxicab(a, b)   Σ |aᵢ - bᵢ|   — Manhattan distance in n dimensions
//	md5(s)          the MD5 digest of s as 32 lowercase hex digits

func init() {
	register(
		vectorDist("sqdist", func(d int64) int64 { return d * d }),
		vectorDist("taxicab", func(d int64) int64 {
			if d < 0 {
				return -d
			}
			return d
		}),
		Spec{Name: "md5", Arity: 1,
			Type: func(a []*ir.Type) (*ir.Type, error) {
				if !a[0].Equal(ir.Text()) {
					return nil, fmt.Errorf("md5 needs Text, got %s", a[0])
				}
				return ir.Text(), nil
			},
			Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
				s, ok := a[0].(string)
				if !ok {
					return nil, fmt.Errorf("md5: expected Text, got %s", ir.DescribeValue(a[0]))
				}
				sum := md5.Sum([]byte(s))
				return hex.EncodeToString(sum[:]), nil
			}},
	)
}

// IntVector reports whether t is a List<Int> or a tuple whose fields are all
// Int, and the tuple's size (0 for a list).
func IntVector(t *ir.Type) (ok bool, size int) {
	if t == nil {
		return false, 0
	}
	if t.Equal(ir.List(ir.Int())) {
		return true, 0
	}
	if t.Kind != ir.KTuple {
		return false, 0
	}
	for _, e := range t.Elems {
		if !e.Equal(ir.Int()) {
			return false, 0
		}
	}
	return true, len(t.Elems)
}

func vectorDist(name string, term func(int64) int64) Spec {
	return Spec{Name: name, Arity: 2,
		Type: func(a []*ir.Type) (*ir.Type, error) {
			for i := range 2 {
				if ok, _ := IntVector(a[i]); !ok {
					return nil, fmt.Errorf("%s needs two List<Int> or two tuples of Ints, got %s", name, a[i])
				}
			}
			if !a[0].Equal(a[1]) {
				return nil, fmt.Errorf("%s needs both sides the same shape, got %s and %s", name, a[0], a[1])
			}
			return ir.Int(), nil
		},
		Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
			x, ok1 := a[0].([]ir.Value)
			y, ok2 := a[1].([]ir.Value)
			if !ok1 || !ok2 {
				return nil, fmt.Errorf("%s: expected two lists of Ints", name)
			}
			if len(x) != len(y) {
				return nil, fmt.Errorf("%s: the points have %d and %d coordinates", name, len(x), len(y))
			}
			var s int64
			for i := range x {
				p, err1 := ir.AsInt(x[i])
				q, err2 := ir.AsInt(y[i])
				if err1 != nil || err2 != nil {
					return nil, fmt.Errorf("%s: expected Int coordinates", name)
				}
				s += term(p - q)
			}
			return s, nil
		}}
}
