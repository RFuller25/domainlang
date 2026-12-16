package codegen

import (
	"domain/ast"
	"domain/ir"
)

// emitSwitch lowers a Switch to a nested if/else chain assigning one result
// variable. Nested rather than `else if` because a test may need lines of its
// own before its condition, and those must run only once the earlier tests
// have failed. With no Otherwise the value passes through, which the resolver
// allows only when every arm keeps the type.
func (g *gen) emitSwitch(n *ir.Node, in string) string {
	arms, _ := n.Meta["nodes"].([]*ir.Node)
	out := g.fresh("v")
	g.wl("var %s %s", out, asUnsupported1(n, "", func() string { return g.goType(n.Out) }))
	open, last := 0, in
	for _, arm := range arms {
		body, _ := arm.Meta["nodes"].([]*ir.Node)
		test, _ := arm.Meta["test"].(*ast.Lambda)
		if test == nil {
			last = ""
			g.wl("%s = %s", out, g.emitSequence(body, in))
			break
		}
		g.bindAmbientParams(test)
		pred, _ := asUnsupported2(arm, "Case test: ", func() (string, *ir.Type) {
			return g.compileExpr(test.Body, exprEnv{test.Params[0]: {expr: in, typ: n.In}})
		})
		g.wl("if %s {", pred)
		g.in()
		g.wl("%s = %s", out, g.emitSequence(body, in))
		g.out()
		g.wl("} else {")
		g.in()
		open++
	}
	if last != "" {
		g.wl("%s = %s", out, last)
	}
	for ; open > 0; open-- {
		g.out()
		g.wl("}")
	}
	return out
}
