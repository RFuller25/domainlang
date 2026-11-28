package codegen

import (
	"fmt"

	"domain/ir"
	"domain/prims"
)

// Simple Domain loops. The body is a resolved node list (stashed in Meta by
// prims/control.go); it is emitted once inside a Go loop that threads a
// single mutable variable. Bodies preserve the value type by construction,
// so the reassignment always typechecks.

// dmMaxLoopIterations mirrors prims.maxLoopIterations' default, and must keep
// mirroring it: a program that runs interpreted and dies compiled (or the
// reverse) is the one failure mode a shared ceiling exists to prevent. The
// guard is emitted only when this is positive, so setting it to zero strips
// the counter comparison out of the binary entirely.
const dmMaxLoopIterations = 1_000_000_000

// comparableScalarElem reports whether t is a list whose element is a scalar
// comparable with Go's != (so convergence can be detected inline).
func comparableScalarElem(t *ir.Type) bool {
	if t == nil || t.Kind != ir.KList || t.Elem == nil {
		return false
	}
	switch t.Elem.Kind {
	case ir.KInt, ir.KFloat, ir.KText, ir.KBool:
		return true
	}
	return false
}

// emitFixedPointMapLoop emits one iteration of a Fixed-Point loop whose body is
// a single Map Each over a comparable-scalar list: it builds the next slice and
// tracks whether any element changed in the same pass, then converges (commit +
// break) when nothing changed — identical semantics to the general
// map-then-deep-equal path, with half the per-iteration element visits. `it` is
// the enclosing loop counter and `v` the loop-carried variable.
func (g *gen) emitFixedPointMapLoop(mapNode *ir.Node, v, it string) {
	lam := g.nodeLambda(mapNode)
	elemGo := asUnsupported1(mapNode, "", func() string { return g.goType(mapNode.Out.Elem) })
	next, i, e, nv := g.fresh("next"), g.fresh("i"), g.fresh("e"), g.fresh("nv")
	changed := g.fresh("changed")
	body, _ := asUnsupported2(mapNode, "lambda: ", func() (string, *ir.Type) {
		return g.compileExpr(lam.Body, exprEnv{lam.Params[0]: {expr: e, typ: mapNode.In.Elem}})
	})
	g.wl("%s := make([]%s, len(%s))", next, elemGo, v)
	g.wl("%s := false", changed)
	g.wl("for %s, %s := range %s {", i, e, v)
	g.in()
	g.wl("%s := %s", nv, body)
	g.wl("%s[%s] = %s", next, i, nv)
	g.wl("if %s != %s[%s] { %s = true }", nv, v, i, changed)
	g.out()
	g.wl("}")
	g.wl("if !%s {", changed)
	g.in()
	g.wl("%s = %s", v, next)
	g.wl("break")
	g.out()
	g.wl("}")
	g.emitIterationGuard(it, "did not converge")
	g.wl("%s = %s", v, next)
}

// emitIterationGuard emits the runaway-loop check, and only when a bound is
// configured. At a bound of zero the binary carries no counter comparison at
// all.
func (g *gen) emitIterationGuard(it, what string) {
	if dmMaxLoopIterations <= 0 {
		return
	}
	g.helper("dmFail", declFail, "fmt", "os")
	g.wl("if %s >= %d {", it, dmMaxLoopIterations)
	g.in()
	g.wl("dmFail(%s)", goStr(fmt.Sprintf("%s within %d iterations", what, dmMaxLoopIterations)))
	g.out()
	g.wl("}")
}

