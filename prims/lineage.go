package prims

import (
	"fmt"
	"slices"
	"strings"

	"domain/ast"
	"domain/ir"
	"domain/token"
	"domain/typecheck"
)

// Lineages (ast.LineageDef): named record types.
//
// A Lineage is lowered once per program, before expansion headers (which may
// name it) and before any statement: every name is registered first so Traits
// can name each other's Lineages, then the Traits' types, then defaults and
// the Order By key, which are linked and typed like a parameterless body.
// Neither sees a global or a stage binding: a default is spliced into each
// `Point{…}` that leaves its Trait out, and the key runs inside comparisons.

func (r *resolver) resolveLineages(defs []*ast.LineageDef, exps []*ast.ExpansionDef) error {
	for _, d := range defs {
		if !isLineageName(d.Name) {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf(
				"Lineage %q: the name is a type, so it is one word of letters and digits starting with a capital, like Point", d.Name)}
		}
		if _, ok := scalarTypes[d.Name]; ok || genericArity[d.Name] > 0 {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("%q is already a built-in type, so it cannot also be a Lineage", d.Name)}
		}
		// A Lineage name is only ever read as a type, after `Incarnate:` or
		// before `{`, so it may share a word with a builtin (Point, point) or a
		// primitive; it may not share one with anything else a user declares.
		if _, _, ok := ast.KeywordPrefix([]string{d.Name}); ok {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("%q is a themed keyword, so it cannot also be a Lineage", d.Name)}
		}
		if r.shikigamis[d.Name] != nil || slices.ContainsFunc(exps, func(e *ast.ExpansionDef) bool { return e.Name == d.Name }) {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("%q already names a Shikigami or Domain Expansion, so it cannot also be a Lineage", d.Name)}
		}
		if prev := r.lineages[d.Name]; prev != nil {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("Lineage %q is declared twice (first at %s)", d.Name, prev.Pos)}
		}
		if pos, ok := r.laterGlobals[d.Name]; ok {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("%q is already a global (declared at %s), so it cannot also be a Lineage", d.Name, pos)}
		}
		if r.lineages == nil {
			r.lineages = map[string]*ast.LineageDef{}
		}
		r.lineages[d.Name] = d
		lin := &ir.Lineage{Name: d.Name, Def: d}
		d.T = &ir.Type{Kind: ir.KRecord, Lin: lin}
	}
	for _, d := range defs {
		lin := d.T.Lin
		for _, t := range d.Traits {
			ft, err := r.lowerTypeExpr(t.Type, t.Pos)
			if err != nil {
				return err
			}
			d.T.Fields = append(d.T.Fields, ir.Field{Name: t.Name, Type: ft})
			lin.Fields = append(lin.Fields, t.Name)
		}
		lin.Fields = slices.Clip(lin.Fields)
	}
	for _, d := range defs {
		if path := lineageCycle(d.T, d.T, nil); path != nil {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf(
				"Lineage %s contains itself (%s), so every %s would need another inside it and none could be made; hold it in a List, Set or Map, which can start empty, like `Trait kids: List<%s>`",
				d.Name, strings.Join(path, " → "), d.Name, d.Name)}
		}
	}
	r.linDefs = defs
	return nil
}

// linkLineages links every default and Order By key, once expansion headers
// are known so a key may call one.
func (r *resolver) linkLineages() error {
	for _, d := range r.linDefs {
		if err := r.linkLineage(d); err != nil {
			return err
		}
	}
	return nil
}

// checkLineageKeys runs after expansions are classified: only then is it
// known whether a key reaches randomness or a global through a call.
func (r *resolver) checkLineageKeys() error {
	for _, d := range r.linDefs {
		if f := d.OrderFn; f != nil && ast.HasNondeterminism(f.Linked) {
			return &ResolveError{Pos: f.Pos, Msg: fmt.Sprintf("%s's Order By must give the same key every time, so it cannot draw randomness or use a global that changes", d.Name)}
		}
	}
	return nil
}

