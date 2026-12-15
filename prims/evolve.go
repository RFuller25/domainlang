package prims

import (
	"fmt"

	"domain/ast"
	"domain/eval"
	"domain/ir"
	"domain/token"
	"domain/typecheck"
)

// The two expansions for "run this a huge number of times": Fast Forward,
// which jumps over a repeating cycle of states, and Evolve Counts, which
// evolves how many of each kind there are rather than the things themselves.

// ---------------------------------------------------------------------------
// Domain Expansion: Fast Forward — S × (S -> S) × Times: N -> S.
//
// The state after N applications of the step. States are remembered by key
// (the state itself, or Key:), and the first repeat means the trajectory is a
// cycle from then on, so step N is found by arithmetic instead of by running
// there: the answer to "after 1,000,000,000 spin cycles" in a few hundred
// steps. Find Cycle reports the cycle; this uses it.
// ---------------------------------------------------------------------------

var fastForward = &Primitive{
	ID:      "Fast Forward",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Fast") && hasWord(op, "Forward") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if in == nil {
			return nil, &ResolveError{Pos: pos, Msg: "Fast Forward has no input state to start from"}
		}
		step, err := requireLambda(args, 1, "Fast Forward", pos)
		if err != nil {
			return nil, err
		}
		stepType, err := typecheck.LambdaType(step, in)
		if err != nil {
			return nil, &ResolveError{Pos: pos, Msg: "Fast Forward: " + err.Error()}
		}
		if !stepType.Equal(in) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Fast Forward step must return its own input type %s so it can be applied again, got %s", in, stepType)}
		}
		keyed := in
		key, hasKey := args.Lambda("Key")
		if hasKey {
			if len(key.Params) != 1+ambientDepth() {
				return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
					"Fast Forward Key: lambda must take %d parameter(s), got %d", 1+ambientDepth(), len(key.Params))}
			}
			if keyed, err = typecheck.LambdaType(key, in); err != nil {
				return nil, &ResolveError{Pos: pos, Msg: "Fast Forward Key: " + err.Error()}
			}
		}
		if !ir.ListKeyable(keyed) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Fast Forward remembers states to spot a cycle, and %s is not keyable; add Key: (s) -> ... "+
					"producing an Int, Text, or Lists/Tuples/Records of them", keyed)}
		}
		times, hasTimes, err := measuredInt(op, args, "Fast Forward", "Times", 0, 0, in, pos)
		if err != nil {
			return nil, err
		}
		if !hasTimes {
			return nil, &ResolveError{Pos: pos, Msg: "Fast Forward needs a step count: `Fast Forward 1000000000` or Times:"}
		}
		meta := map[string]any{"lambda": step, "keyType": keyed}
		if hasKey {
			meta["key"] = key
		}
		times.Meta(meta, "times")
		params := []*ir.Type{in}
		return &ir.Node{
			Prim: "Fast Forward", In: in, Out: in,
			Display: "Fast Forward " + times.Describe(), Meta: meta, Pos: pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				n, err := times.Resolve(v)
				if err != nil {
					return nil, err
				}
				seen := map[any]int64{}
				var history []ir.Value
				cur := v
				lp := ir.EnterLoop(nil, "Fast Forward", pos.Line, 0, nil)
				defer lp.Exit()
				for i := int64(0); ; i++ {
					lp.Lap(i, nil)
					if i == n {
						return cur, nil
					}
					kv := cur
					if hasKey {
						if kv, err = eval.EvalLambdaTyped(key, params, cur); err != nil {
							return nil, runtimeErr("Fast Forward", pos, "Key: at step %d: %v", i, err)
						}
					}
					k := ir.KeyOf(kv)
					if at, ok := seen[k]; ok {
						// States at..i-1 repeat for ever: step n is the one
						// as far into that loop as n is past its start.
						return history[at+(n-at)%(i-at)], nil
					}
					if i >= int64(maxLoopIterations) {
						return nil, runtimeErr("Fast Forward", pos,
							"no state repeated within %d steps, so step %d cannot be reached by skipping", maxLoopIterations, n)
					}
					seen[k] = i
					history = append(history, cur)
					if cur, err = eval.EvalLambdaTyped(step, params, cur); err != nil {
						return nil, runtimeErr("Fast Forward", pos, "step %d: %v", i+1, err)
					}
				}
			},
		}, nil
	},
}