func (g *gen) emitLoop(n *ir.Node, in string) string {
	kind, _ := n.Meta["kind"].(string)
	body, _ := n.Meta["nodes"].([]*ir.Node)
	if body == nil {
		panic(unsupported(n, "missing loop body metadata"))
	}

	v := g.fresh("v")
	// A loop whose body writes into the state in place takes its own copy of
	// it first — prims.ownLoopState is the interpreter's half of this, and the
	// two have to agree about which programs make the copy. See
	// optimizer/linear.go for what the analysis does and does not prove.
	g.wl("%s := %s", v, g.ownLoopState(n, body, in))

	emitBody := func() error {
		cur, err := try1(func() string { return g.emitSequence(body, v) })
		if err != nil {
			return err
		}
		// A body of pure passthroughs gives back the variable it was handed,
		// and `v = v` is noise in the emitted source — worth skipping now that
		// a loop body of nothing but `Cursed Tool` writes is an ordinary shape
		// rather than the curiosity an all-vows body was.
		if cur != v {
			g.wl("%s = %s", v, cur)
		}
		return nil
	}

	switch kind {
	case "repeat":
		// Measured before the loop opens: the count is a property of the value
		// entering it, not of each lap's value.
		count := g.measuredOperand(n, v, "n", "Times", 0)
		i := g.fresh("i")
		lp := g.loopEnter(n, "Repeat", count)
		g.wl("for %s := int64(0); %s < %s; %s++ {", i, i, count, i)
		g.in()
		g.loopLap(lp, i)
		check(emitBody())
		g.out()
		g.wl("}")
		g.loopExit(lp)
		return v

	case "while":
		lam := g.nodeLambda(n)
		pred, _ := asUnsupported2(n, "predicate: ", func() (string, *ir.Type) {
			return g.compileExpr(lam.Body, exprEnv{lam.Params[0]: {expr: v, typ: n.In}})
		})
		g.helper("dmFail", declFail, "fmt", "os")
		it := g.fresh("it")
		lp := g.loopEnter(n, "While", "0")
		mCur, mTarget := g.whileMeasure(lam, v, n.In)
		g.wl("for %s := 0; ; %s++ {", it, it)
		g.in()
		g.whileLap(lp, it, mCur, mTarget)
		g.wl("if !%s {", pred)
		g.in()
		g.wl("break")
		g.out()
		g.wl("}")
		g.emitIterationGuard(it, "loop exceeded")
		check(emitBody())
		g.out()
		g.wl("}")
		g.loopExit(lp)
		return v

	case "fixedpoint":
		g.helper("dmFail", declFail, "fmt", "os")
		it := g.fresh("it")
		lp := g.loopEnter(n, "Fixed Point", "0")
		// The handle closes after the loop however it is left: every way out of
		// this one is a break.
		defer g.loopExit(lp)
		g.wl("for %s := 0; ; %s++ {", it, it)
		g.in()
		g.loopLap(lp, it)
		// Fast path: a body that is a single Map Each over a comparable-scalar
		// list detects convergence *during* the map (the loop already visits
		// every element), avoiding a second full structural-equality pass.
		if len(body) == 1 && body[0].Prim == "Map Each" && comparableScalarElem(body[0].Out) {
			g.emitFixedPointMapLoop(body[0], v, it)
			g.out()
			g.wl("}")
			return v
		}
		// Run the body against v, but keep its result in a fresh name so we
		// can compare old and new before committing.
		cur := g.emitSequence(body, v)
		if cur == v {
			// A body of pure passthroughs (vows/emits) is already converged
			// after one run, exactly like the interpreter's DeepEqual(v, v).
			g.wl("break")
		} else {
			// Mirror the interpreter's order: converged? then iteration
			// guard, then commit the new value and go around again.
			eq := asUnsupported1(n, "convergence test: ", func() string { return g.eqExpr(cur, v, n.In) })
			g.wl("if %s {", eq)
			g.in()
			g.wl("%s = %s", v, cur)
			g.wl("break")
			g.out()
			g.wl("}")
			g.emitIterationGuard(it, "did not converge")
			g.wl("%s = %s", v, cur)
		}
		g.out()
		g.wl("}")
		return v

	case "for":
		// `For x in <source>` iterates a channel's list (or an inline
		// range(N)), binding each element as an ambient trailing parameter on
		// every Using: lambda in the body. The loop itself is an ordinary Go
		// range; the binding is what needs care, and lives in g.ambient.
		elemT, _ := n.Meta["elem"].(*ir.Type)
		if elemT == nil {
			panic(unsupported(n, "For loop is missing its element type"))
		}
		x := g.fresh("x")
		isRange, _ := n.Meta["isRange"].(bool)
		var lp, lapVar string
		if isRange {
			count, _ := n.Meta["rangeN"].(int64)
			lp = g.loopEnter(n, "For", fmt.Sprint(count))
			lapVar = x
			g.wl("for %s := int64(0); %s < %d; %s++ {", x, x, count, x)
		} else {
			name, _ := n.Meta["channel"].(string)
			cv, ok := g.chans[name]
			if !ok {
				panic(unsupported(n, "For source channel %q has no value", name))
			}
			lp = g.loopEnter(n, "For", "len("+cv.v+")")
			idx := "_"
			if lp != "" {
				idx = g.fresh("i")
				lapVar = idx
			}
			g.wl("for %s, %s := range %s {", idx, x, cv.v)
		}
		g.in()
		g.loopLap(lp, lapVar)
		if !isRange {
			// The C-style range form's own condition and increment already
			// read x; the channel form's range-declared x has no such use,
			// and a body that never reaches for it would otherwise fail to
			// compile over "declared and not used" — a lambda may ignore the
			// element it was handed.
			g.wl("_ = %s", x)
		}
		// Push before emitting the body so the body's lambdas can see it, and
		// pop after — nested For loops stack outermost-first, exactly like the
		// interpreter's ambient stack.
		g.ambient = append(g.ambient, ambientVar{v: x, typ: elemT})
		err := emitBody()
		g.ambient = g.ambient[:len(g.ambient)-1]
		g.ambientNames = nil
		if err != nil {
			panic(fail(err))
		}
		g.out()
		g.wl("}")
		g.loopExit(lp)
		return v

	case "foreach":
		// `For Each x In` (Using: (w) -> list) reads the source fresh from the
		// *current* value every time the loop itself runs — unlike "for",
		// whose source is fixed before the loop starts — so, unlike "for",
		// there is no channel/range split: it is always a lambda, evaluated
		// here, once, against v. Go's own range gives the element and its
		// index together, which is exactly the two ambients the interpreter
		// pushes for this kind (prims/control.go's resolveForEachLoop).
		elemT, _ := n.Meta["elem"].(*ir.Type)
		if elemT == nil {
			panic(unsupported(n, "For Each loop is missing its element type"))
		}
		lam := g.nodeLambda(n)
		listExpr, _ := asUnsupported2(n, "Using: ", func() (string, *ir.Type) {
			return g.compileExpr(lam.Body, exprEnv{lam.Params[0]: {expr: v, typ: n.In}})
		})
		x, idx, idx64 := g.fresh("x"), g.fresh("i"), g.fresh("i64")
		var lp string
		if g.progress {
			// The list is read once, here, so its length is the lap count.
			src := g.fresh("src")
			g.wl("%s := %s", src, listExpr)
			listExpr = src
			lp = g.loopEnter(n, "For Each", "len("+src+")")
		}
		g.wl("for %s, %s := range %s {", idx, x, listExpr)
		g.in()
		g.loopLap(lp, idx)
		// range's own index is Go's int; every Int in emitted Go is int64.
		g.wl("%s := int64(%s)", idx64, idx)
		// A body may ignore either ambient — the element, the index, or
		// both — and each is its own declared Go variable rather than
		// something the range clause's own condition reads, unlike the
		// C-style range(N) form of plain "for" above.
		g.wl("_ = %s", x)
		g.wl("_ = %s", idx64)
		g.ambient = append(g.ambient, ambientVar{v: x, typ: elemT}, ambientVar{v: idx64, typ: ir.Int()})
		err := emitBody()
		g.ambient = g.ambient[:len(g.ambient)-2]
		g.ambientNames = nil
		if err != nil {
			panic(fail(err))
		}
		g.out()
		g.wl("}")
		g.loopExit(lp)
		return v

	default:
		panic(unsupported(n, "loop kind %q", kind))
	}
}

