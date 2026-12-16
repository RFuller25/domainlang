package typecheck

import (
	"fmt"

	"domain/ast"
	"domain/ir"
	"domain/token"
)

// Front is set while the resolver lowers a program, nil otherwise. Link links
// a Technique's body when a call to it is first typed (so the body sees the
// globals above that call); Inside is the Lineage whose own code is being
// typed, the only code that may use its Curtain.
var Front *Frontier

type Frontier struct {
	Link   func(d *ast.ExpansionDef, at token.Position) error
	Inside *ir.Lineage
}

// methodType types `v.step(…)`, an Innate Technique of v's Lineage. While the
// resolver runs, the call is bound in place: it becomes the plain expansion
// call `Point.step(v, …)` that both backends run. The resolver hands typecheck
// its own copy of every such node, never the parsed one.
func methodType(x *ast.CallExpr, fa *ast.FieldAccess, env Env) (*ir.Type, error) {
	tt, err := ExprType(fa.Target, env)
	if err != nil {
		return nil, err
	}
	var d *ast.ExpansionDef
	if tt.Lin != nil {
		d = tt.Lin.Def.(*ast.LineageDef).Technique(fa.Field)
	}
	switch {
	case d == nil && tt.Lin != nil:
		return nil, fmt.Errorf("%s: Lineage %s has no Innate Technique %q", x.Pos, tt.Lin.Name, fa.Field)
	case d == nil:
		return nil, fmt.Errorf("%s: .%s(…) calls an Innate Technique, and %s is not a Lineage", x.Pos, fa.Field, tt)
	case !d.Innate():
		return nil, fmt.Errorf("%s: %s is a Hereditary Technique, so it is called on the Lineage: %s(…)", x.Pos, fa.Field, d.Name)
	case len(x.Args) != len(d.Params)-1:
		return nil, fmt.Errorf("%s: %s takes %d argument(s), got %d", x.Pos, d.Name, len(d.Params)-1, len(x.Args))
	}
	if err := curtained(tt, fa.Field, x.Pos); err != nil {
		return nil, err
	}
	for i, a := range x.Args {
		t, err := ExprType(a, env)
		if err != nil {
			return nil, err
		}
		if !t.Equal(d.In[i+1]) {
			return nil, fmt.Errorf("%s: %s argument %d (%s) must be %s, got %s", x.Pos, d.Name, i+1, d.Params[i+1].Name, d.In[i+1], t)
		}
	}
	if Front != nil {
		if err := Front.Link(d, x.Pos); err != nil {
			return nil, err
		}
		x.Fn, x.Args, x.Expansion = &ast.Ident{Name: d.Name, Pos: fa.Pos}, append([]ast.Expr{fa.Target}, x.Args...), d
	}
	return d.Out, nil
}

// curtained refuses a member under t's Curtain outside t's own Techniques.
func curtained(t *ir.Type, member string, at token.Position) error {
	if Front == nil || t.Lin == nil || Front.Inside == t.Lin {
		return nil
	}
	def := t.Lin.Def.(*ast.LineageDef)
	if tr := def.Trait(member); tr != nil && tr.Private || def.Technique(member) != nil && def.Technique(member).Private {
		return fmt.Errorf("%s: %s.%s is behind %s's Curtain, so only %s's own Techniques can use it", at, t.Lin.Name, member, t.Lin.Name, t.Lin.Name)
	}
	return nil
}
