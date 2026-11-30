package codegen

import (
	"fmt"

	"domain/builtins"
	"domain/ir"
	"domain/solve"
)

// Emitters for the numerical expansions. The solvers themselves are package
// solve's own source, spliced in, so a compiled program runs exactly the code
// the interpreter does.

// solveHelper declares one of package solve's files, once.
func (g *gen) solveHelper(file string) {
	src, imports := solve.Decls(file)
	g.helper("dmSolve:"+file, src, imports...)
}

func (g *gen) emitSolveLinearSystem(n *ir.Node, in string) string {
	g.helper("dmFail", declFail, "fmt", "os")
	g.solveHelper("linear.go")
	fn := map[string]string{
		solve.ModeInteger:  "dmLinSolveInt",
		solve.ModeFloat:    "dmLinSolveFloat",
		solve.ModeSmallest: "dmLinSolveSmallest",
		solve.ModeXor:      "dmLinSolveXor",
	}[n.Meta["mode"].(string)]
	v, err := g.fresh("v"), g.fresh("err")
	g.wl("%s, %s := %s(%s)", v, err, fn, in)
	g.wl("if %s != nil {", err)
	g.in()
	g.wl(`dmFail("Solve Linear System: %%v", %s)`, err)
	g.out()
	g.wl("}")
	return v
}

func (g *gen) emitExtrapolate(n *ir.Node, in string) string {
	g.helper("dmFail", declFail, "fmt", "os")
	g.solveHelper("extrapolate.go")
	// The position rule is prims.extrapolateAt's.
	at := fmt.Sprintf("int64(len(%s))", in)
	if i, ok := n.Meta["index"].(int64); ok {
		at = fmt.Sprintf("int64(%d)", i)
	} else if n.Meta["mode"] == "Previous" {
		at = "int64(-1)"
	}
	v, err := g.fresh("v"), g.fresh("err")
	g.wl("%s, %s := dmExtrapolate(%s, %s)", v, err, in, at)
	g.wl("if %s != nil {", err)
	g.in()
	g.wl(`dmFail("Extrapolate: %%v", %s)`, err)
	g.out()
	g.wl("}")
	return v
}

func (g *gen) emitPolygonArea(n *ir.Node, in string) string {
	g.helper("dmFail", declFail, "fmt", "os")
	g.solveHelper("area.go")
	pts, p := g.fresh("pts"), g.fresh("p")
	g.wl("%s := make([][2]int64, 0, len(%s))", pts, in)
	g.wl("for _, %s := range %s {", p, in)
	g.in()
	if n.In.Elem.Kind == ir.KList {
		g.wl("if len(%s) != 2 {", p)
		g.in()
		g.wl(`dmFail("Polygon Area: corner %%d is not a pair of integers", len(%s))`, pts)
		g.out()
		g.wl("}")
		g.wl("%s = append(%s, [2]int64{%s[0], %s[1]})", pts, pts, p, p)
	} else {
		g.wl("%s = append(%s, [2]int64{%s.f0, %s.f1})", pts, pts, p, p)
	}
	g.out()
	g.wl("}")
	fn := map[string]string{
		"Area":     "dmPolygonArea",
		"Interior": "dmPolygonInterior",
		"Cells":    "dmPolygonCells",
	}[n.Meta["mode"].(string)]
	v, err := g.fresh("v"), g.fresh("err")
	g.wl("%s, %s := %s(%s)", v, err, fn, pts)
	g.wl("if %s != nil {", err)
	g.in()
	g.wl(`dmFail("Polygon Area: %%v", %s)`, err)
	g.out()
	g.wl("}")
	return v
}

// graphAdjOf converts a dmGraph into the index adjacency package solve reads.
func (g *gen) graphAdjOf(n *ir.Node, in string) string {
	g.chelper(n.In.Elem, "dmGraph", declGraph)
	adj, u, e := g.fresh("adj"), g.fresh("u"), g.fresh("e")
	g.wl("%s := make([][][2]int64, len(%s.nodes))", adj, in)
	g.wl("for %s := range %s.adj {", u, in)
	g.in()
	g.wl("for _, %s := range %s.adj[%s] {", e, in, u)
	g.in()
	g.wl("%s[%s] = append(%s[%s], [2]int64{int64(%s.to), %s.w})", adj, u, adj, u, e, e)
	g.out()
	g.wl("}")
	g.out()
	g.wl("}")
	return adj
}

