package ast

import (
	"domain/ir"
	"domain/token"
)

// LineageDef is `Lineage "Point":`, a named record type: its Traits (fields,
// each optionally with a default) and, optionally, an `Order By:` key.
//
// The parser fills the syntax; the resolver (prims/lineage.go) lowers it once
// per program, before any statement, into T, which every Point type and every
// Point value point at through ir.Lineage.
type LineageDef struct {
	Name   string
	Traits []*TraitDef
	Order  *Lambda // `Order By: (p) -> key`, or nil
	// Heirlooms are class variables, globals named "Point.made"; Techniques
	// are its methods and class methods, Domain Expansions named "Point.step".
	Heirlooms  []*HeirloomDef
	Techniques []*ExpansionDef
	Pos        token.Position

	T *ir.Type // the record type, T.Lin its descriptor
	// OrderFn is Order as an expansion the backends call: one parameter of
	// type T, returning the key.
	OrderFn *ExpansionDef
}

// TraitDef is `Trait name: Type`, or `Trait name: Type As default`.
type TraitDef struct {
	Name    string
	Type    *TypeExpr
	Default Expr // nil when every Point must give it
	Private bool // under `Curtain:`
	Pos     token.Position

	// Linked is Default resolved, spliced into each `Point{…}` that leaves
	// the Trait out.
	Linked Expr
}

// Trait returns the Trait named name, or nil.
func (d *LineageDef) Trait(name string) *TraitDef {
	for _, t := range d.Traits {
		if t.Name == name {
			return t
		}
	}
	return nil
}

// HeirloomDef is `Heirloom name As value`: a global named "Point.name".
type HeirloomDef struct {
	Name    string
	Value   Expr
	Private bool
	Pos     token.Position
}

// Heirloom returns the Heirloom named name, or nil.
func (d *LineageDef) Heirloom(name string) *HeirloomDef {
	for _, h := range d.Heirlooms {
		if h.Name == name {
			return h
		}
	}
	return nil
}

// Technique returns the Technique named name (as written), or nil.
func (d *LineageDef) Technique(name string) *ExpansionDef {
	for _, t := range d.Techniques {
		if t.Short() == name {
			return t
		}
	}
	return nil
}

// Witness stands in for a value of type T that is never looked at: the
// argument of the `emptylist`/`emptyset`/`emptymap` a container Trait with no
// default starts from. A self-referential Lineage needs it — an empty
// List<Tree> written by hand needs a Tree, which needs an empty List<Tree>.
// It evaluates to nothing (a zero value when compiled), so it is only ever
// placed where the value is discarded.
type Witness struct {
	T   *ir.Type
	Pos token.Position
}

func (*Witness) expr() {}
