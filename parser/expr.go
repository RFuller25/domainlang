package parser

import (
	"domain/ast"
	"domain/token"
)

// Binding powers for the Pratt expression parser. Higher binds tighter.
const (
	bpNone   = 0
	bpAssign = 2 // x := e   (right-associative, and looser than every operator,
	//                          so `x := a + b` writes the sum and `x := y := 3`
	//                          writes 3 to both)
	bpOr  = 4 // or
	bpAnd = 6 // and
	bpNot = 8 // ikke x   (tighter than `and`, looser than a comparison,
	//                          so `ikke a = b` reads as `ikke (a = b)`)
	bpCompare = 10 // = < > <= >=
	bpSum     = 20 // + -
	bpProduct = 30 // * / %
	bpUnary   = 40 // -x
	bpCall    = 50 // f(...) and x.field
)

// infixOp inspects the current token as a possible infix operator, returning
// the operator kind and its binding power. It rewrites IDENT "and"/"or" into
// the AND/OR kinds so logical connectives need no lexer changes.
func (p *parser) infixOp() (token.Kind, int) {
	t := p.cur()
	switch t.Kind {
	case token.ASSIGN:
		return t.Kind, bpAssign
	case token.EQ, token.LT, token.GT, token.LE, token.GE:
		return t.Kind, bpCompare
	case token.PLUS, token.MINUS:
		return t.Kind, bpSum
	case token.STAR, token.SLASH, token.PERCENT:
		return t.Kind, bpProduct
	case token.IDENT:
		switch t.Literal {
		case "and":
			return token.AND, bpAnd
		case "or":
			return token.OR, bpOr
		}
	}
	return token.ILLEGAL, bpNone
}

// parseTopExpr parses an expression in a position where an `also` list is
// unambiguous — a lambda body, a `Consider … As` value, or the inside of a
// parenthesis. Everywhere else (a call's argument list) the clause commas
// would be indistinguishable from the argument commas, so `also` is refused
// there with a message asking for the parentheses that settle it.
func (p *parser) parseTopExpr() (ast.Expr, error) {
	body, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	if !p.atWord("also") {
		return body, nil
	}
	alsoTok := p.advance()
	var clauses []ast.Expr
	for {
		c, err := p.parseExpr(0)
		if err != nil {
			return nil, err
		}
		clauses = append(clauses, c)
		if p.cur().Kind != token.COMMA {
			break
		}
		p.advance()
	}
	// A second `also` at the same level has no reading that is not a guess:
	// the clause list is already open and commas continue it.
	if p.atWord("also") {
		return nil, p.errf("this `also` list is already open; write `(a also b) also c` to nest one inside another")
	}
	return &ast.AlsoExpr{Body: body, Clauses: clauses, Pos: alsoTok.Pos}, nil
}

// atWord reports whether the current token is the contextual keyword w.
func (p *parser) atWord(w string) bool {
	t := p.cur()
	return t.Kind == token.IDENT && t.Literal == w
}

// parseExpr is a precedence-climbing parser for the plain expression layer.
func (p *parser) parseExpr(minBP int) (ast.Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		opKind, bp := p.infixOp()
		if bp == bpNone || bp < minBP {
			break
		}
		// `a + b + c + …` is left-associative, so each operator hangs the whole
		// expression so far off the left of a new node: the loop is flat but the
		// tree it builds is not, and it is the tree every later walk recurses
		// over. So a chain costs the same depth a nest does. The levels are
		// released when this expression is finished and handed back, which is
		// what keeps sibling chains from adding up.
		if err := p.enter(); err != nil {
			return nil, err
		}
		defer p.leave()

		opPos := p.cur().Pos
		p.advance() // consume the operator (or the and/or IDENT)
		if opKind == token.ASSIGN {
			// Right-associative, and the target is a name rather than an
			// arbitrary expression: Domain has no lvalues, only bindings.
			// `Point.made :=` writes an Heirloom, the global "Point.made".
			name := ""
			switch l := left.(type) {
			case *ast.Ident:
				name = l.Name
			case *ast.FieldAccess:
				if id, ok := l.Target.(*ast.Ident); ok && isUpper(id.Name) {
					name = id.Name + "." + l.Field
				}
			}
			if name == "" {
				return nil, &Error{Pos: opPos, Msg: "the left side of := must be a name, or an Heirloom like Point.made"}
			}
			right, err := p.parseExpr(bp)
			if err != nil {
				return nil, err
			}
			left = &ast.AssignExpr{Name: name, Value: right, Pos: opPos}
			continue
		}
		right, err := p.parseExpr(bp + 1) // left-associative
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Op: opKind, Left: left, Right: right, Pos: opPos}
	}
	return left, nil
}