func (g *gen) emitMinimumCut(n *ir.Node, in string) string {
	g.helper("dmFail", declFail, "fmt", "os")
	g.solveHelper("graph.go")
	nodeGo := asUnsupported1(n, "", func() string { return g.goType(n.In.Elem) })
	adj := g.graphAdjOf(n, in)
	size, side, err := g.fresh("size"), g.fresh("side"), g.fresh("err")
	g.wl("%s, %s, %s := dmMinCut(%s)", size, side, err, adj)
	g.wl("if %s != nil {", err)
	g.in()
	g.wl(`dmFail("Minimum Cut: %%v", %s)`, err)
	g.out()
	g.wl("}")
	switch n.Meta["mode"] {
	case "Size":
		g.wl("_ = %s", side)
		return size
	case "Edges":
		tup := asUnsupported1(n, "", func() string { return g.goType(n.Out.Elem) })
		out, e := g.fresh("cut"), g.fresh("e")
		g.wl("_ = %s", size)
		g.wl("%s := []%s{}", out, tup)
		g.wl("for _, %s := range dmCutEdges(%s, %s) {", e, adj, side)
		g.in()
		g.wl("%s = append(%s, %s{%s.nodes[%s[0]], %s.nodes[%s[1]]})", out, out, tup, in, e, in, e)
		g.out()
		g.wl("}")
		return out
	}
	a, b, i, s := g.fresh("a"), g.fresh("b"), g.fresh("i"), g.fresh("s")
	g.wl("_ = %s", size)
	g.wl("%s, %s := []%s{}, []%s{}", a, b, nodeGo, nodeGo)
	g.wl("for %s, %s := range %s {", i, s, side)
	g.in()
	g.wl("if %s {", s)
	g.in()
	g.wl("%s = append(%s, %s.nodes[%s])", a, a, in, i)
	g.out()
	g.wl("} else {")
	g.in()
	g.wl("%s = append(%s, %s.nodes[%s])", b, b, in, i)
	g.out()
	g.wl("}")
	g.out()
	g.wl("}")
	v := g.fresh("v")
	g.wl("%s := [][]%s{%s, %s}", v, nodeGo, a, b)
	return v
}

func (g *gen) emitLargestClique(n *ir.Node, in string) string {
	g.solveHelper("graph.go")
	nodeGo := asUnsupported1(n, "", func() string { return g.goType(n.In.Elem) })
	adj := g.graphAdjOf(n, in)
	out, i := g.fresh("clique"), g.fresh("i")
	g.wl("%s := []%s{}", out, nodeGo)
	g.wl("for _, %s := range dmLargestClique(%s) {", i, adj)
	g.in()
	g.wl("%s = append(%s, %s.nodes[%s])", out, out, in, i)
	g.out()
	g.wl("}")
	return out
}

func (g *gen) emitLongestPath(n *ir.Node, in string) string {
	g.solveHelper("graph.go")
	if grid, _ := n.Meta["grid"].(bool); grid {
		return g.emitLongestPathGrid(n, in)
	}
	s := g.graphSearchStart(n, in, "Longest Path", "Start", "start")
	t := g.graphSearchStart(n, in, "Longest Path", "Goal", "goal")
	adj := g.graphAdjOf(n, in)
	v := g.fresh("v")
	g.wl("%s := dmLongestPath(%s, %s, %s)", v, adj, s, t)
	return v
}

func (g *gen) emitLongestPathGrid(n *ir.Node, in string) string {
	g.helper("dmFail", declFail, "fmt", "os")
	g.helper("dmGrid", declGrid)
	g.helper("dmCheckStart", declCheckStart)
	mask := g.emitCellMask(n, in)
	var ends [2]string
	for k, key := range []string{"start", "goal"} {
		p := g.fresh("p")
		g.wl("%s := %s", p, g.metaValue(n, in, key))
		g.wl("dmCheckStart(%s.rows, %s.cols, %s.f0, %s.f1)", in, in, p, p)
		g.wl("if !%s[%s.f0*int64(%s.cols)+%s.f1] {", mask, p, in, p)
		g.in()
		g.wl(`dmFail("start (%%d, %%d) is not walkable", %s.f0, %s.f1)`, p, p)
		g.out()
		g.wl("}")
		ends[k] = fmt.Sprintf("int(%s.f0*int64(%s.cols)+%s.f1)", p, in, p)
	}
	slope := "nil"
	if n.Meta["mode"] == "Slopes" {
		slope = g.fresh("slope")
		i, c := g.fresh("i"), g.fresh("c")
		g.wl("%s := make([]int8, len(%s.cells))", slope, in)
		g.wl("for %s, %s := range %s.cells {", i, c, in)
		g.in()
		g.wl("%s[%s] = dmSlopeOf(%s)", slope, i, c)
		g.out()
		g.wl("}")
	}
	v := g.fresh("v")
	g.wl("%s := dmLongestPath(dmGridAdj(%s.rows, %s.cols, %s, %s), %s, %s)", v, in, in, mask, slope, ends[0], ends[1])
	return v
}

