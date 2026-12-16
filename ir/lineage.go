package ir

import "slices"

// Lineage is a user-declared record type, `Lineage "Point":`: a name, its
// Traits in declared order and, when it says how, an ordering. Every Type and
// every value of one Lineage points at the one descriptor, so telling a Point
// from a record with the same fields costs a pointer compare and carrying the
// name costs nothing.
type Lineage struct {
	Name string
	// Fields are the Traits' names in declared order. Every value of the
	// Lineage shares this slice, so it is clipped and never appended to.
	Fields []string
	// Order is the `Order By:` key function, an *ast.ExpansionDef kept opaque
	// here, or nil for a Lineage with no ordering. Key is the key's type.
	Order any
	Key   *Type
	// Def is the *ast.LineageDef, for typecheck's Technique and Curtain
	// lookups.
	Def any
}

// LineageKey computes the `Order By:` key of a value of an ordered Lineage.
// The interpreter installs it; Compare calls it.
var LineageKey func(lin *Lineage, v Value) Value

// KeyError carries an error out of a comparison that ran an `Order By:` key,
// which has no error result of its own; interp.Run turns it back into one.
type KeyError struct{ Err error }

// NewLineageValue is a value of lin holding vals, which has every Trait.
func NewLineageValue(lin *Lineage, vals map[string]Value) *RecordValue {
	return &RecordValue{Fields: lin.Fields, Vals: vals, Lin: lin}
}

// SortStable is a sorted copy of xs, in ir.Compare's order (reversed when
// desc), ties kept in place. A list of an ordered Lineage computes each
// element's key once rather than once per comparison.
func SortStable(xs []Value, desc bool) []Value {
	out := append([]Value(nil), xs...)
	sign := 1
	if desc {
		sign = -1
	}
	if r, ok := firstRecord(xs); ok && r.Lin != nil && r.Lin.Order != nil {
		type kv struct{ k, v Value }
		ps := make([]kv, len(xs))
		for i, x := range xs {
			ps[i] = kv{LineageKey(r.Lin, x), x}
		}
		slices.SortStableFunc(ps, func(a, b kv) int { return sign * Compare(a.k, b.k) })
		for i := range ps {
			out[i] = ps[i].v
		}
		return out
	}
	slices.SortStableFunc(out, func(a, b Value) int { return sign * Compare(a, b) })
	return out
}

func firstRecord(xs []Value) (*RecordValue, bool) {
	if len(xs) == 0 {
		return nil, false
	}
	r, ok := xs[0].(*RecordValue)
	return r, ok
}
