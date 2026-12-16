package prims

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"domain/ast"
	"domain/ir"
	"domain/token"
	"domain/typecheck"
)

// Custom Domain Expansions (ast.ExpansionDef): functions written in the
// expression layer and called like builtins.
//
// Headers are lowered before any statement; a body is linked (every call to
// another expansion points at that definition) and typed at its first call,
// and the whole call graph is classified once every body is linked. A body
// sees its parameters, its own Consider lines, other expansions and the
// globals declared above its first call — no stage bindings. One that draws no
// randomness and touches no global that changes is a function of its
// arguments, which the optimizer and the memo both rely on.

func (r *resolver) resolveExpansions(defs []*ast.ExpansionDef) (err error) {
	var cur *ast.ExpansionDef
	defer func() { err = r.inLibrary(cur, err) }()
	r.expDefs = defs
	for _, d := range defs {
		cur = d
		if d.Owner != nil {
			if !isIdentName(d.Short()) {
				return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf(
					"%s %q: the name is called in expressions, so it must be one word (letters, digits, _)", d.Kind, d.Short())}
			}
			if d.Short() == "order" && d.Owner.Order != nil {
				return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("Lineage %s has an Order By line, so %s cannot also be a Technique's name", d.Owner.Name, d.Name)}
			}
			r.expansions[d.Name] = d
			continue
		}
		if !isIdentName(d.Name) {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf(
				"Domain Expansion %q: the name is called in expressions, so it must be one word (letters, digits, _)", d.Name)}
		}
		if err := checkDeclaredName(d.Name, "a Domain Expansion", d.Pos, r.prims); err != nil {
			return err
		}
		if r.expansions[d.Name] != nil {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("Domain Expansion %q is defined twice", d.Name)}
		}
		if pos, ok := r.laterGlobals[d.Name]; ok {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("%q is already a global (declared at %s), so it cannot also be a Domain Expansion", d.Name, pos)}
		}
		if _, ok := r.shikigamis[d.Name]; ok {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("%q is already a Shikigami, so it cannot also be a Domain Expansion", d.Name)}
		}
		r.expansions[d.Name] = d
	}
	for _, d := range defs {
		cur = d
		seen := map[string]bool{}
		d.In = make([]*ir.Type, len(d.Params))
		for i, p := range d.Params {
			if seen[p.Name] {
				return &ResolveError{Pos: p.Pos, Msg: fmt.Sprintf("Domain Expansion %q has two parameters named %q", d.Name, p.Name)}
			}
			seen[p.Name] = true
			if d.In[i], err = r.lowerTypeExpr(p.Type, p.Pos); err != nil {
				return err
			}
		}
		if d.Out, err = r.lowerTypeExpr(d.Result, d.Pos); err != nil {
			return err
		}
	}
	return nil
}

// inLibrary reports an error in a library's definition at the import, naming
// the library and the position inside it.
func (r *resolver) inLibrary(d *ast.ExpansionDef, err error) error {
	var re *ResolveError
	if ld := r.expSites[d]; ld != nil && errors.As(err, &re) {
		return &ResolveError{Pos: ld.impPos, Msg: fmt.Sprintf("in library %s (%s): %s", ld.display, re.Pos, re.Msg)}
	}
	return err
}

