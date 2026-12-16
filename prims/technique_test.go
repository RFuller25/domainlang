package prims

import (
	"strings"
	"testing"

	"domain/lexer"
	"domain/parser"
)

// TestTechniqueRefusals pins what Techniques, Heirlooms and the Curtain
// refuse and how they say so.
func TestTechniqueRefusals(t *testing.T) {
	p := "Lineage \"P\":\n    Trait x: Int\n    Heirloom made As 0\n" +
		"    Innate Technique \"inc\" (n: Int) : P\n        with(self, \"x\", self.x + n)\n" +
		"    Hereditary Technique \"of\" (n: Int) : P\n        P{x: n, h: 0}\n" +
		"    Curtain:\n        Trait h: Int As 0\n        Heirloom hid As 1\n" +
		"        Innate Technique \"peek\" () : Int\n            self.h + P.hid\n"
	use := func(lam string) string {
		return p + "Cursed Energy: stdin\nCursed Technique: Apply\n    Using: (s) -> " + lam + "\nReveal: stdout\n"
	}
	cases := []struct{ name, src, want string }{
		{"curtained Trait read", use("P.of(1).h"), "P.h is behind P's Curtain"},
		{"curtained Trait set", use("P{x: 1, h: 2}.x"), "P.h is behind P's Curtain"},
		{"curtained Trait with", use("with(P.of(1), \"h\", 3).x"), "P.h is behind P's Curtain"},
		{"curtained Technique", use("P.of(1).peek()"), "P.peek is behind P's Curtain"},
		{"curtained Heirloom", use("P.hid"), "P.hid is behind P's Curtain"},
		{"curtained Heirloom write", use("P.hid := 2"), "P.hid is behind P's Curtain"},
		{"no such method", use("P.of(1).nope()"), `Lineage P has no Innate Technique "nope"`},
		{"method on a non-Lineage", use("s.inc(1)"), "Text is not a Lineage"},
		{"method arity", use("P.of(1).inc()"), "P.inc takes 1 argument(s), got 0"},
		{"method argument type", use("P.of(1).inc(s).x"), "P.inc argument 1 (n) must be Int, got Text"},
		{"Innate on the Lineage", use("P.inc(1)"), "P.inc is an Innate Technique, so it is called on a P"},
		{"Hereditary on a value", use("P.of(1).of(2)"), "of is a Hereditary Technique, so it is called on the Lineage"},
		{"no such class method", use("P.nope(1)"), `Lineage P has no Hereditary Technique "nope"`},
		{"Heirloom of no Lineage", use("Q.made"), `unknown identifier "Q"`},
		{"Trait through the Lineage", use("P.x"), "x is a Trait, so each P has its own"},
		{"Technique as an Heirloom", use("P.of"), "P.of is a Technique, so it is called"},
		{"no such Heirloom", use("P.nope"), `Lineage P has no Heirloom "nope"`},
		{"write a missing Heirloom", use("P.nope := 1"), `Lineage P has no Heirloom "nope"`},
		{"write no Lineage", use("Q.made := 1"), `no Lineage "Q" is declared`},
		{"body type", "Lineage \"P\":\n    Trait x: Int\n    Hereditary Technique \"f\" () : Int\n        \"a\"\n" + expTail, "P.f is declared to return Int, but its body gives Text"},
		{"order clash", "Lineage \"P\":\n    Trait x: Int\n    Order By: (q) -> q.x\n    Innate Technique \"order\" () : Int\n        1\n" + expTail, "cannot also be a Technique's name"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolveSrc(t, c.src)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
	if _, err := resolveSrc(t, use("P.of(1).inc(2).x + P.made")); err != nil {
		t.Fatalf("a Technique and an Heirloom from outside: %v", err)
	}
}

func TestTechniqueParseRefusals(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"member named twice", "Lineage \"P\":\n    Trait x: Int\n    Heirloom x As 1\n", `already has a member named "x"`},
		{"Heirloom without a value", "Lineage \"P\":\n    Trait x: Int\n    Heirloom n\n", "needs its starting value"},
		{"no result type", "Lineage \"P\":\n    Trait x: Int\n    Innate Technique \"f\" ()\n        1\n", "Innate Technique \"f\" needs a result type"},
		{"Order By in the Curtain", "Lineage \"P\":\n    Trait x: Int\n    Curtain:\n        Order By: (p) -> p.x\n", "lines, not \"Order\""},
		{"write a field", "Lineage \"P\":\n    Trait x: Int\n    Innate Technique \"f\" () : Int\n        self.x := 1\n", "or an Heirloom like Point.made"},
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
