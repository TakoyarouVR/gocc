package compiler

import (
	"strconv"
	"unicode"
)

func Tokenize(content string) *Token {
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
		"=",
		";",
	}
	head := new(Token)
	cur := head
	i := 0
	for {
		if i == len(content) {
			i += 1
			break
		}

		a := content[i]
		if int('a') <= int(a) && int(a) <= int('z') {
			cur = newToken(TK_IDENT, cur, string(a))
			i += 1
			continue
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

		//特殊文字も読み飛ばす
		if content[i] == '\r' || content[i] == '\n' {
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
	return head.next
}