// linkBody links and types a body the first time something calls it, so the
// body sees every global declared above that first call — the same
// forward-only visibility a statement has, and every later call sits below it.
// A definition nothing calls is linked by finishExpansions, after the last
// statement. A call back into a body still being linked needs only its
// header, which was lowered up front.
func (r *resolver) linkBody(d *ast.ExpansionDef, at token.Position) (err error) {
	if d.Linked != nil || r.expBusy[d] {
		return nil
	}
	if r.expBusy == nil {
		r.expBusy = map[*ast.ExpansionDef]bool{}
	}
	r.expBusy[d] = true
	defer delete(r.expBusy, d)
	var own *ir.Lineage
	if d.Owner != nil {
		own = d.Owner.T.Lin
	}
	defer within(own)()
	defer func() { err = r.inLibrary(d, err) }()
	// A library's body is sealed from this program's globals, for the reason
	// an imported Shikigami's is (sealedFrom).
	if r.expSites[d] != nil {
		r.foreignDepth++
		defer func() { r.foreignDepth-- }()
	}
	if err := r.linkExpansion(d); err != nil {
		return err
	}
	d.Types = make(map[string]*ir.Type, len(d.Params))
	for i, p := range d.Params {
		d.Types[p.Name] = d.In[i]
	}
	got, err := typecheck.ExprType(d.Linked, d.Types)
	if err != nil {
		msg := err.Error()
		for g, pos := range r.laterGlobals {
			if !strings.Contains(msg, fmt.Sprintf("unknown identifier %q", g)) {
				continue
			}
			if at.Line > 0 {
				msg = fmt.Sprintf("%q is a global declared at %s, below the first call to %s at %s; "+
					"a Domain Expansion sees the globals declared above where it is first called", g, pos, d.Name, at)
			} else {
				msg = fmt.Sprintf("%q is a global declared at %s, and nothing calls %s below it", g, pos, d.Name)
			}
			break
		}
		d.Linked = nil
		return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf("in %s: %s", expansionNamed(d), msg)}
	}
	if !got.Equal(d.Out) {
		d.Linked = nil
		return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf(
			"%s is declared to return %s, but its body gives %s", expansionNamed(d), d.Out, got)}
	}
	return nil
}

// finishExpansions links what no statement called and classifies the whole
// call graph, once every body is linked.
func (r *resolver) finishExpansions() error {
	for _, d := range r.expDefs {
		if err := r.linkBody(d, token.Position{}); err != nil {
			return err
		}
	}
	classifyExpansions(r.expDefs)
	return r.checkLineageKeys()
}

// linkExpansion rewrites a body against its own Consider lines and links its
// calls. Value lines become `consider … in` around the body; function lines
// are inlined at their call sites, as they are on a statement.
func (r *resolver) linkExpansion(d *ast.ExpansionDef) error {
	saved := r.locals
	r.locals = nil
	defer func() { r.locals = saved }()

	body := d.Body
	for _, b := range slices.Backward(d.Binds) {
		if b.Lambda == nil {
			body = &ast.LetExpr{Name: b.Name, Value: b.Value, Body: body, Pos: b.Pos}
			b.Used = true
		}
	}
	for _, b := range d.Binds {
		if b.Lambda == nil {
			continue
		}
		lam, err := r.rewriteLambda(b.Lambda)
		if err != nil {
			return err
		}
		r.locals = append(r.locals, localBind{name: b.Name, src: b, lam: lam})
	}
	shadowed := map[string]bool{}
	for _, p := range d.Params {
		shadowed[p.Name] = true
	}
	written := map[string]bool{}
	ast.UpdatedNames(body, written)
	for _, p := range d.Params {
		if written[p.Name] {
			return &ResolveError{Pos: d.Pos, Msg: fmt.Sprintf(
				"%q is a parameter of Domain Expansion %q, so `%s :=` has nothing to write to; name the new value with `consider`", p.Name, d.Name, p.Name)}
		}
	}
	linked, err := r.rewriteExpr(body, shadowed)
	if err != nil {
		return err
	}
	d.Linked = linked
	return nil
}

// linkExpansionCall is rewriteExpr's step for a call to an expansion.
func (r *resolver) linkExpansionCall(x *ast.CallExpr, args []ast.Expr, d *ast.ExpansionDef) (ast.Expr, error) {
	if len(args) != len(d.Params) {
		return nil, &ResolveError{Pos: x.Pos, Msg: fmt.Sprintf(
			"%s takes %d argument(s), got %d", expansionNamed(d), len(d.Params), len(args))}
	}
	if err := r.enterExpansion(d, x.Pos); err != nil {
		return nil, err
	}
	c := *x
	c.Args, c.Expansion = args, d
	return &c, nil
}

