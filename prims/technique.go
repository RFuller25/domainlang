package prims

import (
	"fmt"

	"domain/ast"
	"domain/ir"
	"domain/token"
	"domain/typecheck"
)

// Techniques, Heirlooms and the Curtain: the members a Lineage carries
// besides its Traits.
//
// A Technique is a Domain Expansion named "Point.step"; an Innate one takes
// the implicit `self` first. `Point.parse(…)` is bound here, since the
// Lineage is named; `p.step(…)` needs p's type, so typecheck binds it
// (typecheck.methodType). An Heirloom is the global "Point.made", declared
// before the first statement. The Curtain is checked where the member is
// used: here for what is named through the Lineage, in typecheck for what is
// reached through a value.

// heirloomStmts declares every Heirloom as a `Cursed Object` line, run before
// the program's first statement.
func heirloomStmts(lins []*ast.LineageDef) []*ast.Statement {
	var out []*ast.Statement
	for _, d := range lins {
		if len(d.Heirlooms) == 0 {
			continue
		}
		st := &ast.Statement{Keyword: "Cursed Object", Pos: d.Heirlooms[0].Pos}
		for _, h := range d.Heirlooms {
			st.Decls = append(st.Decls, &ast.Binding{Name: d.Name + "." + h.Name, Value: h.Value, Pos: h.Pos})
		}
		out = append(out, st)
	}
	return out
}

// within makes lin the Lineage whose own code is being lowered, until the
// returned func restores the one before.
func within(lin *ir.Lineage) func() {
	f := typecheck.Front
	if f == nil {
		return func() {}
	}
	prev := f.Inside
	f.Inside = lin
	return func() { f.Inside = prev }
}

// lineageOf is the Lineage e names: a bare Lineage name nothing nearer
// shadows, as in `Point.made` or `Point.parse(…)`.
func (r *resolver) lineageOf(e ast.Expr, shadowed map[string]bool) *ast.LineageDef {
	id, ok := e.(*ast.Ident)
	if !ok || shadowed[id.Name] || r.lineages[id.Name] == nil || r.lookupLocal(id.Name) != nil {
		return nil
	}
	return r.lineages[id.Name]
}

// curtain refuses a member under d's Curtain outside d's own code.
func curtain(d *ast.LineageDef, private bool, member string, at token.Position) error {
	if !private || typecheck.Front != nil && typecheck.Front.Inside == d.T.Lin {
		return nil
	}
	return &ResolveError{Pos: at, Msg: fmt.Sprintf("%s.%s is behind %s's Curtain, so only %s's own Techniques can use it", d.Name, member, d.Name, d.Name)}
}

// heirloom checks a use of the Heirloom lin.name, d being the Lineage lin
// names (nil when it names none).
func (r *resolver) heirloom(d *ast.LineageDef, lin, name string, at token.Position) (*ast.HeirloomDef, error) {
	if d == nil {
		return nil, &ResolveError{Pos: at, Msg: fmt.Sprintf("%s.%s names an Heirloom, but no Lineage %q is declared", lin, name, lin)}
	}
	h := d.Heirloom(name)
	switch {
	case h != nil:
		return h, curtain(d, h.Private, name, at)
	case d.Technique(name) != nil:
		return nil, &ResolveError{Pos: at, Msg: fmt.Sprintf("%s.%s is a Technique, so it is called: %s.%s(…)", lin, name, lin, name)}
	case d.Trait(name) != nil:
		return nil, &ResolveError{Pos: at, Msg: fmt.Sprintf("%s is a Trait, so each %s has its own: read it from one, like p.%s", name, lin, name)}
	}
	return nil, &ResolveError{Pos: at, Msg: fmt.Sprintf("Lineage %s has no Heirloom %q", lin, name)}
}

// heirloomRead is rewriteExpr's step for `Point.made`: a read of its global.
func (r *resolver) heirloomRead(d *ast.LineageDef, x *ast.FieldAccess, shadowed map[string]bool) (ast.Expr, error) {
	if _, err := r.heirloom(d, d.Name, x.Field, x.Pos); err != nil {
		return nil, err
	}
	return r.rewriteExpr(&ast.Ident{Name: d.Name + "." + x.Field, Pos: x.Pos}, shadowed)
}

// techniqueCall is rewriteExpr's step for `Point.parse(…)`, bound here, and
// for `p.step(…)`, whose receiver is rewritten into a fresh node typecheck
// binds once it knows p's Lineage.
func (r *resolver) techniqueCall(x *ast.CallExpr, fa *ast.FieldAccess, args []ast.Expr, shadowed map[string]bool) (ast.Expr, error) {
	c := *x
	if d := r.lineageOf(fa.Target, shadowed); d != nil {
		t := d.Technique(fa.Field)
		switch {
		case t == nil:
			return nil, &ResolveError{Pos: x.Pos, Msg: fmt.Sprintf("Lineage %s has no Hereditary Technique %q", d.Name, fa.Field)}
		case t.Innate():
			return nil, &ResolveError{Pos: x.Pos, Msg: fmt.Sprintf(
				"%s is an Innate Technique, so it is called on a %s, like p.%s(…); a Hereditary Technique is called on the Lineage", t.Name, d.Name, fa.Field)}
		}
		if err := curtain(d, t.Private, fa.Field, x.Pos); err != nil {
			return nil, err
		}
		c.Fn = &ast.Ident{Name: t.Name, Pos: fa.Pos}
		return r.linkExpansionCall(&c, args, t)
	}
	tgt, err := r.rewriteExpr(fa.Target, shadowed)
	if err != nil {
		return nil, err
	}
	c.Fn, c.Args = &ast.FieldAccess{Target: tgt, Field: fa.Field, Pos: fa.Pos}, args
	return &c, nil
}
