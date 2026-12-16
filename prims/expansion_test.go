package prims

import (
	"strings"
	"testing"

	"domain/ast"
	"domain/lexer"
	"domain/parser"
)

const expTail = "Cursed Energy: stdin\nCursed Technique: Apply\n    Using: (s) -> length(s)\nReveal: stdout\n"

// TestExpansionRefusals pins what a Domain Expansion definition or call
// refuses and how it says so.
func TestExpansionRefusals(t *testing.T) {
	f := "Domain Expansion \"f\" (n: Int) : Int\n    n + 1\n"
	g := "Domain Expansion \"g\" (s: Text, k: Int) : Int\n    length(s) + k\n"
	use := func(stage string) string { return "Cursed Energy: stdin\n" + stage + "Reveal: stdout\n" }
	cases := []struct{ name, src, want string }{
		{"global below the first call", "Domain Expansion \"f\" (n: Int) : Int\n    n + c\n" +
			use("Cursed Technique: Apply\n    Using: (s) -> f(1)\nCursed Object: c As 3\n"), "below the first call to f at 5:"},
		{"global in a Channel", "Cursed Object: c As 3\nDomain Expansion \"f\" (n: Int) : Int\n    n + c\n" +
			use("Cursed Technique: Apply\n    Using: (s) -> f(1)\nChannel \"k\":\n    Cursed Technique: Apply\n        Using: (v) -> f(v)\nMaximum Technique: Combine\n    From: k\n    Using: (k) -> k\n"),
			`uses the global "c", so it cannot be called inside a Channel`},
		{"wrong result", "Domain Expansion \"f\" (n: Int) : Text\n    n + 1\n" + expTail, "declared to return Text, but its body gives Int"},
		{"builtin name", "Domain Expansion \"length\" (n: Int) : Int\n    n\n" + expTail, "already the expression builtin"},
		{"two words", "Domain Expansion \"my f\" (n: Int) : Int\n    n\n" + expTail, "must be one word"},
		{"defined twice", f + f + expTail, "defined twice"},
		{"global name", "Cursed Object: f As 3\n" + f + expTail, "is already a global (declared at 1:"},
		{"duplicate parameter", "Domain Expansion \"f\" (n: Int, n: Int) : Int\n    n\n" + expTail, "two parameters named"},
		{"writes a parameter", "Domain Expansion \"f\" (n: Int) : Int\n    n := n + 1\n" + expTail, "is a parameter of Domain Expansion"},
		{"argument type", f + use("Cursed Technique: Apply\n    Using: (s) -> f(s)\n"), "argument 1 (n) must be Int, got Text"},
		{"arity", f + use("Cursed Technique: Apply\n    Using: (s) -> f(1, 2)\n"), "takes 1 argument(s), got 2"},
		{"stage: unknown argument", g + use("Domain Expansion: g\n    j: 2\n"), `has no parameter "j" (it takes k:)`},
		{"stage: missing argument", g + use("Domain Expansion: g\n"), "needs a k: argument"},
		{"stage: wrong input", f + use("Domain Expansion: f\n"), "expects input of type Int, but the pipeline produced Text"},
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

// TestExpansionParseRefusals: the shape of a definition.
func TestExpansionParseRefusals(t *testing.T) {
	for src, want := range map[string]string{
		"Domain Expansion \"f\" (n: Int) : Int\n" + expTail:                                    "must be followed by an indented body",
		"Domain Expansion \"f\" (n: Int)\n    n\n" + expTail:                                   "",
		"Domain Expansion \"f\" (n: Int) : Int\n    Consider q Of (x) -> x\n    n\n" + expTail: "no pipeline value for `Consider … Of`",
		"Domain Expansion \"f\" (n: Int) : Int\n    Consider q As 2\n" + expTail:               "",
	} {
		toks, err := lexer.Lex(src)
		if err == nil {
			_, err = parser.Parse(src, toks)
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error containing %q", src, err, want)
		}
	}
}

// TestExpansionClassification: Random spreads to callers, Recursive follows
// cycles, and Memo needs both recursion and keyable, deterministic inputs.
func TestExpansionClassification(t *testing.T) {
	src := `Domain Expansion "fib" (n: Int) : Int
    if n < 2 then n else fib(n - 1) + fib(n - 2)
Domain Expansion "die" (n: Int) : Int
    random(n)
Domain Expansion "walk" (n: Int) : Int
    if n = 0 then 0 else die(6) + walk(n - 1)
Domain Expansion "sq" (n: Int) : Int
    n * n
Domain Expansion "fsum" (xs: List<Float>) : Float
    if length(xs) = 0 then 0.0 else first(xs) + fsum(drop(xs, 1))
Domain Expansion "a" (s: Text, n: Int) : Int
    if n = 0 then length(s) else b(s, n - 1)
Domain Expansion "b" (s: Text, n: Int) : Int
    1 + a(s, n)
Domain Expansion "fixed" (n: Int) : Int
    if n = 0 then k else fixed(n - 1)
Domain Expansion "cnt" (n: Int) : Int
    if n = 0 then laps else cnt(n - 1) also laps := laps + 1
Domain Expansion "tally" (n: Int) : Int
    cnt(n) + 1
Cursed Object: k As 3
Cursed Object: laps As 0
` + expTail
	toks, err := lexer.Lex(src)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := parser.Parse(src, toks)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(prog); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, d := range prog.Expansions {
		var flags []string
		for _, f := range []struct {
			on   bool
			name string
		}{{d.Random, "random"}, {d.Global != "", "global"}, {d.Recursive, "recursive"}, {d.Memo, "memo"}} {
			if f.on {
				flags = append(flags, f.name)
			}
		}
		got[d.Name] = strings.Join(flags, ",")
	}
	want := map[string]string{
		"fib": "recursive,memo", "die": "random", "walk": "random,recursive", "sq": "",
		"fsum": "recursive", "a": "recursive,memo", "b": "recursive,memo",
		"fixed": "recursive,memo", "cnt": "global,recursive", "tally": "global",
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: got %q, want %q", name, got[name], w)
		}
	}
	var call *ast.CallExpr
	ast.Visit(prog.Expansions[0].Linked, func(e ast.Expr) bool {
		if c, ok := e.(*ast.CallExpr); ok && c.Expansion != nil {
			call = c
		}
		return call == nil
	})
	if call == nil || call.Expansion != prog.Expansions[0] {
		t.Errorf("fib's body does not link its calls to itself")
	}
}
