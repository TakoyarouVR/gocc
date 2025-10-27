package compiler

import (
	"fmt"

	"github.com/TakoyarouVR/gocc/internal/logger"
)

func Compile(node *Node) {
	if node.kind == ND_NUM {
		logger.Logln(fmt.Sprintf("  push %d", node.val))
		return
	}

	Compile(node.lhs)
	Compile(node.rhs)

	logger.Logln("  pop rdi")
	logger.Logln("  pop rax")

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
