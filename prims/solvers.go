package prims

import (
	"fmt"
	"sort"
	"strings"

	"domain/ast"
	"domain/ir"
	"domain/solve"
	"domain/token"
)

// The numerical expansions: Solve Linear System, Extrapolate and Polygon Area.
// Each is a thin shell around package solve, which the code generator splices
// into compiled programs, so the two backends run one implementation.

// modeArg reads an optional Mode: from a fixed set, returning def when absent.
func modeArg(args ArgSet, prim string, def string, modes []string, pos token.Position) (string, error) {
	name, ok := args.Ident("Mode")
	if !ok {
		return def, nil
	}
	for _, m := range modes {
		if strings.EqualFold(name, m) {
			return m, nil
		}
	}
	sorted := append([]string(nil), modes...)
	sort.Strings(sorted)
	return "", &ResolveError{Pos: pos,
		Msg: fmt.Sprintf("%s: unknown Mode %q (%s)", prim, name, strings.Join(sorted, ", "))}
}

// ---------------------------------------------------------------------------
// Domain Expansion: Solve Linear System — List<List<Int>> -> List<Int>
// (or List<Float>). Each inner list is one equation: its coefficients, one
// per unknown, then the right-hand side.
// ---------------------------------------------------------------------------

var solveLinearSystem = &Primitive{
	ID:      "Solve Linear System",
	Keyword: "Domain Expansion",
	Match: func(op *ast.Operation) bool {
		return hasWord(op, "Linear") && (hasWord(op, "System") || hasWord(op, "Equations"))
	},
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if !in.Equal(ir.List(ir.List(ir.Int()))) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Solve Linear System expects List<List<Int>> — one list per equation, its coefficients and then "+
					"the right-hand side — got %s", in)}
		}
		mode, err := modeArg(args, "Solve Linear System", solve.ModeInteger,
			[]string{solve.ModeInteger, solve.ModeFloat, solve.ModeSmallest, solve.ModeXor}, pos)
		if err != nil {
			return nil, err
		}
		out := ir.List(ir.Int())
		if mode == solve.ModeFloat {
			out = ir.List(ir.Float())
		}
		return &ir.Node{
			Prim:    "Solve Linear System",
			In:      in,
			Out:     out,
			Display: "Solve Linear System (" + mode + ")",
			Meta:    map[string]any{"mode": mode},
			Pos:     pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				rows, err := intRows(v)
				if err != nil {
					return nil, runtimeErr("Solve Linear System", pos, "%v", err)
				}
				var res ir.Value
				switch mode {
				case solve.ModeFloat:
					var xs []float64
					xs, err = solve.LinearFloat(rows)
					out := make([]ir.Value, len(xs))
					for i, x := range xs {
						out[i] = x
					}
					res = out
				case solve.ModeSmallest:
					var xs []int64
					xs, err = solve.LinearSmallest(rows)
					res = intValues(xs)
				case solve.ModeXor:
					var xs []int64
					xs, err = solve.LinearXor(rows)
					res = intValues(xs)
				default:
					var xs []int64
					xs, err = solve.LinearInt(rows)
					res = intValues(xs)
				}
				if err != nil {
					return nil, runtimeErr("Solve Linear System", pos, "%v", err)
				}
				return res, nil
			},
		}, nil
	},
}

