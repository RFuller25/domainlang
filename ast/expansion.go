package ast

import (
	"fmt"
	"strings"

	"domain/ir"
	"domain/token"
)

// ExpansionDef is `Domain Expansion "name" (p: T, …) : R`, a user-defined
// function called from expressions like a builtin. Its body is one
// expression, optionally preceded by `Consider … As` lines.
//
// The parser fills the syntax; the resolver (prims/expansion.go) fills the
// rest once per program, before any call site is typed. A call site points
// here through CallExpr.Expansion, so every later layer reads the resolved
// facts off the definition rather than out of a table.
type ExpansionDef struct {
	Name   string
	Params []Param
	Result *TypeExpr
	Binds  []*Binding
	Body   Expr
	Pos    token.Position

	// Linked is Body as the backends run it: the Consider lines folded in and
	// every call to another expansion linked. Body and Binds stay as written.
	Linked Expr

	In  []*ir.Type // parameter types, in order
	Out *ir.Type   // result type
	// Types maps each parameter to its type: the body's typing environment.
	Types map[string]*ir.Type
	// Random: the body draws from the run's stream, directly or through
	// another expansion. Such a call is not a function of its arguments.
	Random bool
	// Global names a global the body writes, or reads while something else
	// can change it, directly or through another expansion; "" when none.
	// Such a call is not a function of its arguments either. Reading a global
	// that never changes after its declaration is reading a constant.
	Global string
	// Recursive: the definition can reach itself through its calls.
	Recursive bool
	// Memo: results are cached per argument tuple. Set for recursive
	// definitions that are functions of their arguments (neither Random nor
	// Global) and whose parameters are all keyable.
	Memo bool

	// Owner is the Lineage a Technique is written in, nil for a Domain
	// Expansion; Name is then "Point.step". Kind is "Innate Technique" (a
	// method: Params[0] is the implicit `self`) or "Hereditary Technique".
	Owner   *LineageDef
	Kind    string
	Private bool // under the Lineage's `Curtain:`
}

// Innate reports whether d is a method, called on a value with `self` bound.
func (d *ExpansionDef) Innate() bool { return d.Kind == "Innate Technique" }

// Short is the name as written: "step" for "Point.step".
func (d *ExpansionDef) Short() string {
	if d.Owner == nil {
		return d.Name
	}
	return d.Name[len(d.Owner.Name)+1:]
}

// MaxExpansionDepth is how deep expansion calls may nest before a run stops
// with an error instead of exhausting the stack. Both backends use it.
const MaxExpansionDepth = 100000

// ExpansionDepthError is the text both backends give when the cap is hit.
func ExpansionDepthError(name string) string {
	return "Domain Expansion " + name + ": recursion deeper than 100000 calls"
}

// Visit calls f on e and, while f returns true, on every subexpression in
// source order. A BlockBody's statements are not expressions and are not
// entered.
func Visit(e Expr, f func(Expr) bool) {
	if e == nil || !f(e) {
		return
	}
	switch x := e.(type) {
	case *UnaryExpr:
		Visit(x.X, f)
	case *BinaryExpr:
		Visit(x.Left, f)
		Visit(x.Right, f)
	case *FieldAccess:
		Visit(x.Target, f)
	case *CallExpr:
		for _, a := range x.Args {
			Visit(a, f)
		}
	case *CondExpr:
		Visit(x.Cond, f)
		Visit(x.Then, f)
		Visit(x.Else, f)
	case *LetExpr:
		Visit(x.Value, f)
		Visit(x.Body, f)
	case *AssignExpr:
		Visit(x.Value, f)
	case *AlsoExpr:
		Visit(x.Body, f)
		for _, c := range x.Clauses {
			Visit(c, f)
		}
	}
}

// Describe is a definition in one sentence, for explain and hover.
func (d *ExpansionDef) Describe() string {
	s := "Calls the Domain Expansion " + d.Name + ", defined in this program"
	switch {
	case d.Random:
		s += "; it draws randomness, so the optimizer leaves every call where it is"
	case d.Global != "":
		s += "; it uses the global " + d.Global + ", which changes, so the optimizer leaves every call where it is"
	case d.Memo:
		s += "; it is recursive, so each answer is remembered and reused (memoized)"
	default:
		s += "; it is pure, so the optimizer may share or hoist its calls"
	}
	return s + "."
}

// Header is the definition's first line in canonical form.
func (d *ExpansionDef) Header() string {
	params, kind := d.Params, "Domain Expansion"
	if d.Owner != nil {
		kind = d.Kind
		if d.Innate() {
			params = params[1:]
		}
	}
	ps := make([]string, len(params))
	for i, p := range params {
		ps[i] = p.Name + ": " + p.Type.Render(": ")
	}
	return fmt.Sprintf("%s %q (%s) : %s", kind, d.Short(), strings.Join(ps, ", "), d.Result.Render(": "))
}

// Render writes a type back in source form; fieldSep goes between a record
// field's name and its type.
func (te *TypeExpr) Render(fieldSep string) string {
	list := func(ts []*TypeExpr) string {
		parts := make([]string, len(ts))
		for i, t := range ts {
			parts[i] = t.Render(fieldSep)
		}
		return strings.Join(parts, ", ")
	}
	switch {
	case te == nil:
		return "<none>"
	case te.Lambda != nil:
		return "(" + list(te.Lambda.Params) + ") -> " + te.Lambda.Result.Render(fieldSep)
	case te.Tuple != nil:
		return "(" + list(te.Tuple) + ")"
	case te.Fields != nil:
		parts := make([]string, len(te.Fields))
		for i, f := range te.Fields {
			parts[i] = f.Name + fieldSep + f.Type.Render(fieldSep)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case len(te.Args) > 0:
		return te.Name + "<" + list(te.Args) + ">"
	}
	return te.Name
}
