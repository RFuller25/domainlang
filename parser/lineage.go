package parser

import (
	"strconv"

	"domain/ast"
	"domain/token"
)

func (p *parser) lineageDefAhead() bool {
	return p.cur().Kind == token.IDENT && p.cur().Literal == "Lineage" && p.peek().Kind == token.STRING
}

// parseLineageDef parses
//
//	Lineage "Point":
//	    Trait r: Int
//	    Trait c: Int As 0               # a default
//	    Order By: (p) -> tuple(p.r, p.c)
//	    Heirloom made As 0              # a class variable, Point.made
//	    Innate Technique "step" (d: Text) : Point       # a method: self
//	        with(self, "r", self.r + 1)
//	    Hereditary Technique "origin" () : Point        # a class method
//	        Point{r: 0, c: 0}
//	    Curtain:                        # members only Point's own Techniques see
//	        Trait seen: Int As 0
func (p *parser) parseLineageDef() (*ast.LineageDef, error) {
	def := &ast.LineageDef{Pos: p.cur().Pos}
	p.advance()
	def.Name = p.advance().Literal
	if err := p.parseLineageBlock(def, false); err != nil {
		return nil, err
	}
	if len(def.Traits) == 0 {
		return nil, p.errf("Lineage %q needs at least one Trait", def.Name)
	}
	return def, nil
}

// parseLineageBlock parses `:`, a newline and the indented members after it,
// the Lineage's own or its Curtain's.
func (p *parser) parseLineageBlock(def *ast.LineageDef, private bool) error {
	what := "Lineage " + strconv.Quote(def.Name)
	if private {
		what = "Curtain:"
	}
	if _, err := p.expect(token.COLON); err != nil {
		return err
	}
	if _, err := p.expect(token.NEWLINE); err != nil {
		return err
	}
	if p.cur().Kind != token.INDENT {
		return p.errBlockf("%s must be followed by its indented members", what)
	}
	p.advance()
	for p.skipNewlines(); p.cur().Kind != token.DEDENT && p.cur().Kind != token.EOF; p.skipNewlines() {
		block, err := p.parseLineageMember(def, private)
		if err != nil {
			return err
		}
		if !block && p.cur().Kind != token.DEDENT {
			if _, err := p.expect(token.NEWLINE); err != nil {
				return err
			}
		}
	}
	if p.cur().Kind == token.DEDENT {
		p.advance()
	}
	return nil
}

// parseLineageMember parses one member line; block reports that it ended with
// an indented block, whose DEDENT it consumed.
func (p *parser) parseLineageMember(def *ast.LineageDef, private bool) (block bool, err error) {
	at := p.cur()
	taken := func(name string) error {
		if def.Trait(name) != nil || def.Heirloom(name) != nil || def.Technique(name) != nil {
			return p.errf("Lineage %q already has a member named %q", def.Name, name)
		}
		return nil
	}
	switch {
	case isWord(at, "trait") && p.peek().Kind == token.IDENT:
		p.advance()
		t := &ast.TraitDef{Name: p.advance().Literal, Private: private, Pos: at.Pos}
		if err := taken(t.Name); err != nil {
			return false, err
		}
		if _, err := p.expect(token.COLON); err != nil {
			return false, err
		}
		if t.Type, err = p.parseTypeExpr(false); err != nil {
			return false, err
		}
		if isWord(p.cur(), "as") {
			p.advance()
			if t.Default, err = p.parseTopExpr(); err != nil {
				return false, err
			}
		}
		def.Traits = append(def.Traits, t)
	case isWord(at, "heirloom") && p.peek().Kind == token.IDENT:
		p.advance()
		h := &ast.HeirloomDef{Name: p.advance().Literal, Private: private, Pos: at.Pos}
		if err := taken(h.Name); err != nil {
			return false, err
		}
		if !isWord(p.cur(), "as") {
			return false, p.errf("an Heirloom needs its starting value: `Heirloom %s As 0`", h.Name)
		}
		p.advance()
		if h.Value, err = p.parseTopExpr(); err != nil {
			return false, err
		}
		def.Heirlooms = append(def.Heirlooms, h)
	case (isWord(at, "innate") || isWord(at, "hereditary")) && isWord(p.peek(), "technique"):
		kind := "Hereditary Technique"
		if isWord(at, "innate") {
			kind = "Innate Technique"
		}
		p.advance()
		p.advance()
		nt, err := p.expect(token.STRING)
		if err != nil {
			return false, err
		}
		if err := taken(nt.Literal); err != nil {
			return false, err
		}
		t := &ast.ExpansionDef{Name: def.Name + "." + nt.Literal, Owner: def, Kind: kind, Private: private, Pos: at.Pos}
		if t.Innate() {
			t.Params = []ast.Param{{Name: "self", Type: &ast.TypeExpr{Name: def.Name, Pos: at.Pos}, Pos: at.Pos}}
		}
		if err := p.parseExpansionRest(t, kind, nt.Literal); err != nil {
			return false, err
		}
		def.Techniques = append(def.Techniques, t)
		return true, nil
	case isWord(at, "curtain") && p.peek().Kind == token.COLON && !private:
		p.advance()
		return true, p.parseLineageBlock(def, true)
	case isWord(at, "order") && isWord(p.peek(), "by") && !private:
		if def.Order != nil {
			return false, p.errf("Lineage %q has two Order By lines", def.Name)
		}
		p.advance()
		p.advance()
		if _, err := p.expect(token.COLON); err != nil {
			return false, err
		}
		if def.Order, err = p.parseLambda(); err != nil {
			return false, err
		}
	default:
		return false, p.errf("a Lineage holds Trait, Heirloom, Innate Technique, Hereditary Technique, Order By and Curtain: lines, not %q", at.Literal)
	}
	return false, nil
}
