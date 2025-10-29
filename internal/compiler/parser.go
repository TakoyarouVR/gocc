package compiler

import (
	"log"
)

type Parser struct {
	token  *Token
	Codes  []*Node
	locals *LVar
}

type LVar struct {
	next   *LVar
	name   string
	offset int
}

func (p *Parser) Parse() {
	i := 0
	p.locals = &LVar{
		nil, "", 0,
	}
	p.Codes = make([]*Node, 1000)
	for {
		if p.atEof() {
			break
		}
		p.Codes[i] = p.stmt()
		i += 1
	}
	p.Codes[i] = nil
}

func (p *Parser) SetToken(t *Token) {
	p.token = t
}

func (p *Parser) atEof() bool {
	return p.token.kind == TK_EOF
}

func (p *Parser) consume(op string) bool {
	if p.token.chr != op {
		return false
	}

	p.token = p.token.next
	return true
}

func (p *Parser) expectNumber() int {
	if p.token.kind != TK_NUM {
		log.Fatalf("Error! Not a number! Found %v", p.token.kind)
	}
	val := p.token.val
	p.token = p.token.next
	return val
}

func (p *Parser) expect(op string) {
	if p.token.chr != op || p.token.kind != TK_RESERVED {
		log.Fatalf("Unexpected Token when calling expect, found %v", p.token)
	}
	p.token = p.token.next
}

func (p *Parser) consumeIdent() *Token {
	if p.token.kind != TK_IDENT {
		return nil
	}

	t := p.token
	p.token = p.token.next

	return t
}

func (p *Parser) expr() *Node {
	n := p.assign()
	return n
}

func (p *Parser) primary() *Node {
	if p.consume("(") {
		n := p.expr()
		p.expect(")")
		return n
	}

	t := p.consumeIdent()
	if t != nil {

		//関数
		if p.consume("(") {
			n := newNode(ND_FUNC, nil, nil)
			n.name = t.chr
			if !(p.consume(")")) {
				i := 0
				//6個以上はレジスタに入らない、本来はスタックに
				args := make([]*Node, 6)
				n.args = args

				for {
					a := p.expr()
					n.args[i] = a
					i += 1
					if !p.consume(",") {
						break
					}
				}
				p.expect(")")
			}
			return n
		} else {
			//変数
			l := p.findLVar(t.chr)
			n := newNode(ND_LVAR, nil, nil)

			if l != nil {
				n.offset = l.offset
			} else {
				v := new(LVar)
				v.next = p.locals
				v.name = t.chr
				v.offset = p.locals.offset + 8
				n.offset = v.offset
				p.locals = v
			}
			return n
		}
	}

	//数字
	val := p.expectNumber()
	return newNodeNum(val)
}

func (p *Parser) unary() *Node {
	if p.consume("+") {
		return p.primary()
	}

	if p.consume("-") {
		return newNode(ND_SUB, newNodeNum(0), p.primary())
	}
	return p.primary()
}

func (p *Parser) mul() *Node {
	n := p.unary()
	for {
		if p.consume("*") {
			n = newNode(ND_MUL, n, p.unary())
		} else if p.consume("/") {
			n = newNode(ND_DIV, n, p.unary())
		} else {
			return n
		}
	}
}

func (p *Parser) eq() *Node {
	n := p.rel()
	for {
		if p.consume("==") {
			n = newNode(ND_EQ, n, p.rel())
		} else if p.consume("!=") {
			n = newNode(ND_NEQ, n, p.rel())
		} else {
			return n
		}
	}
}

func (p *Parser) rel() *Node {
	n := p.add()
	for {
		if p.consume("<") {
			n = newNode(ND_LT, n, p.add())
		} else if p.consume("<=") {
			n = newNode(ND_LTE, n, p.add())
		} else if p.consume(">") {
			n = newNode(ND_LT, p.add(), n)
		} else if p.consume(">=") {
			n = newNode(ND_LTE, p.add(), n)
		} else {
			return n
		}
	}
}

func (p *Parser) add() *Node {
	n := p.mul()
	for {
		if p.consume("+") {
			n = newNode(ND_ADD, n, p.mul())
		} else if p.consume("-") {
			n = newNode(ND_SUB, n, p.mul())
		} else {
			return n
		}
	}
}

func (p *Parser) stmt() *Node {
	n := &Node{}
	if p.consume("return") {
		n = newNode(ND_RETURN, nil, nil)
		n.lhs = p.expr()
		p.expect(";")
		return n
	} else if p.consume("if") {
		p.expect("(")
		n = newNode(ND_IF, nil, nil)
		n.lhs = p.expr()
		p.expect(")")
		ifStmt := p.stmt()

		if p.consume("else") {
			n.rhs = newNode(ND_ELSE, nil, nil)
			elseStmt := p.stmt()
			n.rhs.lhs = ifStmt
			n.rhs.rhs = elseStmt
		} else {
			n.rhs = ifStmt
		}
		return n
	} else if p.consume("while") {
		p.expect("(")
		n = newNode(ND_WHILE, nil, nil)
		n.lhs = p.expr()
		p.expect(")")
		n.rhs = p.stmt()
		return n
	} else if p.consume("for") {
		p.expect("(")
		n = newNode(ND_FOR, nil, nil)
		if p.token.chr != ";" {
			n.forInit = p.expr()
		}
		p.expect(";")

		if p.token.chr != ";" {
			n.lhs = p.expr()
		}
		p.expect(";")

		if p.token.chr != ";" {
			n.forUpdate = p.expr()
		}
		p.expect(")")
		n.rhs = p.stmt()
		return n
	} else if p.consume("{") {
		n = newNode(ND_BLOCK, nil, nil)
		n.stmts = make([]*Node, 1000)
		i := 0
		for {
			if p.consume("}") {
				break
			}
			s := p.stmt()
			n.stmts[i] = s
		}
		return n
	}
	n = p.expr()
	p.expect(";")
	return n
}

func (p *Parser) assign() *Node {
	n := p.eq()
	if p.consume("=") {
		n = newNode(ND_ASSIGN, n, p.assign())
	}
	return n
}

func (p *Parser) findLVar(name string) *LVar {
	l := p.locals
	for {
		if l == nil {
			return nil
		}

		if l.name == name {
			return l
		} else {
			l = l.next
		}
	}
}