// enterExpansion links d's body, if this is its first call, and checks the
// call may reach the globals it uses from where it stands.
func (r *resolver) enterExpansion(d *ast.ExpansionDef, at token.Position) error {
	if err := r.linkBody(d, at); err != nil {
		return err
	}
	if seal, sealed := r.sealedFrom(); sealed {
		if g := globalUse(d); g != "" {
			return &ResolveError{Pos: at, Msg: fmt.Sprintf(
				"%s uses the global %q, so it cannot be called inside %s — %s", expansionNamed(d), g, seal.what, seal.why)}
		}
	}
	return nil
}

// expansionNamed is d as a message names it: "Domain Expansion ways", or a
// Technique's "Point.step".
func expansionNamed(d *ast.ExpansionDef) string {
	if d.Owner != nil {
		return d.Name
	}
	return "Domain Expansion " + d.Name
}

// globalUse names a global that d reads or writes, through any expansion it
// calls, or "" when it touches none.
func globalUse(d *ast.ExpansionDef) string {
	seen := map[*ast.ExpansionDef]bool{}
	var use func(*ast.ExpansionDef) string
	use = func(d *ast.ExpansionDef) (g string) {
		if seen[d] {
			return ""
		}
		seen[d] = true
		ast.Visit(d.Linked, func(e ast.Expr) bool {
			switch x := e.(type) {
			case *ast.GlobalRef:
				g = x.Name
			case *ast.AssignExpr:
				if x.Target != nil {
					g = x.Name
				}
			case *ast.CallExpr:
				if x.Expansion != nil && g == "" {
					g = use(x.Expansion)
				}
			}
			return g == ""
		})
		return g
	}
	return use(d)
}

// classifyExpansions settles Random, Global, Recursive and Memo over the call
// graph.
func classifyExpansions(defs []*ast.ExpansionDef) {
	calls := make(map[*ast.ExpansionDef][]*ast.ExpansionDef, len(defs))
	for _, d := range defs {
		ast.Visit(d.Linked, func(e ast.Expr) bool {
			switch x := e.(type) {
			case *ast.CallExpr:
				if x.Expansion != nil {
					calls[d] = append(calls[d], x.Expansion)
				} else if x.Nondet() {
					d.Random = true
				}
			case *ast.GlobalRef:
				if x.Mutable && d.Global == "" {
					d.Global = x.Name
				}
			case *ast.AssignExpr:
				if x.Target != nil && d.Global == "" {
					d.Global = x.Name
				}
			}
			return true
		})
	}
	for changed := true; changed; {
		changed = false
		for _, d := range defs {
			for _, c := range calls[d] {
				if c.Random && !d.Random {
					d.Random, changed = true, true
				}
				if c.Global != "" && d.Global == "" {
					d.Global, changed = c.Global, true
				}
			}
		}
	}
	for _, d := range defs {
		seen := map[*ast.ExpansionDef]bool{}
		stack := slices.Clone(calls[d])
		for len(stack) > 0 && !d.Recursive {
			c := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if c == d {
				d.Recursive = true
			} else if !seen[c] {
				seen[c] = true
				stack = append(stack, calls[c]...)
			}
		}
		d.Memo = d.Recursive && !d.Random && d.Global == "" && len(d.In) > 0 && !slices.ContainsFunc(d.In, func(t *ir.Type) bool {
			return !(t.Kind == ir.KBool || ir.ListKeyable(t))
		})
	}
}

