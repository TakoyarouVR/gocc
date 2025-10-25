package internal

type TokenKind int

const (
	TK_RESERVED = iota
	TK_NUM
	TK_EOF
)

type Token struct {
	kind TokenKind
	next *Token
	val  int
	chr  string
}

func NewToken(kind TokenKind, next *Token, chr string) *Token {
	t := new(Token)
	t.kind = kind
	t.next = next
	t.chr = chr
	return t
}
