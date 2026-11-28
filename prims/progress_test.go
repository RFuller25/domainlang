package prims

import (
	"testing"

	"domain/ast"
	"domain/ir"
)

// whileLambda resolves a program whose only loop is a While with the given
// condition over a List<Int>, and returns the condition and the loop's type.
func whileLambda(t *testing.T, cond string) (*ast.Lambda, *ir.Type) {
	t.Helper()
	src := "Cursed Energy: stdin\nCursed Technique: Split Text by \",\"\nChanneled Energy: Convert To Integers\n" +
		"Simple Domain: While\n    Using: " + cond + "\n    Cursed Technique: Apply\n        Using: (xs) -> concat(xs, list(0))\n" +
		"Reveal: stdout\n"
	pipe, err := resolveSrc(t, src)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	for _, n := range pipe.Nodes {
		if kind, _ := n.Meta["kind"].(string); kind == "while" {
			lam, _ := n.Meta["lambda"].(*ast.Lambda)
			return lam, n.In
		}
	}
	t.Fatal("no While node")
	return nil, nil
}

// A condition that is one comparison is read as a number moving toward a
// bound, whichever side the bound is written on; anything else is not.
func TestWhileMeasureReadsOneComparison(t *testing.T) {
	xs := []ir.Value{int64(1), int64(2), int64(3)}
	for _, c := range []struct {
		cond        string
		cur, target float64
	}{
		{"(xs) -> length(xs) < 50000001", 3, 50000001},
		{"(xs) -> length(xs) <= 10", 3, 10},
		{"(xs) -> 10 > length(xs)", 3, 10},          // the bound written first
		{"(xs) -> sum(xs) >= 0", 6, 0},              // counting down
		{"(xs) -> length(xs) < sum(xs) * 2", 3, 12}, // a bound that is itself computed
	} {
		lam, typ := whileLambda(t, c.cond)
		m := whileMeasure(lam, typ)
		if m == nil {
			t.Errorf("%s: no measure", c.cond)
			continue
		}
		cur, target, ok := m(xs)
		if !ok || cur != c.cur || target != c.target {
			t.Errorf("%s: measure = %v, %v, %v; want %v, %v", c.cond, cur, target, ok, c.cur, c.target)
		}
	}
	for _, cond := range []string{
		"(xs) -> length(xs) < 5 and sum(xs) < 100", // two numbers, no single one to follow
		"(xs) -> length(xs) = 3",                   // an equality, not an ordering
		"(xs) -> ikke contains(xs, 9)",             // no comparison at all
	} {
		lam, typ := whileLambda(t, cond)
		if whileMeasure(lam, typ) != nil {
			t.Errorf("%s: measured, want a lap count", cond)
		}
	}
}

// A condition that writes would write again every time it was measured, so it
// is never measured.
func TestWhileProgressSidesRefusesAnUpdate(t *testing.T) {
	lam := &ast.Lambda{Params: []string{"x"}, Body: &ast.BinaryExpr{
		Left:  &ast.AssignExpr{Name: "n", Value: &ast.IntLit{Value: 1}},
		Right: &ast.IntLit{Value: 5},
	}}
	if _, _, ok := WhileProgressSides(lam); ok {
		t.Error("a condition with := was split for measuring")
	}
}
