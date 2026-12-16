package prims

import (
	"fmt"

	"domain/ast"
	"domain/ir"
)

// Cursed Technique: Switch — branch the pipeline on tests of the current value.
//
//	Cursed Technique: Switch
//	    Case: (x) -> x > 100
//	        <arm>
//	    Case: (x) -> x > 10
//	        <arm>
//	    Otherwise:
//	        <arm>
//
// The first Case whose test holds runs its arm, and only that arm. Every arm
// ends at one type, which is the Switch's output. With no Otherwise, a value
// no test takes passes through untouched, so that is allowed only when every
// arm keeps the type.
//
// The node is a "Switch" whose Meta["nodes"] holds one "Case" node per arm,
// each with the arm's own Meta["nodes"] and its test in Meta["test"] (nil for
// Otherwise). Every generic walker already recurses through Meta["nodes"], so
// the optimizer, the linter and the language server see into the arms without
// knowing a Switch exists. The test is deliberately not Meta["lambda"]: the
// passes that read that key take it for a stage's transform.

// switchCase is the arm's primitive name; it never appears as a stage.
const switchCase = "Case"

func (r *resolver) resolveSwitch(stmt *ast.Statement, cur *ir.Type, sc scope) (*ir.Node, error) {
	if cur == nil {
		return nil, &ResolveError{Pos: stmt.Pos, Msg: "Switch needs an upstream value"}
	}
	if len(stmt.Args) > 0 {
		return nil, &ResolveError{Pos: stmt.Args[0].Pos, Msg: fmt.Sprintf(
			"Switch takes no %s: argument; its tests go on its Case: lines", stmt.Args[0].Name)}
	}
	if len(stmt.Block) == 0 {
		return nil, &ResolveError{Pos: stmt.Pos, NeedsBlock: true,
			Msg: "Switch needs Case: arms, e.g.\n    Case: (x) -> x > 0\n        <stages>"}
	}
	// An arm may consume channels wherever its Switch could, and may define
	// neither a Channel nor a Part: either would exist on one path only.
	armScope := scopeArm
	if sc == scopeNested {
		armScope = scopeNested
	}
	var (
		arms      []*ir.Node
		out       *ir.Type
		otherwise bool
		keeps     = true
	)
	for i, s := range stmt.Block {
		switch {
		case s.Keyword != "Case" && s.Keyword != "Otherwise":
			return nil, &ResolveError{Pos: s.Pos,
				Msg: "a Switch holds only Case: and Otherwise: arms; indent the stages under one"}
		case s.Keyword == "Otherwise" && i < len(stmt.Block)-1:
			return nil, &ResolveError{Pos: s.Pos, Msg: "Otherwise: must be the Switch's last arm"}
		}
	}
	for i, s := range stmt.Block {
		var test *ast.Lambda
		if s.Keyword == "Case" {
			var rewriteErr error
			test, _ = r.args(s, &rewriteErr).Lambda("Using")
			if rewriteErr != nil {
				return nil, rewriteErr
			}
			bt, err := lambdaType(test, cur)
			if err != nil {
				return nil, &ResolveError{Pos: s.Pos, Msg: "Case test: " + err.Error()}
			}
			if !bt.Equal(ir.Bool()) {
				return nil, &ResolveError{Pos: s.Pos, Msg: fmt.Sprintf("Case test must return Bool, got %s", bt)}
			}
		} else {
			otherwise = true
		}
		body, armOut, err := r.resolveArm(s, cur, armScope)
		if err != nil {
			return nil, err
		}
		switch {
		case out == nil:
			out = armOut
		case !armOut.Equal(out):
			return nil, &ResolveError{Pos: s.Pos, Msg: fmt.Sprintf(
				"every Switch arm must end at one type: arm %d gives %s, the first gives %s", i+1, armOut, out)}
		}
		keeps = keeps && armOut.Equal(cur)
		arms = append(arms, caseNode(s, test, body, cur, armOut))
	}
	if !otherwise && !keeps {
		return nil, &ResolveError{Pos: stmt.Pos, Msg: fmt.Sprintf(
			"this Switch turns %s into %s, so it needs an Otherwise: arm for a value no Case takes", cur, out)}
	}
	return switchNode(arms, cur, out, stmt), nil
}

// resolveArm resolves one arm's body. A Channel declared inside it is the
// arm's alone, so the channel table is restored after.
func (r *resolver) resolveArm(s *ast.Statement, cur *ir.Type, sc scope) ([]*ir.Node, *ir.Type, error) {
	if len(s.Binds) > 0 {
		return nil, nil, &ResolveError{Pos: s.Binds[0].Pos,
			Msg: "a Consider binding belongs to a stage: indent it under the stage inside the arm"}
	}
	for _, a := range s.Args {
		if a.Name != "Using" {
			return nil, nil, &ResolveError{Pos: a.Pos, Msg: fmt.Sprintf(
				"%s: arms take no %s: argument; a stage in an arm opens with its keyword or phrase, as anywhere else",
				s.Keyword, a.Name)}
		}
	}
	if len(s.Block) == 0 {
		return nil, nil, &ResolveError{Pos: s.Pos, NeedsBlock: true, Msg: s.Keyword + ": arm has an empty body"}
	}
	body, out, err := r.resolveSequence(s.Block, cur, sc)
	if err != nil {
		return nil, nil, &ResolveError{Pos: s.Pos, Msg: "in " + s.Keyword + " arm: " + err.Error()}
	}
	return body, out, nil
}

func caseNode(s *ast.Statement, test *ast.Lambda, body []*ir.Node, in, out *ir.Type) *ir.Node {
	meta := map[string]any{"nodes": body, "test": test}
	return &ir.Node{
		Prim: switchCase, In: in, Out: out, Display: s.Keyword, Pos: s.Pos, Meta: meta,
		Eval: func(ctx *ir.Context, v ir.Value) (ir.Value, error) {
			return runBody(ctx, bodyOf(meta, body), v)
		},
	}
}

func switchNode(arms []*ir.Node, in, out *ir.Type, stmt *ast.Statement) *ir.Node {
	meta := map[string]any{"nodes": arms}
	pos := stmt.Pos
	return &ir.Node{
		Prim: "Switch", In: in, Out: out, Display: "Switch", Pos: pos, Meta: meta,
		Eval: func(ctx *ir.Context, v ir.Value) (ir.Value, error) {
			for _, arm := range bodyOf(meta, arms) {
				if test, _ := arm.Meta["test"].(*ast.Lambda); test != nil {
					hit, err := evalLambda(test, []*ir.Type{in}, v)
					if err != nil {
						return nil, runtimeErr("Switch", arm.Pos, "Case test: %v", err)
					}
					if hit != true {
						continue
					}
				}
				return ir.EvalNode(ctx, arm, v)
			}
			return v, nil
		},
	}
}