// ownLoopState is the expression a loop seeds its state from: the value it was
// handed, or a copy of it when the optimizer marked an update in the body as
// in-place.
//
// The copy reaches exactly the fields the optimizer says a marked update writes
// through, which is the promise ownableLoopState makes on the analysis side.
//
// Exactly those, and no more. Copying the whole state instead is correct and was
// badly wrong in cost: day 6 of the AoC suite writes a sixteen-element list in an
// inner loop and carries a map beside it that grows to twelve thousand entries,
// so owning the state wholesale cloned that map once per lap of the *outer*
// loop — reintroducing one level up the quadratic this pass exists to remove,
// and making the program 1.8x slower than before the pass could see it at all.
func (g *gen) ownLoopState(n *ir.Node, body []*ir.Node, in string) string {
	if len(body) == 0 || n.In == nil {
		return in
	}
	// Any stage may carry the marks: the pass looks at every body stage that
	// threads the state, not only the first.
	if !prims.AnyStageInPlace(body) {
		return in
	}
	owned, err := try1(func() string { return g.ownValueExpr(in, n.In, "", ownedFields(n)) })
	if err != nil {
		return in
	}
	return owned
}

// ownedFields reads the paths the optimizer recorded for this loop. A node
// without them predates the record or came from a caller that does not set it,
// and owning everything is the reading that is never wrong.
func ownedFields(n *ir.Node) map[string]bool { return ir.OwnedFieldSet(n.Meta) }

