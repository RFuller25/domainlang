package builtins

import (
	"fmt"

	"domain/ir"
)

// The grid-neighbourhood builtins that answer with cell values rather than
// coordinates.
//
// neighbors4/neighbors8 return points, and an expression cannot map over a
// list, so "how many of my eight neighbours are `@`" — the commonest question
// asked of a puzzle grid — had no direct spelling inside a Map Cells lambda.
// These are that spelling:
//
//	neighborvals8(g, r, c)        the in-bounds neighbours' values
//	countneighbors8(g, r, c, v)   how many of them equal v
//
// The visiting order is neighbors4/neighbors8's: up, down, left, right, then
// the diagonals up-left, up-right, down-left, down-right.
//
// Over a Sparse<T> the plane has no edge, so every one of the four or eight
// surrounding cells is visited, and an unset one reads the default — the same
// cells around4/around8 name.

func init() {
	register(
		neighborVals("neighborvals4", false),
		neighborVals("neighborvals8", true),
		countNeighbors("countneighbors4", false),
		countNeighbors("countneighbors8", true),
	)
}

// gridArgs types the (Grid<T> | Sparse<T>, Int, Int) prefix every one of these
// shares and returns T.
func gridArgs(name string, a []*ir.Type) (*ir.Type, error) {
	if a[0] == nil || (a[0].Kind != ir.KGrid && a[0].Kind != ir.KSparse) {
		return nil, fmt.Errorf("%s needs a Grid or Sparse grid as its first argument, got %s", name, a[0])
	}
	for i := 1; i <= 2; i++ {
		if !a[i].Equal(ir.Int()) {
			return nil, fmt.Errorf("%s needs an Int row and column, got %s for argument %d", name, a[i], i+1)
		}
	}
	return a[0].Elem, nil
}

// neighbourDeltas are the offsets in neighbors4/neighbors8 order.
var neighbourDeltas = [8][2]int64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}}

// neighbourValues unpacks the (Grid<T> | Sparse<T>, Int, Int) prefix and
// returns the neighbours' values in order.
func neighbourValues(name string, a []ir.Value, diag bool) ([]ir.Value, error) {
	r, err := ir.AsInt(a[1])
	if err != nil {
		return nil, fmt.Errorf("%s: %v", name, err)
	}
	c, err := ir.AsInt(a[2])
	if err != nil {
		return nil, fmt.Errorf("%s: %v", name, err)
	}
	n := 4
	if diag {
		n = 8
	}
	switch g := a[0].(type) {
	case *ir.GridValue:
		out := make([]ir.Value, 0, n)
		for _, d := range neighbourDeltas[:n] {
			if v, ok := g.At(int(r+d[0]), int(c+d[1])); ok {
				out = append(out, v)
			}
		}
		return out, nil
	case *ir.SparseValue:
		out := make([]ir.Value, n)
		for i, d := range neighbourDeltas[:n] {
			out[i] = g.At(r+d[0], c+d[1])
		}
		return out, nil
	}
	return nil, fmt.Errorf("%s: expected a Grid or Sparse grid, got %s", name, ir.DescribeValue(a[0]))
}

func neighborVals(name string, diag bool) Spec {
	return Spec{Name: name, Arity: 3,
		Type: func(a []*ir.Type) (*ir.Type, error) {
			elem, err := gridArgs(name, a)
			if err != nil {
				return nil, err
			}
			return ir.List(elem), nil
		},
		Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
			vs, err := neighbourValues(name, a, diag)
			if err != nil {
				return nil, err
			}
			return vs, nil
		}}
}

// countNeighbors compares cells with ==, so it takes the scalar cell types —
// what a character grid, a digit grid or a Bool mask holds — and refuses the
// rest with a pointer to neighborvals.
func countNeighbors(name string, diag bool) Spec {
	return Spec{Name: name, Arity: 4,
		Type: func(a []*ir.Type) (*ir.Type, error) {
			elem, err := gridArgs(name, a)
			if err != nil {
				return nil, err
			}
			if elem == nil || (elem.Kind != ir.KInt && elem.Kind != ir.KText && elem.Kind != ir.KBool) {
				return nil, fmt.Errorf("%s counts cells of Int, Text or Bool, got cells of %s", name, elem)
			}
			if !a[3].Equal(elem) {
				return nil, fmt.Errorf("%s: the value to count must be a %s, like the grid's cells, got %s", name, elem, a[3])
			}
			return ir.Int(), nil
		},
		Eval: func(_ Env, a []ir.Value) (ir.Value, error) {
			vs, err := neighbourValues(name, a, diag)
			if err != nil {
				return nil, err
			}
			var n int64
			for _, v := range vs {
				if v == a[3] {
					n++
				}
			}
			return n, nil
		}}
}