func intRows(v ir.Value) ([][]int64, error) {
	rows, err := ir.AsList(v)
	if err != nil {
		return nil, err
	}
	out := make([][]int64, len(rows))
	for i, r := range rows {
		xs, err := ir.AsList(r)
		if err != nil {
			return nil, err
		}
		out[i] = make([]int64, len(xs))
		for j, x := range xs {
			if out[i][j], err = ir.AsInt(x); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func intValues(xs []int64) []ir.Value {
	out := make([]ir.Value, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

// ---------------------------------------------------------------------------
// Domain Expansion: Extrapolate — List<Int> -> Int. The next term (or the
// previous, or the one at Index:) of the lowest-degree polynomial through the
// sequence, found exactly by finite differences.
// ---------------------------------------------------------------------------

var extrapolate = &Primitive{
	ID:      "Extrapolate",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Extrapolate") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if !in.Equal(ir.List(ir.Int())) {
			return nil, &ResolveError{Pos: pos,
				Msg: fmt.Sprintf("Extrapolate expects a List<Int> sequence, got %s", in)}
		}
		idx, hasIdx := args.Int("Index")
		mode, err := modeArg(args, "Extrapolate", "Next", []string{"Next", "Previous"}, pos)
		if err != nil {
			return nil, err
		}
		if hasIdx && args.Has("Mode") {
			return nil, &ResolveError{Pos: pos,
				Msg: "Extrapolate: give Mode: (Next or Previous) or Index:, not both"}
		}
		meta := map[string]any{"mode": mode}
		display := "Extrapolate (" + mode + ")"
		if hasIdx {
			meta["index"] = idx
			display = fmt.Sprintf("Extrapolate (Index %d)", idx)
		}
		return &ir.Node{
			Prim:    "Extrapolate",
			In:      in,
			Out:     ir.Int(),
			Display: display,
			Meta:    meta,
			Pos:     pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				vs, err := ir.AsList(v)
				if err != nil {
					return nil, runtimeErr("Extrapolate", pos, "%v", err)
				}
				xs := make([]int64, len(vs))
				for i, x := range vs {
					if xs[i], err = ir.AsInt(x); err != nil {
						return nil, runtimeErr("Extrapolate", pos, "%v", err)
					}
				}
				at := extrapolateAt(meta, len(xs))
				r, err := solve.Extrapolate(xs, at)
				if err != nil {
					return nil, runtimeErr("Extrapolate", pos, "%v", err)
				}
				return r, nil
			},
		}, nil
	},
}

// extrapolateAt is the position Extrapolate evaluates at, for a sequence of n
// terms. Codegen emits the same rule.
func extrapolateAt(meta map[string]any, n int) int64 {
	if i, ok := meta["index"].(int64); ok {
		return i
	}
	if meta["mode"] == "Previous" {
		return -1
	}
	return int64(n)
}

// ---------------------------------------------------------------------------
// Domain Expansion: Polygon Area — List<(Int, Int)> | List<List<Int>> -> Float | Int. The
// corners of a closed polygon in order: its area (shoelace), the lattice
// points strictly inside (Pick), or the cells inside and on it.
// ---------------------------------------------------------------------------

var polygonArea = &Primitive{
	ID:      "Polygon Area",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Polygon") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		// Points, or pairs of integers as Extract Integers gives them per line.
		if !in.Equal(ir.List(ir.Tuple(ir.Int(), ir.Int()))) && !in.Equal(ir.List(ir.List(ir.Int()))) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Polygon Area expects the corners in order, as a List<(Int, Int)> of points or a List<List<Int>> of pairs, got %s", in)}
		}
		mode, err := modeArg(args, "Polygon Area", "Area", []string{"Area", "Interior", "Cells"}, pos)
		if err != nil {
			return nil, err
		}
		out := ir.Int()
		if mode == "Area" {
			out = ir.Float()
		}
		return &ir.Node{
			Prim:    "Polygon Area",
			In:      in,
			Out:     out,
			Display: "Polygon Area (" + mode + ")",
			Meta:    map[string]any{"mode": mode},
			Pos:     pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				vs, err := ir.AsList(v)
				if err != nil {
					return nil, runtimeErr("Polygon Area", pos, "%v", err)
				}
				pts := make([][2]int64, len(vs))
				for i, p := range vs {
					t, ok := p.([]ir.Value)
					if !ok || len(t) != 2 {
						return nil, runtimeErr("Polygon Area", pos, "corner %d is not a pair of integers", i)
					}
					r, err1 := ir.AsInt(t[0])
					c, err2 := ir.AsInt(t[1])
					if err1 != nil || err2 != nil {
						return nil, runtimeErr("Polygon Area", pos, "corner %d is not a pair of integers", i)
					}
					pts[i] = [2]int64{r, c}
				}
				var res ir.Value
				switch mode {
				case "Interior":
					res, err = solve.PolygonInterior(pts)
				case "Cells":
					res, err = solve.PolygonCells(pts)
				default:
					res, err = solve.PolygonArea(pts)
				}
				if err != nil {
					return nil, runtimeErr("Polygon Area", pos, "%v", err)
				}
				return res, nil
			},
		}, nil
	},
}

