package codegen

import (
	"fmt"

	"domain/ast"
	"domain/ir"
)

// A Lineage compiles to one struct, interned by its name like any record by
// its shape. Its `Order By:` key is a top-level function (dmLin_Point_order),
// and every ordering of its values compares keys: ir.Compare's order exactly.

// lineageOrder emits t's Order By key once and returns the function's name.
func (g *gen) lineageOrder(t *ir.Type) string {
	return g.expansionFunc(t.Lin.Order.(*ast.ExpansionDef))
}

// lineageSortFn interns a stable sort of a list of an ordered Lineage that
// computes each element's key once, not once per comparison.
func (g *gen) lineageSortFn(t *ir.Type, desc bool) string {
	return g.listFn(fmt.Sprintf("linsort:%s:%v", t.Lin.Name, desc), "Sort", func(name string) (string, error) {
		return try1(func() string {
			key, elem := g.lineageOrder(t), g.goType(t)
			pair := "struct{ k " + g.goType(t.Lin.Key) + "; v " + elem + " }"
			a, b := "a.k", "b.k"
			if desc {
				a, b = b, a
			}
			g.imp("slices")
			return fmt.Sprintf(`func %[1]s(xs []%[2]s) []%[2]s {
	ps := make([]%[3]s, len(xs))
	for i, x := range xs {
		ps[i].k, ps[i].v = %[4]s(x), x
	}
	slices.SortStableFunc(ps, func(a, b %[3]s) int { return %[5]s })
	out := make([]%[2]s, len(ps))
	for i := range ps {
		out[i] = ps[i].v
	}
	return out
}`, name, elem, pair, key, g.cmpExpr(a, b, t.Lin.Key))
		})
	})
}
