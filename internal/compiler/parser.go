package compiler

import (
	"log"
)

type Parser struct {
	token  *Token
	Codes  []*Node
	inFunc *Node
}

type LVar struct {
	next   *LVar
	name   string
	offset int
}

func (p *Parser) Parse() {
	p.Codes = []*Node{}
	for {
		if p.atEof() {
			break
		}
		p.Codes = append(p.Codes, p.funcDef())
	}
	p.Codes = append(p.Codes, nil)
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
		log.Fatalf("Unexpected Token, expecting %s, found %v", op, p.token)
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

		//関数呼び出し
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
			l := findLVar(p.inFunc.locals, t.chr)
			n := newNode(ND_LVAR, nil, nil)

			if l != nil {
				n.offset = l.offset
			} else {
				log.Fatal("Variable doesn't exist.")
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

	if p.consume("&") {
		return newNode(ND_ADDR, p.unary(), nil)
	}

	if p.consume("*") {
		return newNode(ND_DEREF, p.unary(), nil)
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
	if p.consume("int") {
		t := p.consumeIdent()
		v := new(LVar)
		v.next = p.inFunc.locals
		v.name = t.chr
		v.offset = p.inFunc.locals.offset + 8
		p.inFunc.locals = v
		p.expect(";")
	} else if p.consume("return") {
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
		n.stmts = []*Node{}
		for {
			if p.consume("}") {
				break
			}
			s := p.stmt()
			n.stmts = append(n.stmts, s)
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

func findLVar(vars *LVar, name string) *LVar {
	l := vars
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

func (p *Parser) funcDef() *Node {
	if p.consume("int") {
		t := p.consumeIdent()
		if t != nil {
			if p.consume("(") {
				n := newNode(ND_FUNC_DEF, nil, nil)
				n.name = t.chr
				n.locals = &LVar{}
				n.locals.offset = 0
				p.inFunc = n
				i := 0
				if !(p.consume(")")) {
					for {
						if p.consume("int") {
							v := new(LVar)
							v.next = p.inFunc.locals
							v.name = p.token.chr
							v.offset = p.inFunc.locals.offset + 8
							p.inFunc.locals = v
							p.token = p.token.next
							i += 1
							if !p.consume(",") {
								break
							}
						} else {
							log.Fatal("It is invalid arg")
						}
					}
					p.expect(")")
				}
				n.argNum = i
				n.lhs = p.stmt()
				return n
			}
		}
	}
	log.Fatal("It is not a function")
	return nil
}
