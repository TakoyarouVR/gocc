package compiler

import (
	"fmt"
)

type Parser struct {
	FileName string
	token       *Token
	Codes       []*Node
	inFunc      *Node
	sizeofArray []int
}

type LVar struct {
	next   *LVar
	name   string
	offset int
	ty     *Type
}

const (
	TYPE_INT = iota
	TYPE_PTR
	TYPE_ARRAY
)

const (
	SIZE_INT = iota
	SIZE_PTR
)

type Type struct {
	ty        int
	ptrTo     *Type
	arraySize int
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

func (p *Parser) checkSize(node *Node) int {
	//sizeof(配列変数)は配列全体のバイト数を返す(要素幅は決め打ちで4byteのint配列のみ考慮)
	if node.kind == ND_LVAR {
		l := findLVar(p.inFunc.locals, node.name)
		if l != nil && l.ty.ty == TYPE_ARRAY {
			elemWidth := 4
			if l.ty.ptrTo.ty == TYPE_PTR {
				elemWidth = 8
			}
			return l.ty.arraySize * elemWidth
		}
	}

	p.sizeofArray = []int{}
	p.doCheckSize(node)
	res := 4
	for _, s := range p.sizeofArray {
		if s == SIZE_PTR {
			res = 8
		}
	}
	return res
}

func (p *Parser) doCheckSize(node *Node) {
	switch node.kind {
	case ND_ADDR:
		p.sizeofArray = append(p.sizeofArray, SIZE_PTR)
		return
	case ND_NUM:
		p.sizeofArray = append(p.sizeofArray, SIZE_INT)
		return
	case ND_LVAR:
		l := findLVar(p.inFunc.locals, node.name)
		if l.ty.ty == TYPE_INT {
			p.sizeofArray = append(p.sizeofArray, SIZE_INT)
		} else if l.ty.ty == TYPE_PTR {
			p.sizeofArray = append(p.sizeofArray, SIZE_PTR)
		}
		return
	case ND_DEREF:
		p.sizeofArray = append(p.sizeofArray, SIZE_PTR)
		return
	}

	if node.lhs != nil {
		p.doCheckSize(node.lhs)
	}

	if node.rhs != nil {
		p.doCheckSize(node.rhs)
	}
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
		LogError("Error! Not a number!", p)
	}
	val := p.token.val
	p.token = p.token.next
	return val
}

func (p *Parser) expect(op string) {
	if p.token.chr != op {
		LogError(fmt.Sprintf("Unexpected Token, expecting %s, found %v", op, p.token), p)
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
					if i >= 6 {
						LogError("7個以上の引数はサポートされていません", p)
					}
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
			n.name = t.chr
			if l != nil {
				n.offset = l.offset
			} else {
				LogError("Variable doesn't exist.", p)
			}

			//配列
			if p.consume("[") {
				val := p.expectNumber()
				nNum := newNodeNum(val)
				nArr := newNode(ND_DEREF, newNode(ND_ADD, n, nNum), nil)
				p.expect("]")
				return nArr
			} else {
				return n
			}

		}
	}

	//数字
	val := p.expectNumber()
	return newNodeNum(val)
}

func (p *Parser) unary() *Node {
	if p.token.kind == TK_SIZEOF {
		p.token = p.token.next
		n := p.unary()
		size := p.checkSize(n)
		return newNodeNum(size)
	}

	if p.consume("+") {
		return p.primary()
	} else if p.consume("-") {
		return newNode(ND_SUB, newNodeNum(0), p.primary())
	} else if p.consume("&") {
		return newNode(ND_ADDR, p.unary(), nil)
	} else if p.consume("*") {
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
	switch p.token.kind {
	case TK_INT:
		p.expect("int")
		v := new(LVar)
		t := p.consumeAllDeref()
		ident := p.consumeIdent()
		v.next = p.inFunc.locals
		v.name = ident.chr

		//型によってoffsetは異なる
		offset := 4

		//配列
		if p.consume("[") {
			offset = 4
			v.ty = new(Type)
			length := p.expectNumber()
			v.ty.arraySize = length
			v.ty.ty = TYPE_ARRAY
			v.ty.ptrTo = t
			offset = length * offset
			v.ty.arraySize = length
			p.expect("]")
		} else {
			//store/loadは常に64bitレジスタで行うため、スカラー変数のoffsetは常に8byte刻みにする
			offset = 8
			v.ty = t
		}
		v.offset = p.inFunc.locals.offset + offset
		n.kind = ND_VAR_DEF

		p.inFunc.locals = v
		p.expect(";")
		return n
	case TK_RETURN:
		p.expect("return")
		n = newNode(ND_RETURN, nil, nil)
		n.lhs = p.expr()
		p.expect(";")
		return n
	case TK_IF:
		p.expect("if")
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
	case TK_WHILE:
		p.expect("while")
		p.expect("(")
		n = newNode(ND_WHILE, nil, nil)
		n.lhs = p.expr()
		p.expect(")")
		n.rhs = p.stmt()
		return n
	case TK_FOR:
		p.expect("for")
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
	}

	if p.consume("{") {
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
		n := newNode(ND_FUNC_DEF, nil, nil)
		n.funcTy = p.consumeAllDeref()
		t := p.consumeIdent()
		if t != nil {
			if p.consume("(") {
				n.name = t.chr
				n.locals = &LVar{}
				n.locals.offset = 0
				p.inFunc = n
				i := 0
				if !(p.consume(")")) {
					for {
						if i >= 6 {
							LogError("7個以上の引数はサポートされていません", p)
						}
						if p.consume("int") {
							v := new(LVar)
							v.ty = p.consumeAllDeref()
							v.next = p.inFunc.locals
							v.name = p.token.chr

							//store/loadは常に64bitレジスタで行うため、offsetは常に8byte刻みにする
							v.offset = p.inFunc.locals.offset + 8
							p.inFunc.locals = v
							p.token = p.token.next
							i += 1
							if !p.consume(",") {
								break
							}
						} else {
							LogError("It is invalid arg", p)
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
	LogError("It is not a function", p)
	return nil
}

func (p *Parser) consumeAllDeref() *Type {
	intTy := new(Type)
	intTy.ty = TYPE_INT
	for {
		if p.consume("*") {
			ty := new(Type)
			ty.ptrTo = intTy
			ty.ty = TYPE_PTR
			intTy = ty
		} else {
			break
		}
	}
	return intTy
}