func (p *parser) parseUnary() (ast.Expr, error) {
	// Every nested expression — a parenthesis, a call argument, an operand —
	// reaches its operand through here, so this is where expression nesting is
	// counted (see maxNestDepth).
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()

	// `ikke` is prefix negation. Like `and`/`or` it arrives as an IDENT and is
	// rewritten here, so it stays a legal identifier anywhere else. Its operand
	// is parsed at bpNot, which pulls in a whole comparison (`ikke a = b`) but
	// stops at `and`, so `ikke a and b` is `(ikke a) and b`.
	if t := p.cur(); t.Kind == token.IDENT && t.Literal == "ikke" {
		opTok := p.advance()
		x, err := p.parseExpr(bpNot)
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Op: token.NOT, X: x, Pos: opTok.Pos}, nil
	}
	if p.cur().Kind == token.MINUS {
		opTok := p.advance()
		// A MINUS immediately followed by INT is folded into a single signed
		// IntLit here, rather than UnaryExpr{MINUS, IntLit}: math.MinInt64 has
		// no positive int64 representation, so an intermediate unsigned IntLit
		// could never hold its magnitude (see parseNegInt).
		if p.cur().Kind == token.INT {
			intTok := p.cur()
			n, err := parseNegInt(intTok)
			if err != nil {
				return nil, err
			}
			p.advance()
			return &ast.IntLit{Value: n, Pos: opTok.Pos}, nil
		}
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{Op: opTok.Kind, X: x, Pos: opTok.Pos}, nil
	}
	return p.parsePostfix()
}

// parsePostfix handles field access (x.field) and calls (f(args)).
func (p *parser) parsePostfix() (ast.Expr, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		k := p.cur().Kind
		if k != token.DOT && k != token.LPAREN {
			return expr, nil
		}
		// `a.b.c…` and `f(x)(y)…` chain to the left the same way an operator
		// chain does, so they are counted the same way.
		if err := p.enter(); err != nil {
			return nil, err
		}
		defer p.leave()

		switch k {
		case token.DOT:
			dot := p.advance()
			field, err := p.expect(token.IDENT)
			if err != nil {
				return nil, err
			}
			expr = &ast.FieldAccess{Target: expr, Field: field.Literal, Pos: dot.Pos}
		case token.LPAREN:
			lp := p.advance()
			var args []ast.Expr
			if p.cur().Kind != token.RPAREN {
				for {
					a, err := p.parseExpr(0)
					if err != nil {
						return nil, err
					}
					if p.atWord("also") {
						return nil, p.errf("an `also` list inside a call's arguments is ambiguous " +
							"with the argument commas; parenthesize it: f((a also b), c)")
					}
					args = append(args, a)
					if p.cur().Kind == token.COMMA {
						p.advance()
						continue
					}
					break
				}
			}
			if _, err := p.expect(token.RPAREN); err != nil {
				return nil, err
			}
			expr = &ast.CallExpr{Fn: expr, Args: args, Pos: lp.Pos}
		}
	}
}

