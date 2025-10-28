package compiler

import (
	"fmt"
	"log"

	"github.com/TakoyarouVR/gocc/internal/logger"
)

func genLval(node *Node) {
	if node.kind != ND_LVAR {
		log.Fatal("代入の左辺値が変数でない")
	}

	//以下で変数のアドレスを取得してスタックに積む。ND_LVAR・ND_ASSIGNで利用
	logger.Logln("  mov rax, rbp")
	logger.Logln(fmt.Sprintf("  sub rax, %d", node.offset))
	logger.Logln("  push rax")
}

func Gen(node *Node) {
	//return
	if node.kind == ND_RETURN {
		Gen(node.lhs)
		logger.Logln("  pop rax")
		logger.Logln("  mov rsp, rbp")
		logger.Logln("  pop rbp")
		logger.Logln("  ret")
		return
	}

	//数字、変数、代入
	switch node.kind {
	case ND_NUM:
		logger.Logln(fmt.Sprintf("  push %d", node.val))
		return
	case ND_LVAR:
		//アドレスから値を取得して再代入
		genLval(node)
		logger.Logln("  pop rax")
		logger.Logln("  mov rax, [rax]")
		logger.Logln("  push rax")
		return
	case ND_ASSIGN:
		genLval(node.lhs)
		Gen(node.rhs)
		logger.Logln("  pop rdi")
		logger.Logln("  pop rax")
		logger.Logln("  mov [rax], rdi")
		logger.Logln("  push rdi")
		return
	}

	Gen(node.lhs)
	Gen(node.rhs)

	logger.Logln("  pop rdi")
	logger.Logln("  pop rax")

	//算術
	switch node.kind {
	case ND_ADD:
		logger.Logln("  add rax, rdi")
	case ND_SUB:
		logger.Logln("  sub rax, rdi")
	case ND_MUL:
		logger.Logln("  imul rax, rdi")
	case ND_DIV:
		logger.Logln("  cqo")
		logger.Logln("  idiv rdi")
	case ND_EQ:
		logger.Logln("  cmp rax, rdi")
		logger.Logln("  sete al")
		logger.Logln("  movzx rax, al")
	case ND_NEQ:
		logger.Logln("  cmp rax, rdi")
		logger.Logln("  setne al")
		logger.Logln("  movzx rax, al")
	case ND_LT:
		logger.Logln("  cmp rax, rdi")
		logger.Logln("  setl al")
		logger.Logln("  movzx rax, al")
	case ND_LTE:
		logger.Logln("  cmp rax, rdi")
		logger.Logln("  setle al")
		logger.Logln("  movzx rax, al")
	default:
		panic("Unexpected node kind")
	}

	logger.Logln("  push rax")
}