func init() {
	builtins.SetEmit("mapranges", func(e builtins.Emitter, a []string, types []*ir.Type) (string, *ir.Type, error) {
		src, imports := solve.Decls("ranges.go")
		e.Helper("dmSolve:ranges.go", src, imports...)
		e.Helper("dmFail", declFail, "fmt", "os")
		// A range is a point struct or a two-element slice; convert in and out.
		if types[0].Elem.Kind == ir.KList {
			return `func(rs [][]int64, rules [][]int64) [][]int64 {
	in := make([][2]int64, len(rs))
	for i, r := range rs {
		if len(r) != 2 {
			dmFail("mapranges: range %d is not a [lo, hi] pair", i)
		}
		in[i] = [2]int64{r[0], r[1]}
	}
	out, err := dmMapRanges(in, rules)
	if err != nil {
		dmFail("mapranges: %v", err)
	}
	res := make([][]int64, len(out))
	for i, r := range out {
		res[i] = []int64{r[0], r[1]}
	}
	return res
}(` + a[0] + ", " + a[1] + ")", types[0], nil
		}
		pt, err := e.PointGo()
		if err != nil {
			return "", nil, err
		}
		return `func(rs []` + pt + `, rules [][]int64) []` + pt + ` {
	in := make([][2]int64, len(rs))
	for i, r := range rs {
		in[i] = [2]int64{r.f0, r.f1}
	}
	out, err := dmMapRanges(in, rules)
	if err != nil {
		dmFail("mapranges: %v", err)
	}
	res := make([]` + pt + `, len(out))
	for i, r := range out {
		res[i] = ` + pt + `{r[0], r[1]}
	}
	return res
}(` + a[0] + ", " + a[1] + ")", types[0], nil
	})
}

func (g *gen) emitCompressCoordinates(n *ir.Node, in string) string {
	g.solveHelper("compress.go")
	gaps := n.Meta["gaps"].(bool)
	v := g.fresh("v")
	switch n.Meta["shape"] {
	case "ints":
		g.wl("%s := dmCompress([][]int64{%s}, %t)[0]", v, in, gaps)
		return v
	case "points":
		pt := g.pointGo()
		cols, cc, i, p := g.fresh("cols"), g.fresh("cc"), g.fresh("i"), g.fresh("p")
		g.wl("%s := [][]int64{make([]int64, len(%s)), make([]int64, len(%s))}", cols, in, in)
		g.wl("for %s, %s := range %s {", i, p, in)
		g.in()
		g.wl("%s[0][%s], %s[1][%s] = %s.f0, %s.f1", cols, i, cols, i, p, p)
		g.out()
		g.wl("}")
		g.wl("%s := dmCompress(%s, %t)", cc, cols, gaps)
		g.wl("%s := make([]%s, len(%s))", v, pt, in)
		g.wl("for %s := range %s {", i, v)
		g.in()
		g.wl("%s[%s] = %s{%s[0][%s], %s[1][%s]}", v, i, pt, cc, i, cc, i)
		g.out()
		g.wl("}")
		return v
	}
	g.helper("dmFail", declFail, "fmt", "os")
	cols, cc, i, k, row, w := g.fresh("cols"), g.fresh("cc"), g.fresh("i"), g.fresh("k"), g.fresh("row"), g.fresh("w")
	g.wl("%s := 0", w)
	g.wl("if len(%s) > 0 {", in)
	g.in()
	g.wl("%s = len(%s[0])", w, in)
	g.out()
	g.wl("}")
	g.wl("%s := make([][]int64, %s)", cols, w)
	g.wl("for %s := range %s {", k, cols)
	g.in()
	g.wl("%s[%s] = make([]int64, len(%s))", cols, k, in)
	g.out()
	g.wl("}")
	g.wl("for %s, %s := range %s {", i, row, in)
	g.in()
	g.wl("if len(%s) != %s {", row, w)
	g.in()
	g.wl(`dmFail("Compress Coordinates: coordinate %%d has %%d numbers, but the first has %%d", %s, len(%s), %s)`, i, row, w)
	g.out()
	g.wl("}")
	g.wl("for %s := range %s {", k, row)
	g.in()
	g.wl("%s[%s][%s] = %s[%s]", cols, k, i, row, k)
	g.out()
	g.wl("}")
	g.out()
	g.wl("}")
	g.wl("%s := dmCompress(%s, %t)", cc, cols, gaps)
	g.wl("%s := make([][]int64, len(%s))", v, in)
	g.wl("for %s := range %s {", i, v)
	g.in()
	g.wl("%s[%s] = make([]int64, %s)", v, i, w)
	g.wl("for %s := range %s[%s] {", k, v, i)
	g.in()
	g.wl("%s[%s][%s] = %s[%s][%s]", v, i, k, cc, k, i)
	g.out()
	g.wl("}")
	g.out()
	g.wl("}")
	return v
}

