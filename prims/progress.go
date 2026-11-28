package prims

import (
	"domain/ast"
	"domain/eval"
	"domain/ir"
	"domain/token"
)

// Progress for a `While`: reading how far its condition is from false.
//
// A Repeat or a For knows how many laps it will run. A While does not — but
// most long ones are written as a number moving toward a bound,
// `length(x) < 50000001` or `steps > 0`, and that comparison says how far the
// loop has to go as plainly as a lap count would. whileMeasure turns such a
// condition into an ir.Measure: the side that moves, and the side it is
// moving toward, evaluated against the loop's current value whenever the
// progress display asks for a reading.
//
// Only a condition that is *exactly* one comparison qualifies. One joined by
// `and` or `or` has no single number to follow, and guessing which half ends
// the loop would draw a bar that lies; those loops show their lap count.

// WhileProgressSides splits a While condition into the side that moves and
// the bound it moves toward, each as a lambda over the condition's own
// parameters. ok is false when the condition is not a single comparison, or
// when evaluating it again would write (`:=`) and so change what the program
// does. Both backends use it, so they agree about which loops get a bar.
func WhileProgressSides(lam *ast.Lambda) (moving, bound *ast.Lambda, ok bool) {
	if lam == nil || ast.HasUpdate(lam.Body) {
		return nil, nil, false
	}
	// A destructuring parameter wraps the body in the lets that bind its
	// fields; the comparison is underneath them, and each side needs them.
	var lets []*ast.LetExpr
	body := lam.Body
	for {
		le, isLet := body.(*ast.LetExpr)
		if !isLet {
			break
		}
		lets = append(lets, le)
		body = le.Body
	}
	cmp, isCmp := body.(*ast.BinaryExpr)
	if !isCmp {
		return nil, nil, false
	}
	switch cmp.Op {
	case token.LT, token.LE, token.GT, token.GE:
	default:
		return nil, nil, false
	}
	mv, bd := cmp.Left, cmp.Right
	if isNumLit(mv) && !isNumLit(bd) {
		// `50000001 > length(x)`: the literal is the bound wherever it is
		// written.
		mv, bd = bd, mv
	}
	side := func(e ast.Expr) *ast.Lambda {
		for i := len(lets) - 1; i >= 0; i-- {
			le := *lets[i]
			le.Body = e
			e = &le
		}
		return &ast.Lambda{Params: lam.Params, Body: e, Pos: lam.Pos, Patterns: lam.Patterns}
	}
	return side(mv), side(bd), true
}

// whileMeasure returns the measure for lam's condition, or nil when it is not
// a single numeric comparison that can safely be evaluated again.
func whileMeasure(lam *ast.Lambda, t *ir.Type) ir.Measure {
	curLam, boundLam, ok := WhileProgressSides(lam)
	if !ok || !numeric(curLam, t) || !numeric(boundLam, t) {
		return nil
	}
	types := []*ir.Type{t}
	return func(v ir.Value) (float64, float64, bool) {
		cur, ok := measureSide(curLam, types, v)
		if !ok {
			return 0, 0, false
		}
		target, ok := measureSide(boundLam, types, v)
		if !ok {
			return 0, 0, false
		}
		return cur, target, true
	}
}

func isNumLit(e ast.Expr) bool {
	switch e.(type) {
	case *ast.IntLit, *ast.FloatLit:
		return true
	}
	return false
}

// numeric reports whether lam types as an Int or a Float over t.
func numeric(lam *ast.Lambda, t *ir.Type) bool {
	rt, err := lambdaType(lam, t)
	if err != nil || rt == nil {
		return false
	}
	return rt.Equal(ir.Int()) || rt.Equal(ir.Float())
}

// measureSide evaluates one side of the comparison. A failure is not the
// program's failure — the loop's own condition is what decides whether the run
// goes on — so it only means there is no reading this time.
//
// It is invisible to anything watching the run's lambda applications. The
// editor records every application for its stepper, and a measurement is not
// something the program did: recorded, it would appear as a step the program
// never took.
func measureSide(lam *ast.Lambda, types []*ir.Type, v ir.Value) (float64, bool) {
	defer eval.WatchApplications(nil)()
	r, err := evalLambda(lam, types, v)
	if err != nil {
		return 0, false
	}
	switch x := r.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// listLen is the length of a list-shaped value, for a loop over one that
// knows its total before it starts; 0 when it is not a list.
func listLen(v ir.Value) int64 {
	xs, err := ir.AsList(v)
	if err != nil {
		return 0
	}
	return int64(len(xs))
}
