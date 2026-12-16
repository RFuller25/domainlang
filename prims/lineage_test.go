package prims

import (
	"strings"
	"testing"

	"domain/ast"
	"domain/lexer"
	"domain/parser"
)

// TestLineageRefusals pins what a Lineage, an Incarnation and the Incarnate
// stage refuse and how they say so.
func TestLineageRefusals(t *testing.T) {
	p := "Lineage \"P\":\n    Trait x: Int\n    Trait y: Int As 0\n"
	use := func(lam string) string {
		return "Cursed Energy: stdin\nCursed Technique: Apply\n    Using: (s) -> " + lam + "\nReveal: stdout\n"
	}
	stage := func(s string) string {
		return "Cursed Energy: stdin\nCursed Technique: Split Text by \"\\n\"\n" + s + "Reveal: stdout\n"
	}
	cases := []struct{ name, src, want string }{
		{"lower-case name", "Lineage \"point\":\n    Trait x: Int\n" + expTail, "starting with a capital"},
		{"underscore", "Lineage \"P_Q\":\n    Trait x: Int\n" + expTail, "starting with a capital"},
		{"built-in type", "Lineage \"Int\":\n    Trait x: Int\n" + expTail, "already a built-in type"},
		{"declared twice", p + p + expTail, "declared twice"},
		{"an expansion's name", p + "Domain Expansion \"P\" (n: Int) : Int\n    n\n" + expTail, "already names a Shikigami or Domain Expansion"},
		{"contains itself", "Lineage \"P\":\n    Trait x: P\n" + expTail, "contains itself (P → P)"},
		{"through another", "Lineage \"P\":\n    Trait q: Q\nLineage \"Q\":\n    Trait p: (Int, P)\n" + expTail, "contains itself (P → Q → P)"},
		{"through a Grid", "Lineage \"P\":\n    Trait g: Grid<P>\n" + expTail, "contains itself (P → P)"},
		{"default type", "Lineage \"P\":\n    Trait x: Int As \"a\"\n" + expTail, "Trait P.x is Int, but its default is Text"},
		{"default reads a name", "Cursed Object: g As 2\nLineage \"P\":\n    Trait x: Int As g\n" + expTail, "the default of Trait P.x"},
		{"key has no order", "Lineage \"P\":\n    Trait x: Set<Int>\n    Order By: (p) -> p.x\n" + expTail, "which has no order"},
		{"key is random", "Lineage \"P\":\n    Trait x: Int\n    Order By: (p) -> p.x + random(3)\n" + expTail, "must give the same key every time"},
		{"key takes two", "Lineage \"P\":\n    Trait x: Int\n    Order By: (a, b) -> a.x\n" + expTail, "Order By takes one P"},
		{"unknown Lineage", p + use("Q{x: 1}"), `no Lineage "Q" is declared`},
		{"unknown Trait", p + use("P{z: 1}"), `Lineage P has no Trait "z" (its Traits are x, y)`},
		{"missing Trait", p + use("P{y: 1}"), "P{…} needs x: the Trait has no default"},
		{"Trait type", p + use("P{x: s}"), "P.x is Int, got Text"},
		{"no order", p + use("P{x: 1} < P{x: 2}"), "Lineage P has no ordering, so < cannot compare it"},
		{"Incarnate: unknown", stage("Incarnate: Q\n"), "no Lineage by that name is declared"},
		{"Incarnate: not a record", p + stage("Incarnate: P\n"), "makes a P from a record of its Traits"},
		{"Incarnate: extra field", p + stage("Incarnate: P\n    Using: (s) -> record(\"z\", 1)\n"), `P has no Trait "z" for the record's field`},
		{"Incarnate: missing Trait", p + stage("Incarnate: P\n    Using: (s) -> record(\"y\", 1)\n"), "P{…} needs x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolveSrc(t, c.src)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func TestLineageParseRefusals(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"no Traits", "Lineage \"P\":\n    Order By: (p) -> 1\n", "needs at least one Trait"},
		{"two Traits named alike", "Lineage \"P\":\n    Trait x: Int\n    Trait x: Int\n", `already has a member named "x"`},
		{"two orders", "Lineage \"P\":\n    Trait x: Int\n    Order By: (p) -> p.x\n    Order By: (p) -> p.x\n", "two Order By lines"},
		{"stray line", "Lineage \"P\":\n    Trait x: Int\n    Sum\n", "lines, not \"Sum\""},
	} {
		t.Run(c.name, func(t *testing.T) {
			toks, err := lexer.Lex(c.src + expTail)
			if err == nil {
				_, err = parser.Parse(c.src+expTail, toks)
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

// TestLineageTypes: a Lineage is one type wherever it is named, and two
// Lineages with the same Traits are different types.
func TestLineageTypes(t *testing.T) {
	src := "Lineage \"A\":\n    Trait x: Int\nLineage \"B\":\n    Trait x: Int\n" +
		"Domain Expansion \"f\" (a: A) : B\n    B{x: a.x}\n" + expTail
	toks, _ := lexer.Lex(src)
	prog, err := parser.Parse(src, toks)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(prog); err != nil {
		t.Fatal(err)
	}
	a, b := prog.Lineages[0].T, prog.Lineages[1].T
	if a.Equal(b) || !a.Equal(prog.Expansions[0].In[0]) || !b.Equal(prog.Expansions[0].Out) || a.String() != "A" {
		t.Errorf("A=%v B=%v f: %v -> %v", a, b, prog.Expansions[0].In, prog.Expansions[0].Out)
	}
	var _ *ast.LineageDef = prog.Lineages[0]
}