func (p *parser) parsePrimary() (ast.Expr, error) {
	t := p.cur()
	switch t.Kind {
	case token.INT:
		n, err := parseInt(t)
		if err != nil {
			return nil, err
		}
		p.advance()
		return &ast.IntLit{Value: n, Pos: t.Pos}, nil
	case token.FLOAT:
		f, err := parseFloat(t)
		if err != nil {
			return nil, err
		}
		p.advance()
		return &ast.FloatLit{Value: f, Pos: t.Pos}, nil
	case token.STRING:
		p.advance()
		return &ast.StringLit{Value: t.Literal, Pos: t.Pos}, nil
	case token.IDENT:
		if t.Literal == "if" {
			return p.parseCond()
		}
		if t.Literal == "consider" {
			return p.parseLet()
		}
		p.advance()
		id := &ast.Ident{Name: t.Literal, Pos: t.Pos}
		if p.cur().Kind == token.LBRACE && isUpper(t.Literal) {
			return p.parseIncarnation(id)
		}
		return id, nil
	case token.LPAREN:
		p.advance()
		// A parenthesis is one of the positions where an `also` list reads
		// unambiguously — the closing paren ends it — and it is the spelling
		// that puts one inside a larger expression.
		inner, err := p.parseTopExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(token.RPAREN); err != nil {
			return nil, err
		}
		return inner, nil
	case token.LBRACE:
		return p.parseRecordLit()
	default:
		if k := t.Kind; (k == token.DEDENT || k == token.NEWLINE || k == token.EOF) && p.pos > 0 {
			// The line ended mid-expression: point at where it stopped, not at
			// the next line, and say what is missing.
			last := p.toks[p.pos-1]
			for i := p.pos - 1; i > 0 && (last.Kind == token.NEWLINE || last.Kind == token.DEDENT || last.Kind == token.INDENT); i-- {
				last = p.toks[i-1]
			}
			e := p.errRanOutf("the expression ends after %q; a value should follow", last.Literal)
			e.(*Error).Pos = last.Pos
			return nil, e
		}
		return nil, p.errRanOutf("unexpected %s in expression", t)
	}
}

// parseIncarnation parses `Point{r: 1, c: 2}`: the record literal, with the
// Lineage's name as the call's Fn until the resolver checks it against the
// Lineage and makes it a record call. `Point{}` is allowed, for a Lineage
// whose every Trait has a default.
func (p *parser) parseIncarnation(name *ast.Ident) (ast.Expr, error) {
	if p.peek().Kind == token.RBRACE {
		p.advance()
		p.advance()
		return &ast.CallExpr{Fn: name, Braced: true, Pos: name.Pos}, nil
	}
	e, err := p.parseRecordLit()
	if err != nil {
		return nil, err
	}
	c := e.(*ast.CallExpr)
	c.Fn, c.Pos = name, name.Pos
	return c, nil
}

func isUpper(s string) bool { return s != "" && s[0] >= 'A' && s[0] <= 'Z' }

