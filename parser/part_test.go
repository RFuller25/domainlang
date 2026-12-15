package parser

import (
	"strings"
	"testing"

	"domain/lexer"
)

// A Part takes a quoted label. A word or a number where the label goes is
// refused with a message that says so, and a Part with no body names itself.
func TestParsePartRefusals(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"a word, not a label", "Part World:\n    Reveal: stdout\n", "quoted label"},
		{"a number, not a label", "Part 120:\n    Reveal: stdout\n", "quoted label"},
		{"no colon", "Part \"1\"\n    Reveal: stdout\n", "expected"},
		{"no body, named in the message", "Part \"1\":\n", `Part "1"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			toks, err := lexer.Lex(c.src)
			if err != nil {
				t.Fatalf("lex: %v", err)
			}
			_, err = Parse(c.src, toks)
			if err == nil {
				t.Fatalf("expected an error")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want it to mention %q", err, c.want)
			}
		})
	}
}

// `Innate Domain:` names the kind of program this is and is hoisted like a
// Shikigami definition, so where it sits in the file does not matter.
func TestParseScopeDeclaration(t *testing.T) {
	prog := parse(t, "Cursed Energy: stdin\nInnate Domain: Advent of Code\nReveal: stdout\n")
	if prog.Scope == nil {
		t.Fatalf("no scope declared")
	}
	if prog.Scope.Name != "Advent of Code" {
		t.Errorf("scope = %q, want %q", prog.Scope.Name, "Advent of Code")
	}
	if len(prog.Statements) != 2 {
		t.Errorf("got %d statements, want 2 — the declaration is hoisted", len(prog.Statements))
	}
}

// A program has one kind. A second declaration names where the first was
// rather than letting the last line quietly win.
func TestParseSecondScopeIsAnError(t *testing.T) {
	src := "Innate Domain: Advent of Code\nInnate Domain: Advent of Code\nReveal: stdout\n"
	toks, err := lexer.Lex(src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	if _, err = Parse(src, toks); err == nil {
		t.Fatal("expected an error")
	} else if !strings.Contains(err.Error(), "already declared") {
		t.Errorf("error = %v, want it to say the scope is already declared", err)
	}
}

// A library is imported with its own keyword now, and the error for a bare
// one names that keyword rather than the scope declaration.
func TestParseInheritedTechnique(t *testing.T) {
	prog := parse(t, "Inherited Technique: aoc\nCursed Energy: stdin\nReveal: stdout\n")
	if len(prog.Imports) != 1 || prog.Imports[0].Target != "aoc" {
		t.Fatalf("imports = %+v, want one targeting aoc", prog.Imports)
	}
	if prog.Scope != nil {
		t.Errorf("scope = %+v, want none — an import is not a scope", prog.Scope)
	}

	src := "Inherited Technique:\nReveal: stdout\n"
	toks, _ := lexer.Lex(src)
	if _, err := Parse(src, toks); err == nil {
		t.Fatal("expected an error")
	} else if !strings.Contains(err.Error(), "Inherited Technique needs a library name") {
		t.Errorf("error = %v, want it to name the keyword", err)
	}
}

// A bare `Part:` is not a Part at all as far as the parser is concerned: it
// is an ordinary keyword statement with no operation, which is what
// resolution reports it as. Pinned here because parsePart's dispatch is what
// guarantees it.
func TestBarePartStaysAKeywordStatement(t *testing.T) {
	prog := parse(t, "Part:\n")
	if len(prog.Statements) != 1 {
		t.Fatalf("got %d statements, want 1", len(prog.Statements))
	}
	stmt := prog.Statements[0]
	if stmt.Keyword != "Part" || stmt.PartName != "" {
		t.Errorf("statement = %+v, want a bare Part keyword with no label", stmt)
	}
}