// resolveExpansionStage lowers `Domain Expansion: name` to an Apply whose
// lambda calls the expansion with the current value first and the named
// arguments after it, in parameter order.
func (r *resolver) resolveExpansionStage(stmt *ast.Statement, d *ast.ExpansionDef, cur *ir.Type, sc scope) ([]*ir.Node, *ir.Type, error) {
	if len(d.Params) == 0 {
		return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: fmt.Sprintf(
			"Domain Expansion %s takes no parameters, so it has no place for the pipeline value; call %s() inside a lambda", d.Name, d.Name)}
	}
	if len(stmt.Block) > 0 {
		return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: fmt.Sprintf("Domain Expansion: %s takes named arguments, not a sub-pipeline", d.Name)}
	}
	given := map[string]*ast.Arg{}
	for _, a := range stmt.Args {
		if !slices.ContainsFunc(d.Params[1:], func(p ast.Param) bool { return p.Name == a.Name }) {
			return nil, nil, &ResolveError{Pos: a.Pos, Msg: fmt.Sprintf(
				"Domain Expansion %s has no parameter %q (it takes %s)", d.Name, a.Name, paramList(d))}
		}
		given[a.Name] = a
		a.Used = true
	}
	params := []string{"$v"}
	for i := range ambientDepth() {
		params = append(params, fmt.Sprintf("$a%d", i))
	}
	args := []ast.Expr{&ast.Ident{Name: "$v", Pos: stmt.Pos}}
	for _, p := range d.Params[1:] {
		a := given[p.Name]
		if a == nil {
			return nil, nil, &ResolveError{Pos: stmt.Pos, Msg: fmt.Sprintf("Domain Expansion: %s needs a %s: argument", d.Name, p.Name)}
		}
		e, err := argExpr(a)
		if err != nil {
			return nil, nil, err
		}
		args = append(args, e)
	}
	call := &ast.CallExpr{Fn: &ast.Ident{Name: d.Name, Pos: stmt.Pos}, Args: args, Pos: stmt.Pos, Expansion: d}
	apply := &ast.Statement{Keyword: "Cursed Technique", Pos: stmt.Pos,
		Op:   &ast.Operation{Words: []string{"Apply"}, Raw: "Apply", Pos: stmt.Pos},
		Args: []*ast.Arg{{Name: "Using", Value: ast.LambdaArg{Lambda: &ast.Lambda{Params: params, Body: call, Pos: stmt.Pos}}, Pos: stmt.Pos}}}
	if want := d.In[0]; !want.Equal(cur) {
		return nil, nil, typeErr(stmt.Pos, "Domain Expansion "+d.Name, want, cur)
	}
	nodes, out, err := r.resolveStatementBody(apply, cur, sc)
	if err == nil {
		n := nodes[0]
		if n.Meta == nil {
			n.Meta = map[string]any{}
		}
		n.Meta[ir.MetaExpansion] = d
	}
	return nodes, out, err
}

// argExpr turns a stage's named argument into the expression it stands for.
func argExpr(a *ast.Arg) (ast.Expr, error) {
	switch v := a.Value.(type) {
	case ast.IntArg:
		return &ast.IntLit{Value: v.Value, Pos: a.Pos}, nil
	case ast.FloatArg:
		return &ast.FloatLit{Value: v.Value, Pos: a.Pos}, nil
	case ast.StringArg:
		return &ast.StringLit{Value: v.Value, Pos: a.Pos}, nil
	case ast.IdentArg:
		switch strings.ToLower(v.Value) {
		case "true", "false":
			return &ast.BoolLit{Value: strings.EqualFold(v.Value, "true"), Pos: a.Pos}, nil
		}
		return &ast.Ident{Name: v.Value, Pos: a.Pos}, nil
	}
	return nil, &ResolveError{Pos: a.Pos, Msg: fmt.Sprintf("%s: takes a number, a text, true/false or a name", a.Name)}
}

func paramList(d *ast.ExpansionDef) string {
	var names []string
	for _, p := range d.Params[1:] {
		names = append(names, p.Name+":")
	}
	if len(names) == 0 {
		return "only the pipeline value"
	}
	return strings.Join(names, ", ")
}

func isIdentName(s string) bool {
	for i, c := range s {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return s != ""
}