// parseRecordLit parses `{a: 1, b: x}` and returns the `record("a", 1, "b", x)`
// call it stands for, flagged Braced so `domain fmt` writes it back as braces.
//
// Field names are bare identifiers rather than expressions because the result
// *type* depends on them: recordType (typecheck) reads them off the call as
// string literals, exactly as it does for a hand-written record(). The literal
// inherits that rule rather than inventing a looser one.
func (p *parser) parseRecordLit() (ast.Expr, error) {
	// A record literal nests like any other expression ({a: {b: 1}}), so it
	// takes a depth level the way parseTypeExpr and parseExpr do.
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()

	open := p.advance() // {

	if p.cur().Kind == token.RBRACE {
		return nil, p.errf("an empty record has no fields; write at least one, e.g. {n: 0}")
	}

	var args []ast.Expr
	seen := map[string]token.Position{}
	for {
		name := p.cur()
		if name.Kind != token.IDENT {
			// The one place `{` could mean something else. Sets and maps are
			// rendered with braces (ir.FormatValue) and are the obvious next
			// thing to want to write, so the reservation is explicit rather
			// than left to a generic "expected IDENT" to explain.
			return nil, p.errRanOutf("{ starts a record literal, so it needs a field name: {name: value}. " +
				"Braces are not (yet) map or set literals — write tomap(...) or toset(...) for those")
		}
		p.advance()
		if _, err := p.expect(token.COLON); err != nil {
			return nil, p.errf("record field %q needs a colon before its value: {%s: value}", name.Literal, name.Literal)
		}
		if at, dup := seen[name.Literal]; dup {
			return nil, p.errf("record has a duplicate field %q; it was already given at %s", name.Literal, at)
		}
		seen[name.Literal] = name.Pos

		// The value is parsed at bpNone so an operator expression reads whole,
		// but *not* through parseTopExpr: a bare `also` list here would make
		// its clause commas indistinguishable from the field commas, which is
		// the same ambiguity a call's argument list refuses it for.
		val, err := p.parseExpr(bpNone)
		if err != nil {
			return nil, err
		}
		args = append(args, &ast.StringLit{Value: name.Literal, Pos: name.Pos}, val)

		if p.cur().Kind == token.COMMA {
			p.advance()
			if p.cur().Kind == token.RBRACE {
				return nil, p.errf("a record literal has no trailing comma; remove it or add another field")
			}
			continue
		}
		break
	}
	if p.cur().Kind != token.RBRACE {
		return nil, p.errRanOutf("expected , or } in the record literal opened at %s, got %s", open.Pos, p.cur())
	}
	p.advance() // }

	return &ast.CallExpr{
		Fn:     &ast.Ident{Name: "record", Pos: open.Pos},
		Args:   args,
		Pos:    open.Pos,
		Braced: true,
	}, nil
}

// parseCond parses `if cond then a else b`. The keywords are contextual
// (plain IDENTs), so no lexer change is needed; the arms extend as far right
// as possible (`if c then a else b + 1` puts `b + 1` in the else arm).
func (p *parser) parseCond() (ast.Expr, error) {
	ifTok := p.advance() // the "if" IDENT
	cond, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	if err := p.expectWord("then"); err != nil {
		return nil, err
	}
	thenE, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	if err := p.expectWord("else"); err != nil {
		return nil, err
	}
	elseE, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	return &ast.CondExpr{Cond: cond, Then: thenE, Else: elseE, Pos: ifTok.Pos}, nil
}

// parseLet parses `consider NAME as VALUE in BODY`. Like `if`, the keywords
// are contextual IDENTs, so `consider` stays usable as an ordinary name. The
// body extends as far right as possible, and bindings nest:
// `consider a as 1 in consider b as 2 in a + b`.
func (p *parser) parseLet() (ast.Expr, error) {
	letTok := p.advance() // the "consider" IDENT
	nameTok := p.cur()
	if nameTok.Kind != token.IDENT {
		return nil, p.errf("expected a name after \"consider\", got %s", nameTok)
	}
	// Reject the keywords outright: `consider as ...` is a missing name, and
	// saying so beats a confusing failure further along.
	switch nameTok.Literal {
	case "as", "in", "if", "then", "else", "consider", "also":
		return nil, p.errf("expected a name after \"consider\", got the keyword %q", nameTok.Literal)
	}
	p.advance()
	if err := p.expectWordIn("as", "consider binding"); err != nil {
		return nil, err
	}
	value, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	if err := p.expectWordIn("in", "consider binding"); err != nil {
		return nil, err
	}
	body, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	return &ast.LetExpr{Name: nameTok.Literal, Value: value, Body: body, Pos: letTok.Pos}, nil
}

// expectWord consumes an IDENT with the exact literal, or errors.
func (p *parser) expectWord(word string) error {
	return p.expectWordIn(word, "conditional expression")
}

func (p *parser) expectWordIn(word, ctx string) error {
	t := p.cur()
	if t.Kind != token.IDENT || t.Literal != word {
		return p.errf("expected %q in %s, got %s", word, ctx, t)
	}
	p.advance()
	return nil
}
