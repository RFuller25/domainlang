package prims

import (
	"fmt"

	"domain/ast"
	"domain/ir"
	"domain/solve"
	"domain/token"
)

// The graph expansions backed by package solve: Minimum Cut, Largest Clique
// and Longest Path. Each turns the graph into index adjacency, which is the
// form the shared solvers (and the code generator's copy of them) read.

func graphAdj(g *ir.GraphValue) [][][2]int64 {
	adj := make([][][2]int64, g.Len())
	for u := range adj {
		for _, e := range g.AdjOf(u) {
			adj[u] = append(adj[u], [2]int64{int64(e.To), e.W})
		}
	}
	return adj
}

func asGraph(v ir.Value, prim string, pos token.Position) (*ir.GraphValue, error) {
	g, ok := v.(*ir.GraphValue)
	if !ok {
		return nil, runtimeErr(prim, pos, "expected a Graph, got %s", ir.DescribeValue(v))
	}
	return g, nil
}

// ---------------------------------------------------------------------------
// Domain Expansion: Minimum Cut — Graph<K> -> List<List<K>> | Int | List<(K, K)>
// ---------------------------------------------------------------------------

var minimumCut = &Primitive{
	ID:      "Minimum Cut",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Cut") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if err := graphInput("Minimum Cut", in, pos); err != nil {
			return nil, err
		}
		mode, err := modeArg(args, "Minimum Cut", "Sides", []string{"Sides", "Size", "Edges"}, pos)
		if err != nil {
			return nil, err
		}
		var out *ir.Type
		switch mode {
		case "Size":
			out = ir.Int()
		case "Edges":
			out = ir.List(ir.Tuple(in.Elem, in.Elem))
		default:
			out = ir.List(ir.List(in.Elem))
		}
		return &ir.Node{
			Prim: "Minimum Cut", In: in, Out: out,
			Display: "Minimum Cut (" + mode + ")", Pos: pos,
			Meta: map[string]any{"mode": mode, "node": in.Elem},
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				g, err := asGraph(v, "Minimum Cut", pos)
				if err != nil {
					return nil, err
				}
				adj := graphAdj(g)
				size, side, err := solve.MinCut(adj)
				if err != nil {
					return nil, runtimeErr("Minimum Cut", pos, "%v", err)
				}
				switch mode {
				case "Size":
					return size, nil
				case "Edges":
					var es []ir.Value
					for _, e := range solve.CutEdges(adj, side) {
						es = append(es, []ir.Value{g.NodeAt(e[0]), g.NodeAt(e[1])})
					}
					if es == nil {
						es = []ir.Value{}
					}
					return es, nil
				}
				a, b := []ir.Value{}, []ir.Value{}
				for i, s := range side {
					if s {
						a = append(a, g.NodeAt(i))
					} else {
						b = append(b, g.NodeAt(i))
					}
				}
				return []ir.Value{a, b}, nil
			},
		}, nil
	},
}

// ---------------------------------------------------------------------------
// Domain Expansion: Largest Clique — Graph<K> -> List<K>
// ---------------------------------------------------------------------------

var largestClique = &Primitive{
	ID:      "Largest Clique",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Clique") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if err := graphInput("Largest Clique", in, pos); err != nil {
			return nil, err
		}
		return &ir.Node{
			Prim: "Largest Clique", In: in, Out: ir.List(in.Elem),
			Display: "Largest Clique", Pos: pos,
			Meta: map[string]any{"node": in.Elem},
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				g, err := asGraph(v, "Largest Clique", pos)
				if err != nil {
					return nil, err
				}
				out := []ir.Value{}
				for _, i := range solve.LargestClique(graphAdj(g)) {
					out = append(out, g.NodeAt(i))
				}
				return out, nil
			},
		}, nil
	},
}

// ---------------------------------------------------------------------------
// Domain Expansion: Longest Path — Graph<K> × Start: × Goal: -> Int, or a
// Grid<T> × (T -> Bool) × Start: × Goal: points, walking orthogonally
// ---------------------------------------------------------------------------

