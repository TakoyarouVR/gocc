package internal

import (
	"strconv"
	"unicode"
)

type Tokenizer struct {
	token *Token
	idx   int
}

func (t *Tokenizer) Tokenizer(content string) *Token {
	head := new(Token)
	t.idx = 0
	for {
		if t.idx == len(content)+1 {
			break
		}
		c := string(content[t.idx])
		r := rune(content[t.idx])
		//空文字
		if c == " " {
			t.idx += 1
			continue
		}

		if c == "+" || c == "-" {
			head = NewToken(TK_RESERVED, head, c)
			t.idx += 1
			continue
		}
		//数
		if unicode.IsDigit(r) {
			head = NewToken(TK_NUM, head, c)
			head.val, _ = strconv.Atoi(c)
			t.idx += 1
			continue
		}

		panic("Cannot be tokenized")
	}

	NewToken(TK_EOF, head, "")
	return head.next
}

func (t *Tokenizer) Consume(op string) bool {
	if t.token.kind != TK_RESERVED || len(t.token.chr) != len(op) || t.token.chr != op {
		return false
	}

	t.token = t.token.next
	return true
}

func (t *Tokenizer) ExpectNumber() int {
	if t.token.kind != TK_NUM {
		panic("Error! Not a number!")
	}
	val := t.token.val
	t.token = t.token.next
	return val
}

func (t *Tokenizer) Expect(op string) {
	if t.token.chr != op || t.token.kind != TK_RESERVED {
		panic("Unexpected Token on Expect")
	}
	t.token = t.token.next
}

func (t *Tokenizer) AtEof() bool {
	return t.token.kind == TK_EOF
}

func (t *Tokenizer) Expr() *Node {
	n := t.Mul()
	for {
		if t.Consume("+") {
			n = NewNode(ND_ADD, n, t.Mul())
		} else if t.Consume("-") {
			n = NewNode(ND_SUB, n, t.Mul())
		} else {
			return n
		}
	}
}

func (t *Tokenizer) Primary() *Node {
	if t.Consume(("(")) {
		n := t.Expr()
		t.Expect(")")
		return n
	}

	return NewNodeNum(t.ExpectNumber())
}

func (t *Tokenizer) Unary() *Node {
	if t.Consume("+") {
		return t.Primary()
	}

	if t.Consume("-") {
		return NewNode(ND_SUB, NewNodeNum(0), t.Primary())
	}
	return t.Primary()
}

func (t *Tokenizer) Mul() *Node {
	n := t.Unary()
	for {
		if t.Consume("*") {
			n = NewNode(ND_MUL, n, t.Unary())
		} else if t.Consume(("/")) {
			n = NewNode(ND_DIV, n, t.Unary())
		} else {
			return n
		}

	}
}
