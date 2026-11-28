package codegen

import (
	"domain/ast"
	"domain/ir"
	"domain/prims"
)

// Emitting the progress bar's calls into a loop (see progressruntime.go).
//
// Each helper emits nothing when the build did not ask for a bar, so a loop
// emitter can call them unconditionally and a build without Options.Progress
// is byte-for-byte what it was before the bar existed.

// loopEnter opens a loop's progress handle and returns its name, or "" when
// the build has no bar. total is a Go expression for the number of laps, or
// "0" when that is not known up front. It also declares the handle's
// next-look counter, lpName+"n" (see dmLoop.next).
func (g *gen) loopEnter(n *ir.Node, kind, total string) string {
	if !g.progress {
		return ""
	}
	g.helper(progressDeclName, declProgress, progressImports...)
	lp := g.fresh("lp")
	g.wl("%s := dmLoopEnter(%s, %d, int64(%s))", lp, goStr(kind), n.Pos.Line, total)
	g.wl("%sn := int64(0)", lp)
	return lp
}

// loopLap reports a lap. On almost every lap it is one comparison of two
// locals; only at the lap the handle asked to be told about does it reach the
// handle at all.
func (g *gen) loopLap(lp, laps string) {
	if lp == "" {
		return
	}
	g.wl("if int64(%s) >= %sn {", laps, lp)
	g.in()
	g.wl("%sn = %s.next(int64(%s))", lp, lp, laps)
	g.out()
	g.wl("}")
}

// loopExit closes the handle once the loop is done.
func (g *gen) loopExit(lp string) {
	if lp == "" {
		return
	}
	g.wl("%s.exit()", lp)
}

// whileMeasure compiles the two sides of a While condition (prims.
// WhileProgressSides) against the loop variable v, for the lap report. It
// returns "" for either when the condition has no number to follow, or a side
// does not compile to one — the loop then reports its lap count alone.
func (g *gen) whileMeasure(lam *ast.Lambda, v string, t *ir.Type) (cur, target string) {
	if !g.progress {
		return "", ""
	}
	moving, bound, ok := prims.WhileProgressSides(lam)
	if !ok {
		return "", ""
	}
	side := func(l *ast.Lambda) (code string) {
		defer func() {
			if r := recover(); r != nil {
				if _, isFail := r.(failure); !isFail {
					panic(r)
				}
				code = ""
			}
		}()
		expr, typ := g.compileExpr(l.Body, exprEnv{l.Params[0]: {expr: v, typ: t}})
		if typ == nil || !(typ.Equal(ir.Int()) || typ.Equal(ir.Float())) {
			return ""
		}
		return "float64(" + expr + ")"
	}
	cur, target = side(moving), side(bound)
	if cur == "" || target == "" {
		return "", ""
	}
	return cur, target
}

// whileLap is loopLap for a While that can measure its condition.
func (g *gen) whileLap(lp, laps, cur, target string) {
	if lp == "" {
		return
	}
	if cur == "" {
		g.loopLap(lp, laps)
		return
	}
	// The condition is measured just before the look, so the reading and the
	// lap count it is published with are from the same lap.
	g.wl("if int64(%s) >= %sn {", laps, lp)
	g.in()
	g.wl("if %s.wants() {", lp)
	g.in()
	g.wl("%s.measure(int64(%s), %s, %s)", lp, laps, cur, target)
	g.out()
	g.wl("}")
	g.wl("%sn = %s.next(int64(%s))", lp, lp, laps)
	g.out()
	g.wl("}")
}

// loopCounter declares a lap counter for a loop that has no index of its own
// to report, and returns its name — or "" when the build has no bar, so a
// loop without one carries no counter either.
func (g *gen) loopCounter() string {
	if !g.progress {
		return ""
	}
	c := g.fresh("laps")
	g.wl("%s := int64(0)", c)
	return c
}

// countLap reports a lap of a loop counted by loopCounter, and counts it.
func (g *gen) countLap(lp, counter string) {
	if lp == "" {
		return
	}
	g.loopLap(lp, counter)
	g.wl("%s++", counter)
}
