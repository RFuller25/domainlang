package eval

import (
	"fmt"

	"domain/ast"
	"domain/ir"
	"domain/typecheck"
)

// The run's state for Domain Expansion calls: how deep calls are nested, and
// one memo table per memoized definition. Package-level and reset per run
// (interp.Run), like the global slots in globals.go.
var (
	expDepth int
	expMemo  map[*ast.ExpansionDef]map[any]ir.Value
)

// ResetExpansions clears the memo tables and the depth count for a new run.
func ResetExpansions() { expDepth, expMemo = 0, nil }

// callExpansion runs a call to a user-defined Domain Expansion: its body in an
// environment holding only its parameters, through the memo when it has one.
func callExpansion(x *ast.CallExpr, d *ast.ExpansionDef, env Env, types typecheck.Env) (ir.Value, error) {
	if folding {
		return nil, fmt.Errorf("%s: %s runs only when the program does", x.Pos, d.Name)
	}
	inner := make(Env, len(x.Args))
	var args []ir.Value
	if d.Memo && len(x.Args) > 1 {
		args = make([]ir.Value, len(x.Args))
	}
	var key any
	for i, a := range x.Args {
		v, err := evalExpr(a, env, types)
		if err != nil {
			return nil, err
		}
		inner[d.Params[i].Name] = v
		if args != nil {
			args[i] = v
		} else if d.Memo {
			key = ir.KeyOf(v)
		}
	}
	var memo map[any]ir.Value
	if d.Memo {
		if args != nil {
			key = ir.KeyOf(args)
		}
		if memo = expMemo[d]; memo == nil {
			if expMemo == nil {
				expMemo = map[*ast.ExpansionDef]map[any]ir.Value{}
			}
			memo = map[any]ir.Value{}
			expMemo[d] = memo
		} else if v, ok := memo[key]; ok {
			return v, nil
		}
	}
	if !d.Recursive {
		return evalExpr(d.Linked, inner, d.Types)
	}
	if expDepth++; expDepth > ast.MaxExpansionDepth {
		expDepth--
		return nil, fmt.Errorf("%s: %s", x.Pos, ast.ExpansionDepthError(d.Name))
	}
	v, err := evalExpr(d.Linked, inner, d.Types)
	expDepth--
	if err == nil && memo != nil {
		memo[key] = v
	}
	return v, err
}

func init() { ir.LineageKey = lineageKey }

// lineageKey runs an `Order By:` key for ir.Compare. Compare has no error
// result, so a failing key panics with ir.KeyError, which interp.Run returns.
func lineageKey(lin *ir.Lineage, v ir.Value) ir.Value {
	d := lin.Order.(*ast.ExpansionDef)
	k, err := evalExpr(d.Linked, Env{d.Params[0].Name: v}, d.Types)
	if err != nil {
		panic(ir.KeyError{Err: err})
	}
	return k
}