// linkLineage links and types a Lineage's defaults and its Order By key.
func (r *resolver) linkLineage(d *ast.LineageDef) error {
	defer within(d.T.Lin)()
	saved := r.locals
	r.locals = nil
	defer func() { r.locals = saved }()
	for i, t := range d.Traits {
		if t.Default == nil {
			t.Linked = emptyOf(d.T.Fields[i].Type, t.Pos)
			continue
		}
		e, err := r.rewriteExpr(t.Default, nil)
		if err != nil {
			return err
		}
		got, err := typecheck.ExprType(e, nil)
		if err != nil {
			return &ResolveError{Pos: t.Pos, Msg: fmt.Sprintf("the default of Trait %s.%s: %s (a default sees no names, only literals and functions)", d.Name, t.Name, err)}
		}
		if want := d.T.Fields[i].Type; !got.Equal(want) {
			return &ResolveError{Pos: t.Pos, Msg: fmt.Sprintf("Trait %s.%s is %s, but its default is %s", d.Name, t.Name, want, got)}
		}
		if ast.HasNondeterminism(e) {
			return &ResolveError{Pos: t.Pos, Msg: fmt.Sprintf("the default of Trait %s.%s draws randomness; give the value in each %s{…} instead", d.Name, t.Name, d.Name)}
		}
		t.Linked = e
	}
	if d.Order == nil {
		return nil
	}
	lam := d.Order
	if len(lam.Params) != 1 {
		return &ResolveError{Pos: lam.Pos, Msg: fmt.Sprintf("Order By takes one %s and returns its key, like (p) -> tuple(p.r, p.c); this lambda takes %d", d.Name, len(lam.Params))}
	}
	f := &ast.ExpansionDef{Name: d.Name + ".order", Params: []ast.Param{{Name: lam.Params[0], Pos: lam.Pos}}, Body: lam.Body, Pos: lam.Pos,
		In: []*ir.Type{d.T}, Types: map[string]*ir.Type{lam.Params[0]: d.T}}
	if err := r.linkExpansion(f); err != nil {
		return err
	}
	key, err := typecheck.ExprType(f.Linked, f.Types)
	if err != nil {
		return &ResolveError{Pos: lam.Pos, Msg: fmt.Sprintf("in %s's Order By: %s", d.Name, err)}
	}
	if !ir.Ordered(key) || key.Kind == ir.KRecord {
		return &ResolveError{Pos: lam.Pos, Msg: fmt.Sprintf(
			"%s's Order By gives %s, which has no order; give an Int, Float, Text or a tuple of them, like tuple(p.r, p.c)", d.Name, key)}
	}
	if ast.HasUpdate(f.Linked) {
		return &ResolveError{Pos: lam.Pos, Msg: fmt.Sprintf("%s's Order By must give the same key every time, so it cannot write anything", d.Name)}
	}
	f.Out = key
	d.OrderFn = f
	d.T.Lin.Order, d.T.Lin.Key = f, key
	return nil
}

// lineageCycle is the path by which t reaches the Lineage of root without
// passing through a List, Set or Map, or nil. Those three can be empty (and a
// Trait of one starts empty), so a cycle through one ends; a Trait, a tuple
// slot, a Grid, Sparse or Graph cannot be made without a value to hold.
func lineageCycle(t, root *ir.Type, path []string) []string {
	if t == nil {
		return nil
	}
	if t.Lin != nil {
		if len(path) > 0 && t.Lin == root.Lin {
			return append(path, t.Lin.Name)
		}
		if slices.Contains(path, t.Lin.Name) {
			return nil
		}
		path = append(path, t.Lin.Name)
	}
	switch t.Kind {
	case ir.KList, ir.KSet, ir.KMap:
		return nil
	case ir.KGrid, ir.KSparse, ir.KGraph:
		return lineageCycle(t.Elem, root, path)
	}
	for _, f := range t.Fields {
		if p := lineageCycle(f.Type, root, path); p != nil {
			return p
		}
	}
	for _, e := range t.Elems {
		if p := lineageCycle(e, root, path); p != nil {
			return p
		}
	}
	return nil
}

// emptyOf is the default of a List, Set or Map Trait that names none: the
// empty one, built from Witnesses so that a Lineage holding itself (kids:
// List<Tree>) can start somewhere. Nil for any other type.
func emptyOf(t *ir.Type, at token.Position) ast.Expr {
	w := func(t *ir.Type) ast.Expr { return &ast.Witness{T: t, Pos: at} }
	call := func(fn string, args ...ast.Expr) ast.Expr {
		return &ast.CallExpr{Fn: &ast.Ident{Name: fn, Pos: at}, Args: args, Pos: at}
	}
	switch t.Kind {
	case ir.KList:
		return call("emptylist", w(t.Elem))
	case ir.KSet:
		return call("emptyset", w(t.Elem))
	case ir.KMap:
		return call("emptymap", w(t.Key), w(t.Elem))
	}
	return nil
}

// incarnation is rewriteExpr's step for `Point{…}`: the record call it stands
// for, every Trait given — the ones left out take their defaults, after the
// written ones so the written ones still run in the order they were written.
func (r *resolver) incarnation(x *ast.CallExpr, args []ast.Expr, name *ast.Ident) (ast.Expr, error) {
	d := r.lineages[name.Name]
	if d == nil {
		return nil, &ResolveError{Pos: x.Pos, Msg: fmt.Sprintf(
			"%s{…} makes an Incarnation of a Lineage, but no Lineage %q is declared (write `Lineage %q:` with its Traits)", name.Name, name.Name, name.Name)}
	}
	given := make(map[string]bool, len(d.Traits))
	for i := 0; i < len(args); i += 2 {
		f := args[i].(*ast.StringLit).Value
		t := d.Trait(f)
		if t == nil {
			return nil, &ResolveError{Pos: x.Pos, Msg: fmt.Sprintf("Lineage %s has no Trait %q (its Traits are %s)", d.Name, f, strings.Join(d.T.Lin.Fields, ", "))}
		}
		if err := curtain(d, t.Private, f, x.Pos); err != nil {
			return nil, err
		}
		given[f] = true
	}
	out := slices.Grow(slices.Clone(args), 2*(len(d.Traits)-len(given)))
	for _, t := range d.Traits {
		if given[t.Name] {
			continue
		}
		if t.Linked == nil {
			return nil, &ResolveError{Pos: x.Pos, Msg: fmt.Sprintf("%s{…} needs %s: the Trait has no default", d.Name, t.Name)}
		}
		out = append(out, &ast.StringLit{Value: t.Name, Pos: x.Pos}, t.Linked)
	}
	c := *x
	c.Fn, c.Args, c.Lineage = &ast.Ident{Name: "record", Pos: name.Pos}, out, d.T
	return &c, nil
}

