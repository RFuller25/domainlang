package lsp

import "testing"

const expProgram = `Domain Expansion "ways" (n: Int) : Int
    Consider k As 2
    if n < k then 1 else ways(n - 1) + ways(n - 2)
Cursed Energy: input.txt
Cursed Technique: Apply
    Using: (n) -> ways(n)
Reveal: stdout
`

func TestSymbolsIndexExpansions(t *testing.T) {
	a := Analyze("prog.domain", expProgram)
	for _, c := range []struct {
		line       int
		word, kind string
		decl       int
	}{
		{6, "ways", KindExp, 1},
		{3, "ways", KindExp, 1},
		{3, "n", KindExpArg, 1},
		{3, "k", KindBinding, 2},
		{6, "n", KindLambda, 6},
	} {
		s, ok := a.SymbolAt(c.line, col(t, expProgram, c.line, c.word))
		if !ok || s.Kind != c.kind || s.Pos.Line != c.decl {
			t.Errorf("line %d %q: got %+v (found %v), want %s declared on line %d", c.line, c.word, s, ok, c.kind, c.decl)
		}
	}
	if s, _ := a.SymbolAt(6, col(t, expProgram, 6, "ways")); s.Type != "(n: Int) : Int" {
		t.Errorf("signature = %q", s.Type)
	}
}

func TestSymbolsIndexLineages(t *testing.T) {
	src := `Lineage "Cell":
    Trait r: Int
    Trait c: Int As 0
Cursed Energy: input.txt
Cursed Technique: Apply
    Using: (n) -> Cell{r: n}
Reveal: stdout
`
	a := Analyze("prog.domain", src)
	s, ok := a.SymbolAt(6, col(t, src, 6, "Cell"))
	if !ok || s.Kind != KindLineage || s.Pos.Line != 1 || s.Type != "{r: Int, c: Int}" {
		t.Errorf("Cell: got %+v (found %v)", s, ok)
	}
}

// TestSymbolsIndexTechniques: a Technique's `self` and parameters are in scope
// in its body, and only there.
func TestSymbolsIndexTechniques(t *testing.T) {
	src := `Lineage "Cell":
    Trait r: Int
    Innate Technique "up" (k: Int) : Cell
        with(self, "r", self.r - k)
Cursed Energy: input.txt
Cursed Technique: Apply
    Using: (n) -> Cell{r: n}.up(1)
Reveal: stdout
`
	a := Analyze("prog.domain", src)
	if s, ok := a.SymbolAt(4, col(t, src, 4, "self")); !ok || s.Kind != KindExpArg || s.Type != "Cell" {
		t.Errorf("self: got %+v (found %v)", s, ok)
	}
	if s, ok := a.SymbolAt(4, col(t, src, 4, "k")); !ok || s.Kind != KindExpArg || s.Type != "Int" {
		t.Errorf("k: got %+v (found %v)", s, ok)
	}
	if s, ok := a.SymbolAt(7, col(t, src, 7, "n")); ok && s.Kind == KindExpArg {
		t.Errorf("a Technique's parameter leaked out of its body: %+v", s)
	}
}