// ---------------------------------------------------------------------------
// Domain Expansion: Evolve Counts — List<T> × (T -> List<T>) × Times: N ->
// Map<T, Int>.
//
// Each step replaces every element by the elements its Using: lambda returns
// — a fish that spawns, a stone that splits, a pair that grows a letter — and
// after N steps answers how many of each there are. Identical elements behave
// identically, so it carries a count per kind instead of the elements, and
// asks the lambda once per kind: the population doubles every few steps, the
// number of kinds does not. Sum the values for the total.
// ---------------------------------------------------------------------------

var evolveCounts = &Primitive{
	ID:      "Evolve Counts",
	Keyword: "Domain Expansion",
	Match:   func(op *ast.Operation) bool { return hasWord(op, "Evolve") },
	Build: func(op *ast.Operation, args ArgSet, in *ir.Type, pos token.Position) (*ir.Node, error) {
		if in == nil || in.Kind != ir.KList {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Evolve Counts expects a List of the starting elements, got %s", in)}
		}
		elem := in.Elem
		if !ir.ListKeyable(elem) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Evolve Counts counts elements by value, and %s is not keyable (Int, Text, or Lists/Tuples/Records of them)", elem)}
		}
		step, err := requireLambda(args, 1, "Evolve Counts", pos)
		if err != nil {
			return nil, err
		}
		stepType, err := typecheck.LambdaType(step, elem)
		if err != nil {
			return nil, &ResolveError{Pos: pos, Msg: "Evolve Counts: " + err.Error()}
		}
		if !stepType.Equal(ir.List(elem)) {
			return nil, &ResolveError{Pos: pos, Msg: fmt.Sprintf(
				"Evolve Counts Using: must return what one element becomes, a %s, got %s", ir.List(elem), stepType)}
		}
		times, hasTimes, err := measuredInt(op, args, "Evolve Counts", "Times", 0, 0, in, pos)
		if err != nil {
			return nil, err
		}
		if !hasTimes {
			return nil, &ResolveError{Pos: pos, Msg: "Evolve Counts needs a step count: `Evolve Counts 75` or Times:"}
		}
		meta := map[string]any{"lambda": step}
		times.Meta(meta, "times")
		params := []*ir.Type{elem}
		return &ir.Node{
			Prim: "Evolve Counts", In: in, Out: ir.Map(elem, ir.Int()),
			Display: "Evolve Counts " + times.Describe(), Meta: meta, Pos: pos,
			Eval: func(_ *ir.Context, v ir.Value) (ir.Value, error) {
				n, err := times.Resolve(v)
				if err != nil {
					return nil, err
				}
				xs, err := ir.AsList(v)
				if err != nil {
					return nil, runtimeErr("Evolve Counts", pos, "%v", err)
				}
				counts := ir.NewMapValue()
				bump := func(m *ir.MapValue, k ir.Value, by int64) error {
					old, _ := m.Get(k)
					o, _ := old.(int64)
					if (by > 0 && o > (1<<63-1)-by) || (by < 0 && o < -(1<<63)-by) {
						return runtimeErr("Evolve Counts", pos, "a count passed the largest Int")
					}
					m.Put(k, o+by)
					return nil
				}
				for _, x := range xs {
					if err := bump(counts, x, 1); err != nil {
						return nil, err
					}
				}
				memo := map[any][]ir.Value{}
				lp := ir.EnterLoop(nil, "Evolve Counts", pos.Line, n, nil)
				defer lp.Exit()
				for i := int64(0); i < n; i++ {
					lp.Lap(i, nil)
					next := ir.NewMapValue()
					for _, k := range counts.Keys() {
						c, _ := counts.Get(k)
						kk := ir.KeyOf(k)
						succ, ok := memo[kk]
						if !ok {
							out, err := eval.EvalLambdaTyped(step, params, k)
							if err != nil {
								return nil, runtimeErr("Evolve Counts", pos, "step %d: %v", i+1, err)
							}
							if succ, err = ir.AsList(out); err != nil {
								return nil, runtimeErr("Evolve Counts", pos, "%v", err)
							}
							memo[kk] = succ
						}
						for _, s := range succ {
							if err := bump(next, s, c.(int64)); err != nil {
								return nil, err
							}
						}
					}
					counts = next
				}
				return counts, nil
			},
		}, nil
	},
}
