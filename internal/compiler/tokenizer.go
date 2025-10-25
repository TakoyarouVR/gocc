package compiler

import (
	"slices"
	"strconv"
	"unicode"
)

type Tokenizer struct {
	token *Token
	idx   int
}

func (t *Tokenizer) Tokenize(content string) {
	reserved := []string{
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
			break
		}
		c := string(content[i])
		//unicode.IsDigitの引数の型はrune
		r := rune(content[i])
		i += 1

		//空文字
		if c == " " {
			continue
		}

		if slices.Contains(reserved, c) {
			cur = newToken(TK_RESERVED, cur, c)
			continue
		}
		//数
		if unicode.IsDigit(r) {
			cur = newToken(TK_NUM, cur, c)
			cur.val, _ = strconv.Atoi(c)
			continue
		}

		panic("Cannot be tokenized")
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
		panic("Error! Not a number!")
	}
	val := t.token.val
	t.token = t.token.next
	return val
}

func (t *Tokenizer) expect(op string) {
	if t.token.chr != op || t.token.kind != TK_RESERVED {
		panic("Unexpected Token when calling expect")
	}
	t.token = t.token.next
}

func (t *Tokenizer) atEof() bool {
	return t.token.kind == TK_EOF
}

func (t *Tokenizer) Expr() *Node {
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
		} else if t.consume(("/")) {
			n = newNode(ND_DIV, n, t.unary())
		} else {
			return n
		}
	}
}
