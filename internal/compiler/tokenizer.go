package compiler

import (
	"log"
	"strconv"
	"unicode"
)

func Tokenize(content string) *Token {
	RETURN := "return"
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

		//unicode.IsDigitの引数の型はrune
		r := rune(content[i])
		//数
		if unicode.IsDigit(r) {
			cur = newToken(TK_NUM, cur, "")
			cur.val, _ = strconv.Atoi(string(r))
			i += 1
			continue
		}

		//空白
		if content[i] == ' ' {
			i += 1
			continue
		}

		//特殊文字も読み飛ばす
		if content[i] == '\r' || content[i] == '\n' {
			i += 1
			continue
		}

		if i+len(RETURN) < len(content) {
			if content[i:i+len(RETURN)] == RETURN && contains_token_letter(content[i+len(RETURN)]) {
				cur = newToken(TK_RETURN, cur, RETURN)
				i += len(RETURN)
				break
			}
		}

		foundReserved := false
		//予約語
		for _, j := range reserved {
			if len(content) < i+len(j) {
				continue
			}
			chr := content[i : i+len(j)]
			if chr == j {
				cur = newToken(TK_RESERVED, cur, chr)
				i += len(chr)
				foundReserved = true
				break
			}
		}

		//変数
		if !foundReserved {
			k := 1
			for {
				a := content[i+k-1]
				if !contains_token_letter(a) {
					cur = newToken(TK_IDENT, cur, content[i:i+k-1])
					i += (k - 1)
					break
				} else {
					if k >= 15 {
						log.Fatal("Too long var name or not found")
						break
					}
					k += 1
				}
			}
		}

	}

	newToken(TK_EOF, cur, "")
	return head.next
}

func contains_token_letter(c byte) bool {
	return ('a' <= c && c <= 'z') ||
		('A' <= c && c <= 'Z') ||
		('0' <= c && c <= '9') ||
		(c == '_')
}