// ---------------------------------------------------------------------------
// Domain Expansion: Compress Coordinates — List<Int> | List<(Int, Int)> |
// List<List<Int>> -> the same shape, each coordinate replaced by its rank.
// ---------------------------------------------------------------------------

var compressCoordinates = &Primitive{
	ID:      "Compress Coordinates",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Compress") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		var shape string
		switch {
		case in.Equal(ir.List(ir.Int())):
			shape = "ints"
		case in.Equal(ir.List(ir.Tuple(ir.Int(), ir.Int()))):
			shape = "points"
		case in.Equal(ir.List(ir.List(ir.Int()))):
			shape = "rows"
		default:
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Compress Coordinates expects a List<Int>, a List<(Int, Int)> of points or a List<List<Int>> of coordinates, got %s", in)}
		}
		mode, err := modeArg(args, "Compress Coordinates", "Dense", []string{"Dense", "Gaps"}, pos)
		if err != nil {
			return nil, err
		}
		gaps := mode == "Gaps"
		return &ir.Node{
			Prim: "Compress Coordinates", In: in, Out: in,
			Display: "Compress Coordinates (" + mode + ")", Pos: pos,
			Meta: map[string]any{"gaps": gaps, "shape": shape},
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				xs, err := ir.AsList(v)
				if err != nil {
					return nil, runtimeErr("Compress Coordinates", pos, "%v", err)
				}
				if shape == "ints" {
					col := make([]int64, len(xs))
					for i, x := range xs {
						if col[i], err = ir.AsInt(x); err != nil {
							return nil, runtimeErr("Compress Coordinates", pos, "%v", err)
						}
					}
					return intValues(solve.Compress([][]int64{col}, gaps)[0]), nil
				}
				// Points and rows: one column per position.
				width := 2
				if shape == "rows" && len(xs) > 0 {
					first, _ := xs[0].([]ir.Value)
					width = len(first)
				}
				cols := make([][]int64, width)
				for k := range cols {
					cols[k] = make([]int64, len(xs))
				}
				for i, x := range xs {
					t, _ := x.([]ir.Value)
					if len(t) != width {
						return nil, runtimeErr("Compress Coordinates", pos,
							"coordinate %d has %d numbers, but the first has %d", i, len(t), width)
					}
					for k := range t {
						if cols[k][i], err = ir.AsInt(t[k]); err != nil {
							return nil, runtimeErr("Compress Coordinates", pos, "%v", err)
						}
					}
				}
				cc := solve.Compress(cols, gaps)
				out := make([]ir.Value, len(xs))
				for i := range xs {
					t := make([]ir.Value, width)
					for k := range t {
						t[k] = cc[k][i]
					}
					out[i] = t
				}
				return out, nil
			},
		}, nil
	},
}

// modeArgNamed is modeArg for an argument other than Mode:.
func modeArgNamed(args ArgSet, prim, name, def string, modes []string, pos token.Position) (string, error) {
	got, ok := args.Ident(name)
	if !ok {
		return def, nil
	}
	for _, m := range modes {
		if strings.EqualFold(got, m) {
			return m, nil
		}
	}
	sorted := append([]string(nil), modes...)
	sort.Strings(sorted)
	return "", &ResolveError{Pos: pos,
		Msg: fmt.Sprintf("%s: unknown %s %q (%s)", prim, name, got, strings.Join(sorted, ", "))}
}