// fieldPath extends a projection path with one tuple index.
func fieldPath(path string, i int) string {
	if path == "" {
		return itoa(i)
	}
	return path + "." + itoa(i)
}

// ownValueExpr is the Go expression copying the storage inside a value that a
// marked update reaches, leaving the rest of it shared.
func (g *gen) ownValueExpr(expr string, t *ir.Type, path string, owned map[string]bool) string {
	if !ir.NeedsOwn(path, owned) {
		return expr
	}
	switch t.Kind {
	case ir.KList:
		elemGo := g.goType(t.Elem)
		return "append([]" + elemGo + "(nil), " + expr + "...)"
	case ir.KTuple:
		tupGo := g.goType(t)
		out := tupGo + "{"
		// Elems, not Fields: Fields is the record's and is empty for a tuple,
		// which emits `Tup1{}` — a zero value, and a program that fails with
		// "index 0 out of range (length 0)" on its first lap.
		for i, ft := range t.Elems {
			field := "(" + expr + ").f" + itoa(i)
			copied := field
			if ft != nil && ownableField(ft) {
				copied = g.ownValueExpr(field, ft, fieldPath(path, i), owned)
			}
			if i > 0 {
				out += ", "
			}
			out += copied
		}
		return out + "}"

	// The rest of the collections a mark can be rooted at through a tuple
	// field. optimizer.projectedCollection lets an update write into any of
	// these when it sits in loop state, so each one has to get storage of its
	// own here — a Map copied by reference into the state tuple would have the
	// loop writing through to whatever the caller still holds. Every clone is
	// one already declared for the functional path.
	case ir.KMap:
		g.chelper(t.Key, "dmMap", declMap)
		return g.chelper(t.Key, "dmMapClone", declMapClone) + "(" + expr + ")"
	case ir.KSet:
		g.chelper(t.Elem, "dmSet", declSet)
		return g.chelper(t.Elem, "dmSetClone", declSetClone) + "(" + expr + ")"
	case ir.KGrid:
		g.helper("dmGrid", declGrid)
		g.helper("dmGridClone", declGridClone)
		return "dmGridClone(" + expr + ")"
	case ir.KSparse:
		g.helper("dmSparse", declSparse, "slices")
		g.helper("dmSparseClone", declSparseClone)
		return "dmSparseClone(" + expr + ")"
	case ir.KGraph:
		// dmGraph carries its own clone method — the one the functional
		// addnode/addedge call before mutating — so there is no free function
		// to declare here.
		g.chelper(t.Elem, "dmGraph", declGraph)
		return "(" + expr + ").clone()"
	}
	return expr
}

// ownableField reports whether a state field holds storage ownValueExpr can
// copy. It mirrors optimizer.ownableLoopState's field test: what the analysis
// allows a mark to reach, the clone on entry has to be able to own. Whether it
// *does* is ir.NeedsOwn's question.
func ownableField(t *ir.Type) bool {
	switch t.Kind {
	case ir.KList, ir.KTuple, ir.KMap, ir.KSet, ir.KGrid, ir.KSparse, ir.KGraph:
		return true
	}
	return false
}
