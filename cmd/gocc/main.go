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

	parser := new(compiler.Parser)
	parser.SetToken(compiler.Tokenize(code))
	parser.Parse()

	// アセンブリの前半部分を出力
	logger.Logln(".intel_syntax noprefix")
	logger.Logln(".globl main")
	logger.Logln("main:")

	// プロローグ
	logger.Logln("  push rbp")
	logger.Logln("  mov rbp, rsp")
	// 変数26個分の領域を確保する
	logger.Logln(fmt.Sprintf("  sub rsp, %d", 8*26))
	compiler := new(compiler.Compiler)
	for _, c := range parser.Codes {
		if c != nil {
			compiler.Compile(c)
		} else {
			break
		}
	}

	// エピローグ
	// 最後の式の結果がRAXに残っているのでそれが返り値になる
	//スタックトップはきれいにしてret
	//確保した変数26個分の領域を開放
	logger.Logln(fmt.Sprintf("  add rsp, %d", 8*26))
	logger.Logln("  mov rsp, rbp")
	logger.Logln("  pop rbp")
	logger.Logln("  ret")

	f := strings.Split(os.Args[1], "\\")
	name := fmt.Sprintf("output/%v.s", f[len(f)-1])
	logger.Save(name)
}
