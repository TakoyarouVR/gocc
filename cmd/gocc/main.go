package main

import (
	"fmt"
	"os"

	"github.com/TakoyarouVR/gocc/internal/compiler"
)

func main() {
	if len(os.Args) != 2 {
		panic("Invalid arg num")
	}

	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	code := string(bytes)

	tokenizer := &compiler.Tokenizer{}
	tokenizer.Tokenize(code)
	node := tokenizer.Expr()

	// アセンブリの前半部分を出力
	fmt.Println(".intel_syntax noprefix")
	fmt.Println(".globl main")
	fmt.Println(".main:")

	compiler.Compile(node)

	// スタックトップに式全体の値が残っているはずなので
	// それをRAXにロードして関数からの返り値とする
	fmt.Println("  pop rax")
	fmt.Println("  ret")
}