var longestPath = &Primitive{
	ID:      "Longest Path",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Longest") && hasWord(op, "Path") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if in != nil && in.Kind == ir.KGrid {
			return longestPathGrid(args, in, pos)
		}
		if err := graphInput("Longest Path", in, pos); err != nil {
			return nil, err
		}
		fromM, err := measuredValue(args, "Longest Path", "Start", in, pos)
		if err != nil {
			return nil, err
		}
		toM, err := measuredValue(args, "Longest Path", "Goal", in, pos)
		if err != nil {
			return nil, err
		}
		for _, m := range []MeasuredValue{fromM, toM} {
			if !m.Type.Equal(in.Elem) {
				return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
					"Longest Path: %s: is %s but the graph's nodes are %s", m.Name, m.Type, in.Elem)}
			}
		}
		meta := map[string]any{"node": in.Elem}
		fromM.Meta(meta, "start")
		toM.Meta(meta, "goal")
		return &ir.Node{
			Prim: "Longest Path", In: in, Out: ir.Int(),
			Display: fmt.Sprintf("Longest Path from %s to %s", fromM.Describe(), toM.Describe()),
			Meta:    meta, Pos: pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				g, err := asGraph(v, "Longest Path", pos)
				if err != nil {
					return nil, err
				}
				s, err := graphStart(g, fromM, "Longest Path", "Start", v, pos)
				if err != nil {
					return nil, err
				}
				t, err := graphStart(g, toM, "Longest Path", "Goal", v, pos)
				if err != nil {
					return nil, err
				}
				return solve.LongestPath(graphAdj(g), s, t), nil
			},
		}, nil
	},
}

// longestPathGrid is Longest Path over a maze: the walkable cells (Using:),
// joined orthogonally, from the Start: point to the Goal: point. Mode: Slopes
// makes a cell holding ^ v < or > a one-way step in its arrow's direction.
func longestPathGrid(args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
	lam, err := requireLambda(args, 1, "Longest Path", pos)
	if err != nil {
		return nil, err
	}
	if err := requirePredicate(lam, in.Elem, "Longest Path", pos); err != nil {
		return nil, err
	}
	pt := ir.Tuple(ir.Int(), ir.Int())
	fromM, err := measuredValue(args, "Longest Path", "Start", in, pos)
	if err != nil {
		return nil, err
	}
	toM, err := measuredValue(args, "Longest Path", "Goal", in, pos)
	if err != nil {
		return nil, err
	}
	for _, m := range []MeasuredValue{fromM, toM} {
		if !m.Type.Equal(pt) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Longest Path over a Grid: %s: must be a point, such as %s: (g) -> point(0, 1), got %s", m.Name, m.Name, m.Type)}
		}
	}
	mode, err := modeArg(args, "Longest Path", "Free", []string{"Free", "Slopes"}, pos)
	if err != nil {
		return nil, err
	}
	if mode == "Slopes" && !in.Elem.Equal(ir.Text()) {
		return nil, &ResolveError{Pos: pos, Msg: "Longest Path: Mode: Slopes reads ^ v < > from a Grid of Text"}
	}
	meta := map[string]any{"lambda": lam, "grid": true, "mode": mode}
	fromM.Meta(meta, "start")
	toM.Meta(meta, "goal")
	return &ir.Node{
		Prim: "Longest Path", In: in, Out: ir.Int(),
		Display: fmt.Sprintf("Longest Path from %s to %s (%s)", fromM.Describe(), toM.Describe(), mode),
		Meta:    meta, Pos: pos,
		Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
			g, ok := v.(*ir.GridValue)
			if !ok {
				return nil, runtimeErr("Longest Path", pos, "expected Grid, got %s", ir.DescribeValue(v))
			}
			mask, err := walkableMask(g, lam, in.Elem, "Longest Path", pos)
			if err != nil {
				return nil, err
			}
			var ends [2]int
			for k, m := range []MeasuredValue{fromM, toM} {
				p, err := m.Resolve(v)
				if err != nil {
					return nil, err
				}
				t, _ := p.([]ir.Value)
				r, _ := ir.AsInt(t[0])
				c, _ := ir.AsInt(t[1])
				if err := checkStart(g, r, c, mask, "Longest Path", "walkable", pos); err != nil {
					return nil, err
				}
				ends[k] = int(r)*g.Cols + int(c)
			}
			var slope []int8
			if mode == "Slopes" {
				slope = make([]int8, len(g.Cells))
				for i, cell := range g.Cells {
					s, _ := cell.(string)
					slope[i] = solve.SlopeOf(s)
				}
			}
			return solve.LongestPath(solve.GridAdj(g.Rows, g.Cols, mask, slope), ends[0], ends[1]), nil
		},
	}, nil
}
