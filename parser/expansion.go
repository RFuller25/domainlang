package parser

import (
	"domain/ast"
	"domain/token"
)

func (p *parser) expansionDefAhead() bool {
	return p.pos+2 < len(p.toks) && isWord(p.cur(), "domain") &&
		isWord(p.peek(), "expansion") && p.toks[p.pos+2].Kind == token.STRING
}

// parseExpansionDef parses
//
//	Domain Expansion "name" (p: T, …) : R
//	    Consider k As …        # any number, optional
//	    <one expression, across as many lines as it needs>
//
// The expression's lines are joined into one logical line, so an
// `if … then … else` chain can be laid out one arm per line with no
// continuation marks.
func (p *parser) parseExpansionDef() (*ast.ExpansionDef, error) {
	def := &ast.ExpansionDef{Pos: p.cur().Pos}
	p.advance()
	p.advance()
	def.Name = p.advance().Literal
	return def, p.parseExpansionRest(def, "Domain Expansion", def.Name)
}

// parseExpansionRest parses what follows a definition's name: the parameters,
// the result type and the indented body. kind and name are as written, for
// messages.
func (p *parser) parseExpansionRest(def *ast.ExpansionDef, kind, name string) error {
	params, err := p.parseParamsOpt()
	if err != nil {
		return err
	}
	def.Params = append(def.Params, params...)
	if p.cur().Kind != token.COLON {
		return p.errf("%s %q needs a result type, e.g. `%s %q (n: Int) : Int`", kind, name, kind, name)
	}
	p.advance()
	if def.Result, err = p.parseTypeExpr(false); err != nil {
		return err
	}
	if _, err := p.expect(token.NEWLINE); err != nil {
		return err
	}
	if p.cur().Kind != token.INDENT {
		return p.errBlockf("%s %q must be followed by an indented body", kind, name)
	}
	p.advance()
	for p.skipNewlines(); ; p.skipNewlines() {
		// Capitalized `Consider` is a binding line; lower-case `consider`
		// opens the body's own `consider … in` expression.
		prep, ok := p.bindingLine()
		if !ok || p.cur().Literal != "Consider" {
			break
		}
		if prep == "Of" {
			return p.errf("a %s has no pipeline value for `Consider … Of` to read; use `Consider … As`", kind)
		}
		b, err := p.parseBinding(prep)
		if err != nil {
			return err
		}
		def.Binds = append(def.Binds, b)
	}
	if p.cur().Kind == token.DEDENT {
		return p.errf("%s %q needs an expression after its Consider lines", kind, name)
	}
	p.joinBlockRest()
	if def.Body, err = p.parseTopExpr(); err != nil {
		return err
	}
	if p.cur().Kind != token.DEDENT {
		return p.errf("a %s body is one expression; unexpected %s", kind, p.cur())
	}
	p.advance()
	return nil
}

// joinBlockRest drops every layout token from the cursor to the DEDENT that
// closes the current block, leaving that DEDENT, so the rest of the block
// parses as one line.
func (p *parser) joinBlockRest() {
	depth, kept := 1, p.toks[:p.pos:p.pos]
	for i := p.pos; i < len(p.toks); i++ {
		t := p.toks[i]
		switch t.Kind {
		case token.INDENT:
			depth++
			continue
		case token.NEWLINE:
			continue
		case token.DEDENT:
			if depth--; depth > 0 {
				continue
			}
			p.toks = append(kept, p.toks[i:]...)
			return
		}
		kept = append(kept, t)
	}
}