// isLineageName: a capital, then letters and digits. No underscore, so the
// compiled names built from it (dmLin_Point_order) cannot collide.
func isLineageName(s string) bool {
	for i, c := range s {
		if !(c >= 'A' && c <= 'Z' || i > 0 && (c >= 'a' && c <= 'z' || c >= '0' && c <= '9')) {
			return false
		}
	}
	return s != ""
}

// resolveIncarnate lowers `Incarnate: Point` (and `Using: lambda`, which
// maps first) to the stages that make each value a Point: nothing when it is
// one already, a Map Each or Apply of `Point{f: v.f …}` when it is a record
// of some of Point's Traits, the rest taking their defaults.
func (r *resolver) resolveIncarnate(stmt *ast.Statement, cur *ir.Type, sc scope) ([]*ir.Node, *ir.Type, error) {
	var d *ast.LineageDef
	if stmt.Op != nil {
		d = r.lineages[stmt.Op.Raw]
	}
	if d == nil {
		return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: "Incarnate: names the Lineage to make, like `Incarnate: Point`, and no Lineage by that name is declared"}
	}
	if len(stmt.Block) > 0 {
		return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: "Incarnate: takes a Using: lambda, not a sub-pipeline"}
	}
	list := cur != nil && cur.Kind == ir.KList
	stage := func(lam *ast.Lambda) *ast.Statement {
		op, kw := "Apply", "Cursed Technique"
		if list {
			op = "Map Each"
		}
		return &ast.Statement{Keyword: kw, Pos: stmt.Pos, Op: &ast.Operation{Words: strings.Fields(op), Raw: op, Pos: stmt.Pos},
			Args: []*ast.Arg{{Name: "Using", Value: ast.LambdaArg{Lambda: lam}, Pos: stmt.Pos}}}
	}
	var nodes []*ir.Node
	for _, a := range stmt.Args {
		la, ok := a.Value.(ast.LambdaArg)
		if a.Name != "Using" || !ok {
			return nil, nil, &ResolveError{Pos: a.Pos, Msg: fmt.Sprintf("Incarnate: %s takes only Using: (v) -> …, got %s:", d.Name, a.Name)}
		}
		a.Used = true
		ns, out, err := r.resolveStatementBody(stage(la.Lambda), cur, sc)
		if err != nil {
			return nil, nil, err
		}
		nodes, cur = ns, out
		list = cur != nil && cur.Kind == ir.KList
	}
	t := cur
	if list {
		t = cur.Elem
	}
	if t.Equal(d.T) {
		return nodes, cur, nil
	}
	if t == nil || t.Kind != ir.KRecord || t.Lin != nil {
		return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: fmt.Sprintf(
			"Incarnate: %s makes a %s from a record of its Traits (or from what Using: gives), but the value here is %s", d.Name, d.Name, cur)}
	}
	v := &ast.Ident{Name: "$v", Pos: stmt.Pos}
	args := make([]ast.Expr, 0, 2*len(t.Fields))
	for _, f := range t.Fields {
		tr := d.Trait(f.Name)
		if tr == nil {
			return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: fmt.Sprintf(
				"Incarnate: %s has no Trait %q for the record's field (its Traits are %s); drop the field with Using:", d.Name, f.Name, strings.Join(d.T.Lin.Fields, ", "))}
		}
		args = append(args, &ast.StringLit{Value: f.Name, Pos: stmt.Pos}, &ast.FieldAccess{Target: v, Field: f.Name, Pos: stmt.Pos})
	}
	params := []string{"$v"}
	for i := range ambientDepth() {
		params = append(params, fmt.Sprintf("$a%d", i))
	}
	body := &ast.CallExpr{Fn: &ast.Ident{Name: d.Name, Pos: stmt.Pos}, Args: args, Braced: true, Pos: stmt.Pos}
	ns, out, err := r.resolveStatementBody(stage(&ast.Lambda{Params: params, Body: body, Pos: stmt.Pos}), cur, sc)
	if err != nil {
		return nil, nil, err
	}
	return append(nodes, ns...), out, nil
}
