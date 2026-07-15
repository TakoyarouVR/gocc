package compiler

import (
	"strconv"
	"unicode"
)

func Tokenize(content string) *Token {
	RETURN := "return"
	IF := "if"
	ELSE := "else"
	FOR := "for"
	WHILE := "while"
	SIZEOF := "sizeof"
	INT := "int"

	reserved := []string{
		"[",
		"]",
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
		"{",
		"}",
		",",
		"&",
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
			k := 1
			for i+k < len(content) && !contains_non_digit(string(content[i+k])) {
				k += 1
			}
			cur = newToken(TK_NUM, cur, "")
			cur.val, _ = strconv.Atoi(content[i : i+k])
			i += k
			continue
		}

		//空白
		if content[i] == ' ' {
			i += 1
			continue
		}

		//特殊文字も読み飛ばす
		if content[i] == '\r' || content[i] == '\n' || content[i] == '\t' {
			i += 1
			continue
		}

		if i+len(RETURN) <= len(content) && content[i:i+len(RETURN)] == RETURN {
			if i+len(RETURN) == len(content) || !contains_token_letter(content[i+len(RETURN)]) {
				cur = newToken(TK_RETURN, cur, RETURN)
				i += len(RETURN)
				continue
			}
		}
		if i+len(IF) <= len(content) && content[i:i+len(IF)] == IF {
			if i+len(IF) == len(content) || !contains_token_letter(content[i+len(IF)]) {
				cur = newToken(TK_IF, cur, IF)
				i += len(IF)
				continue
			}
		}
		if i+len(ELSE) <= len(content) && content[i:i+len(ELSE)] == ELSE {
			if i+len(ELSE) == len(content) || !contains_token_letter(content[i+len(ELSE)]) {
				cur = newToken(TK_ELSE, cur, ELSE)
				i += len(ELSE)
				continue
			}
		}
		if i+len(WHILE) <= len(content) && content[i:i+len(WHILE)] == WHILE {
			if i+len(WHILE) == len(content) || !contains_token_letter(content[i+len(WHILE)]) {
				cur = newToken(TK_WHILE, cur, WHILE)
				i += len(WHILE)
				continue
			}
		}
		if i+len(FOR) <= len(content) && content[i:i+len(FOR)] == FOR {
			if i+len(FOR) == len(content) || !contains_token_letter(content[i+len(FOR)]) {
				cur = newToken(TK_FOR, cur, FOR)
				i += len(FOR)
				continue
			}
		}
		if i+len(SIZEOF) <= len(content) && content[i:i+len(SIZEOF)] == SIZEOF {
			if i+len(SIZEOF) == len(content) || !contains_token_letter(content[i+len(SIZEOF)]) {
				cur = newToken(TK_SIZEOF, cur, SIZEOF)
				i += len(SIZEOF)
				continue
			}
		}
		if i+len(INT) <= len(content) && content[i:i+len(INT)] == INT {
			if i+len(INT) == len(content) || !contains_token_letter(content[i+len(INT)]) {
				cur = newToken(TK_INT, cur, INT)
				i += len(INT)
				continue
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
			for i+k < len(content) && contains_token_letter(content[i+k]) {
				k += 1
			}
			cur = newToken(TK_IDENT, cur, content[i:i+k])
			i += k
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

func contains_non_digit(num string) bool {
	flag := false
	for _, s := range num {
		flag = flag || !('0' <= s && s <= '9')
	}
	return flag
}
