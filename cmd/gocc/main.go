package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/TakoyarouVR/gocc/internal/compiler"
	"github.com/TakoyarouVR/gocc/internal/logger"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Invalid arg num")
	}

	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	code := string(bytes)

	tokenizer := &compiler.Tokenizer{}
	tokenizer.Tokenize(code)
	node := tokenizer.Expr()

	// アセンブリの前半部分を出力
	logger.Logln(".intel_syntax noprefix")
	logger.Logln(".globl main")
	logger.Logln("main:")
	compiler.Compile(node)

	// スタックトップに式全体の値が残っているはずなので
	// それをRAXにロードして関数からの返り値とする
	logger.Logln("  pop rax")
	logger.Logln("  ret")

	f := strings.Split(os.Args[1], "\\")
	name := fmt.Sprintf("output/%v.s", f[len(f)-1])
	logger.Save(name)
}
