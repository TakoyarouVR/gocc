package compiler

type TokenKind int

const (
	TK_RESERVED = iota
	TK_NUM
	TK_IDENT
	TK_INT
	TK_RETURN
	TK_IF
	TK_ELSE
	TK_WHILE
	TK_FOR
	TK_SIZEOF
	TK_EOF
)

type Token struct {
	kind TokenKind
	next *Token
	val  int
	chr  string
}

func newToken(kind TokenKind, cur *Token, chr string) *Token {
	t := new(Token)
	t.kind = kind
	t.chr = chr
	cur.next = t
	return t
}