// emitComponentGroups is Connected Components with Answer: Sizes or Groups,
// over solve's dmComponentGroups like the interpreter.
func (g *gen) emitComponentGroups(n *ir.Node, in string) string {
	g.solveHelper("graph.go")
	groups := g.fresh("groups")
	isGraph, _ := n.Meta["graph"].(bool)
	member := ""
	if isGraph {
		adj := g.graphAdjOf(n, in)
		g.wl("%s := dmComponentGroups(%s, nil)", groups, adj)
		member = asUnsupported1(n, "", func() string { return g.goType(n.In.Elem) })
	} else {
		g.helper("dmGrid", declGrid)
		mask := g.emitCellMask(n, in)
		diag, _ := n.Meta["diagonal"].(bool)
		g.wl("%s := dmComponentGroups(dmGridLinks(%s.rows, %s.cols, %s, %t), %s)", groups, in, in, mask, diag, mask)
		member = g.pointGo()
	}
	if n.Meta["answer"] == "Sizes" {
		v := g.fresh("sizes")
		g.wl("%s := dmGroupSizes(%s)", v, groups)
		return v
	}
	v, grp, k, m := g.fresh("v"), g.fresh("grp"), g.fresh("k"), g.fresh("m")
	g.wl("%s := make([][]%s, len(%s))", v, member, groups)
	g.wl("for %s, %s := range %s {", k, grp, groups)
	g.in()
	g.wl("%s[%s] = make([]%s, len(%s))", v, k, member, grp)
	g.wl("for i, %s := range %s {", m, grp)
	g.in()
	if isGraph {
		g.wl("%s[%s][i] = %s.nodes[%s]", v, k, in, m)
	} else {
		g.wl("%s[%s][i] = %s{int64(%s / %s.cols), int64(%s %% %s.cols)}", v, k, member, m, in, m, in)
	}
	g.out()
	g.wl("}")
	g.out()
	g.wl("}")
	return v
}

func init() {
	builtins.SetEmit("nestedflat", func(e builtins.Emitter, a []string, _ []*ir.Type) (string, *ir.Type, error) {
		src, imports := solve.Decls("nested.go")
		e.Helper("dmSolve:nested.go", src, imports...)
		e.Helper("dmFail", declFail, "fmt", "os")
		pt, err := e.PointGo()
		if err != nil {
			return "", nil, err
		}
		return `func(s string) []` + pt + ` {
	flat, err := dmNestedFlat(s)
	if err != nil {
		dmFail("nestedflat: %v", err)
	}
	out := make([]` + pt + `, len(flat))
	for i, p := range flat {
		out[i] = ` + pt + `{p[0], p[1]}
	}
	return out
}(` + a[0] + ")", ir.List(ir.Tuple(ir.Int(), ir.Int())), nil
	})
	builtins.SetEmit("nestedcmp", func(e builtins.Emitter, a []string, _ []*ir.Type) (string, *ir.Type, error) {
		src, imports := solve.Decls("nested.go")
		e.Helper("dmSolve:nested.go", src, imports...)
		e.Helper("dmFail", declFail, "fmt", "os")
		return `func(x, y string) int64 {
	c, err := dmNestedCmp(x, y)
	if err != nil {
		dmFail("nestedcmp: %v", err)
	}
	return c
}(` + a[0] + ", " + a[1] + ")", ir.Int(), nil
	})
}

func (g *gen) emitSortNested(n *ir.Node, in string) string {
	g.helper("dmFail", declFail, "fmt", "os")
	g.solveHelper("nested.go")
	v, err := g.fresh("v"), g.fresh("err")
	g.wl("%s, %s := dmNestedSort(%s)", v, err, in)
	g.wl("if %s != nil {", err)
	g.in()
	g.wl(`dmFail("Sort Nested: %%v", %s)`, err)
	g.out()
	g.wl("}")
	return v
}
