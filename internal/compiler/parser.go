package compiler

import (
	"log"
)

type Parser struct {
	token *Token
	Codes []*Node
}

func (p *Parser) Parse() {
	i := 0
	p.Codes = make([]*Node, 100000)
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
	if p.token.kind != TK_RESERVED || p.token.chr != op {
		return false
	}

	p.token = p.token.next
	return true
}

func (p *Parser) expectNumber() int {
	if p.token.kind != TK_NUM {
		log.Fatal("Error! Not a number!")
	}
	val := p.token.val
	p.token = p.token.next
	return val
}

func (p *Parser) expect(op string) {
	if p.token.chr != op || p.token.kind != TK_RESERVED {
		log.Fatal("Unexpected Token when calling expect")
	}
	p.token = p.token.next
}

func (p *Parser) consumeIdent() (bool, string) {
	if p.token.kind != TK_IDENT {
		return false, ""
	}
	c := p.token.chr
	p.token = p.token.next
	return true, c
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

	flag, c := p.consumeIdent()

	if flag {
		n := newNode(ND_LVAR, nil, nil)

		//1文字前提
		i := int(c[0])
		n.offset = (i - int('a') + 1) * 8
		return n
	}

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
	n := p.expr()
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