// componentGroupsNode is Connected Components with Answer: Sizes or Groups:
// the pieces themselves, or how big each is (largest first), over a Graph
// (arcs read as undirected) or over a Grid's cells that Using: accepts.
func componentGroupsNode(args ArgSet, in *ir.Type, answer string, pos token.Position) (*ir.Node, error) {
	const prim = "Connected Components"
	meta := map[string]any{"answer": answer}
	var member *ir.Type
	var lam *ast.Lambda
	diagonal := false
	switch {
	case in != nil && in.Kind == ir.KGraph:
		meta["graph"] = true
		member = in.Elem
	case in != nil && in.Kind == ir.KGrid:
		var err error
		if lam, err = requireLambda(args, 1, prim, pos); err != nil {
			return nil, err
		}
		if err := requirePredicate(lam, in.Elem, prim, pos); err != nil {
			return nil, err
		}
		if diagonal, err = connectivity(args, prim, pos); err != nil {
			return nil, err
		}
		meta["lambda"], meta["diagonal"] = lam, diagonal
		member = ir.Tuple(ir.Int(), ir.Int())
	default:
		return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf("Connected Components expects a Grid or a Graph, got %s", in)}
	}
	out := ir.List(ir.Int())
	if answer == "Groups" {
		out = ir.List(ir.List(member))
	}
	return &ir.Node{
		Prim: prim, In: in, Out: out,
		Display: "Connected Components (" + answer + ")", Meta: meta, Pos: pos,
		Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
			var groups [][]int
			name := func(i int) ir.Value { return nil }
			switch g := v.(type) {
			case *ir.GraphValue:
				groups = solve.ComponentGroups(graphAdj(g), nil)
				name = func(i int) ir.Value { return g.NodeAt(i) }
			case *ir.GridValue:
				mask, err := walkableMask(g, lam, in.Elem, prim, pos)
				if err != nil {
					return nil, err
				}
				groups = solve.ComponentGroups(solve.GridLinks(g.Rows, g.Cols, mask, diagonal), mask)
				cols := g.Cols
				name = func(i int) ir.Value { return []ir.Value{int64(i / cols), int64(i % cols)} }
			default:
				return nil, runtimeErr(prim, pos, "expected a Grid or a Graph, got %s", ir.DescribeValue(v))
			}
			if answer == "Sizes" {
				return intValues(solve.GroupSizes(groups)), nil
			}
			res := make([]ir.Value, len(groups))
			for i, grp := range groups {
				ms := make([]ir.Value, len(grp))
				for k, m := range grp {
					ms[k] = name(m)
				}
				res[i] = ms
			}
			return res, nil
		},
	}, nil
}

// ---------------------------------------------------------------------------
// Domain Expansion: Sort Nested — List<Text> -> List<Text>. Nested lists
// written as text (`[1,[2,3]]`), sorted by the packet ordering: numbers by
// value, lists element by element, a number against a list as a one-element
// list. Stable. See solve/nested.go.
// ---------------------------------------------------------------------------

var sortNested = &Primitive{
	ID:      "Sort Nested",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Sort") && hasWord(op, "Nested") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if !in.Equal(ir.List(ir.Text())) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Sort Nested expects a List<Text> of nested lists like [1,[2,3]], got %s", in)}
		}
		return &ir.Node{
			Prim: "Sort Nested", In: in, Out: in, Display: "Sort Nested", Pos: pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				vs, err := ir.AsList(v)
				if err != nil {
					return nil, runtimeErr("Sort Nested", pos, "%v", err)
				}
				xs := make([]string, len(vs))
				for i, x := range vs {
					s, ok := x.(string)
					if !ok {
						return nil, runtimeErr("Sort Nested", pos, "element %d is not Text", i)
					}
					xs[i] = s
				}
				sorted, err := solve.NestedSort(xs)
				if err != nil {
					return nil, runtimeErr("Sort Nested", pos, "%v", err)
				}
				out := make([]ir.Value, len(sorted))
				for i, s := range sorted {
					out[i] = s
				}
				return out, nil
			},
		}, nil
	},
}
