package compiler

import (
	"log"
	"strconv"
	"unicode"
)

type Tokenizer struct {
	token *Token
}

func (t *Tokenizer) Tokenize(content string) {
	reserved := []string{
		"==",
		"!=",
		"<=",
		">=",
		"<",
		">",
		"+",
		"-",
		"*",
		"/",
		"(",
		")",
	}
	head := new(Token)
	cur := head
	i := 0
	for {
		if i == len(content) {
			i += 1
			break
		}

		//unicode.IsDigitの引数の型はrune
		r := rune(content[i])
		//数
		if unicode.IsDigit(r) {
			cur = newToken(TK_NUM, cur, "")
			cur.val, _ = strconv.Atoi(string(r))
			i += 1
			continue
		}

		if content[i] == ' ' {
			i += 1
			continue
		}

		for _, j := range reserved {
			if len(content) < i+len(j) {
				continue
			}
			chr := content[i : i+len(j)]
			if chr == j {
				cur = newToken(TK_RESERVED, cur, chr)
				i += len(chr)
				break
			}
		}
	}

	newToken(TK_EOF, cur, "")
	t.token = head.next
}

func (t *Tokenizer) consume(op string) bool {
	if t.token.kind != TK_RESERVED || t.token.chr != op {
		return false
	}

	t.token = t.token.next
	return true
}

func (t *Tokenizer) expectNumber() int {
	if t.token.kind != TK_NUM {
		log.Fatal("Error! Not a number!")
	}
	val := t.token.val
	t.token = t.token.next
	return val
}

func (t *Tokenizer) expect(op string) {
	if t.token.chr != op || t.token.kind != TK_RESERVED {
		log.Fatal("Unexpected Token when calling expect")
	}
	t.token = t.token.next
}

func (t *Tokenizer) atEof() bool {
	return t.token.kind == TK_EOF
}

func (t *Tokenizer) Expr() *Node {
	n := t.eq()
	return n
}

func (t *Tokenizer) primary() *Node {
	if t.consume("(") {
		n := t.Expr()
		t.expect(")")
		return n
	}

	val := t.expectNumber()
	return newNodeNum(val)
}

func (t *Tokenizer) unary() *Node {
	if t.consume("+") {
		return t.primary()
	}

	if t.consume("-") {
		return newNode(ND_SUB, newNodeNum(0), t.primary())
	}
	return t.primary()
}

func (t *Tokenizer) mul() *Node {
	n := t.unary()
	for {
		if t.consume("*") {
			n = newNode(ND_MUL, n, t.unary())
		} else if t.consume("/") {
			n = newNode(ND_DIV, n, t.unary())
		} else {
			return n
		}
	}
}

func (t *Tokenizer) eq() *Node {
	n := t.rel()
	for {
		if t.consume("==") {
			n = newNode(ND_EQ, n, t.rel())
		} else if t.consume("!=") {
			n = newNode(ND_NEQ, n, t.rel())
		} else {
			return n
		}
	}
}

func (t *Tokenizer) rel() *Node {
	n := t.add()
	for {
		if t.consume("<") {
			n = newNode(ND_LT, n, t.add())
		} else if t.consume("<=") {
			n = newNode(ND_LTE, n, t.add())
		} else if t.consume(">") {
			n = newNode(ND_LT, t.add(), n)
		} else if t.consume(">=") {
			n = newNode(ND_LTE, t.add(), n)
		} else {
			return n
		}
	}
}

func (t *Tokenizer) add() *Node {
	n := t.mul()
	for {
		if t.consume("+") {
			n = newNode(ND_ADD, n, t.mul())
		} else if t.consume("-") {
			n = newNode(ND_SUB, n, t.mul())
		} else {
			return n
		}
	}
}
