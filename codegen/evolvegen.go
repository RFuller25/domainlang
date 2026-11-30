package codegen

import (
	"domain/ast"
	"domain/ir"
)

// Emitters for prims/evolve.go. Both mirror the interpreter step for step:
// the same keying, the same jump arithmetic, the same error wording.

func (g *gen) emitFastForward(n *ir.Node, in string) string {
	step := g.nodeLambda(n)
	stateGo := asUnsupported1(n, "", func() string { return g.goType(n.In) })
	keyType, _ := n.Meta["keyType"].(*ir.Type)
	if keyType == nil {
		keyType = n.In
	}
	keyGo := asUnsupported1(n, "", func() string { return g.goType(keyType) })
	times := g.measuredOperand(n, in, "times", "Times", 0)
	v, seen, hist, cur, i, k, nn := g.fresh("v"), g.fresh("seen"), g.fresh("hist"), g.fresh("cur"), g.fresh("i"), g.fresh("k"), g.fresh("n")
	stepBody, _ := asUnsupported2(n, "lambda: ", func() (string, *ir.Type) {
		return g.compileExpr(step.Body, exprEnv{step.Params[0]: {expr: cur, typ: n.In}})
	})
	keyBody := cur
	if key, _ := n.Meta["key"].(*ast.Lambda); key != nil {
		g.bindAmbientParams(key)
		keyBody, _ = asUnsupported2(n, "Key: lambda: ", func() (string, *ir.Type) {
			return g.compileExpr(key.Body, exprEnv{key.Params[0]: {expr: cur, typ: n.In}})
		})
	}
	hashed, hashedGo := asUnsupported2(n, "", func() (string, string) { return g.hashKey(keyType, k, keyGo) })
	g.helper("dmFail", declFail, "fmt", "os")
	g.wl("%s := int64(%s)", nn, times)
	g.wl("var %s %s", v, stateGo)
	g.wl("%s := map[%s]int64{}", seen, hashedGo)
	g.wl("var %s []%s", hist, stateGo)
	g.wl("var %s %s = %s", cur, stateGo, in)
	lp := g.loopEnter(n, "Fast Forward", "0")
	g.wl("for %s := int64(0); ; %s++ {", i, i)
	g.in()
	g.loopLap(lp, i)
	g.wl("if %s == %s {", i, nn)
	g.in()
	g.wl("%s = %s", v, cur)
	g.wl("break")
	g.out()
	g.wl("}")
	g.wl("%s := %s", k, keyBody)
	g.wl("if at, ok := %s[%s]; ok {", seen, hashed)
	g.in()
	g.wl("%s = %s[at+(%s-at)%%(%s-at)]", v, hist, nn, i)
	g.wl("break")
	g.out()
	g.wl("}")
	g.wl("if %s >= %d {", i, maxUnfoldElements)
	g.in()
	g.wl(`dmFail("Fast Forward: no state repeated within %d steps, so step %%d cannot be reached by skipping", %s)`, maxUnfoldElements, nn)
	g.out()
	g.wl("}")
	g.wl("%s[%s] = %s", seen, hashed, i)
	g.wl("%s = append(%s, %s)", hist, hist, cur)
	g.wl("%s = %s", cur, stepBody)
	g.out()
	g.wl("}")
	g.loopExit(lp)
	return v
}

const declCheckedAdd = `func dmCheckedAdd(a, b int64, what string) int64 {
	s := a + b
	if (b > 0 && s < a) || (b < 0 && s > a) {
		dmFail("%s: a count passed the largest Int", what)
	}
	return s
}`

func (g *gen) emitEvolveCounts(n *ir.Node, in string) string {
	step := g.nodeLambda(n)
	elem := n.In.Elem
	elemGo := asUnsupported1(n, "", func() string { return g.goType(elem) })
	times := g.measuredOperand(n, in, "times", "Times", 0)
	x, succ, memo, counts, next, i, j, c, s, ok, h, nn := g.fresh("x"), g.fresh("succ"), g.fresh("memo"),
		g.fresh("counts"), g.fresh("next"), g.fresh("i"), g.fresh("j"), g.fresh("c"), g.fresh("s"), g.fresh("ok"), g.fresh("h"), g.fresh("n")
	body, _ := asUnsupported2(n, "lambda: ", func() (string, *ir.Type) {
		return g.compileExpr(step.Body, exprEnv{step.Params[0]: {expr: x, typ: elem}})
	})
	hashed, hashedGo := asUnsupported2(n, "", func() (string, string) { return g.hashKey(elem, x, elemGo) })
	g.helper("dmFail", declFail, "fmt", "os")
	g.helper("dmCheckedAdd", declCheckedAdd)
	g.chelper(elem, "dmMap", declMap)
	bump := func(m, key, by string) {
		old := g.fresh("old")
		g.wl("%s, _ := %s.get(%s)", old, m, key)
		g.wl(`%s.put(%s, dmCheckedAdd(%s, %s, "Evolve Counts"))`, m, key, old, by)
	}
	g.wl("%s := int64(%s)", nn, times)
	asUnsupported0(n, "", func() { g.wnewMap(counts, elem, elemGo, "int64") })
	g.wl("for _, %s := range %s {", x, in)
	g.in()
	bump(counts, x, "1")
	g.out()
	g.wl("}")
	g.wl("%s := map[%s][]%s{}", memo, hashedGo, elemGo)
	lp := g.loopEnter(n, "Evolve Counts", nn)
	g.wl("for %s := int64(0); %s < %s; %s++ {", i, i, nn, i)
	g.in()
	g.loopLap(lp, i)
	asUnsupported0(n, "", func() { g.wnewMap(next, elem, elemGo, "int64") })
	g.wl("for %s, %s := range %s.keys {", j, x, counts)
	g.in()
	g.wl("%s := %s.vs[%s]", c, counts, j)
	g.wl("%s := %s", h, hashed)
	g.wl("%s, %s := %s[%s]", succ, ok, memo, h)
	g.wl("if !%s {", ok)
	g.in()
	g.wl("%s = %s", succ, body)
	g.wl("%s[%s] = %s", memo, h, succ)
	g.out()
	g.wl("}")
	g.wl("for _, %s := range %s {", s, succ)
	g.in()
	bump(next, s, c)
	g.out()
	g.wl("}")
	g.out()
	g.wl("}")
	g.wl("%s = %s", counts, next)
	g.out()
	g.wl("}")
	g.loopExit(lp)
	return counts
}
