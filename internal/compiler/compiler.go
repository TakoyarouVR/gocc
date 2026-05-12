package compiler

import (
	"fmt"
	"log"

	"github.com/TakoyarouVR/gocc/internal/logger"
)

type Compiler struct {
	ids    []int
	labels []string
	inFunc *Node
}

func widthCheck(v *LVar) int {
	w := 0
	if v != nil {
		switch v.ty.ty {
		case TYPE_PTR:
			//64bitの場合は w = 8、32bitの場合はw = 4
			t := v.ty.ptrTo.ty
			if t == TYPE_PTR {
				w = 8
			} else if t == TYPE_INT {
				w = 4
			}
		case TYPE_INT:
			w = 1
		case TYPE_ARRAY:
			t := v.ty.ptrTo.ty
			if t == TYPE_PTR {
				w = 8
			} else if t == TYPE_INT {
				w = 4
			}
		}
	}
	return w
}

func (c *Compiler) updateId(idx int) string {
	s := fmt.Sprintf(".L%s%06d", c.labels[idx], c.ids[idx])
	c.ids[idx] += 1
	return s
}

func (c *Compiler) Compile(node *Node) {
	c.ids = make([]int, 3)
	c.labels = []string{"begin", "end", "else"}

	c.ids[0] = 0
	c.ids[1] = 0
	c.ids[2] = 0
	c.gen(node)
}

func (c *Compiler) genLval(node *Node) {
	if !(node.kind == ND_LVAR || node.kind == ND_DEREF) {
		loogger.LogError("代入の左辺値が変数でない")
	}

	//参照外しの結果が代入されるアドレスとなるとき(*p = 3　など)
	if node.kind == ND_DEREF {
		c.gen(node.lhs)
		return
	}

	//以下で変数のアドレスを取得してスタックに積む。ND_LVAR・ND_ASSIGNで利用
	logger.Logln("  mov rax, rbp")
	logger.Logln(fmt.Sprintf("  sub rax, %d", node.offset))
	logger.Logln("  push rax")
}

func prologue(node *Node) {
	logger.Logln(fmt.Sprintf("%s:", node.name))
	logger.Logln("  push rbp")
	logger.Logln("  mov rbp, rsp")
	// 変数の領域を確保する
	logger.Logln(fmt.Sprintf("  sub rsp, %d", node.locals.offset))
}

func epilogueReturn() {
	logger.Logln("  pop rax")
	logger.Logln("  mov rsp, rbp")
	logger.Logln("  pop rbp")
	logger.Logln("  ret")
}

func (c *Compiler) gen(node *Node) {
	ELSE := 2
	END := 1
	BEGIN := 0
	CALL_REGS := []string{"r9", "r8", "rcx", "rdx", "rsi", "rdi"}
	if node.kind == ND_VAR_DEF {
		return
	}
	if node.kind == ND_FUNC {
		args := node.args
		if args != nil {
			k := 0
			for {
				if k < 6 {
					if args[k] != nil {
						c.gen(node.args[k])
					}
					k += 1
				} else {
					break
				}
			}
			l := len(CALL_REGS)
			for i, r := range CALL_REGS {
				if args[l-i-1] != nil {
					logger.Logln(fmt.Sprintf("  pop %s", r))
				}
			}
		}

		logger.Logln("  push rbp")
		logger.Logln("  mov rbp, rsp")

		//16byte境界にRSPをalign
		logger.Logln("  and rsp, -16")
		logger.Logln("  sub rsp, 32")

		logger.Logln(fmt.Sprintf("  call %s", node.name))
		logger.Logln("  mov rsp, rbp")
		logger.Logln("  pop rbp")
		logger.Logln("  push rax")
		return
	} else if node.kind == ND_FUNC_DEF {
		c.inFunc = node
		prologue(node)

		if node.argNum != 0 {
			l := len(CALL_REGS)
			i := 0
			for {
				if i < node.argNum {
					logger.Logln("  mov rax, rbp")
					logger.Logln(fmt.Sprintf("  sub rax, %d", (i+1)*8))
					logger.Logln(fmt.Sprintf("  mov [rax], %s", CALL_REGS[l-i-1]))
					i += 1
				} else {
					break
				}
			}
		}

		c.gen(node.lhs)
		//epilogueReturn()
		return
	}

	switch node.kind {
	case ND_IF:
		c.gen(node.lhs)
		logger.Logln("  pop rax")
		logger.Logln("  cmp rax, 0")
		if node.rhs.kind == ND_ELSE {
			elseId := c.updateId(ELSE)
			logger.Logln(fmt.Sprintf("  je %s", elseId))
			c.gen(node.rhs.lhs)
			endId := c.updateId(END)
			logger.Logln(fmt.Sprintf("  jmp %s", endId))
			logger.Logln(elseId + ":")
			c.gen(node.rhs.rhs)
			logger.Logln(endId + ":")
		} else {
			endId := c.updateId(END)
			logger.Logln(fmt.Sprintf("  je %s", endId))
			c.gen(node.rhs)
			logger.Logln(endId + ":")
		}
		return
	case ND_WHILE:
		beginId := c.updateId(BEGIN)
		endId := c.updateId(END)
		logger.Logln(beginId + ":")
		c.gen(node.lhs)
		logger.Logln("  pop rax")
		logger.Logln("  cmp rax, 0")
		logger.Logln(fmt.Sprintf("  je %s", endId))
		c.gen(node.rhs)
		logger.Logln(fmt.Sprintf("  jmp %s", beginId))
		logger.Logln(endId + ":")
		return
	case ND_FOR:
		c.gen(node.forInit)
		beginId := c.updateId(BEGIN)
		endId := c.updateId(END)
		logger.Logln(beginId + ":")
		c.gen(node.lhs)
		logger.Logln("  pop rax")
		logger.Logln("  cmp rax, 0")
		logger.Logln(fmt.Sprintf("  je %s", endId))
		c.gen(node.rhs)
		c.gen(node.forUpdate)
		logger.Logln(fmt.Sprintf("  jmp %s", beginId))
		logger.Logln(endId + ":")
		return
	case ND_RETURN:
		c.gen(node.lhs)
		epilogueReturn()
		return
	case ND_BLOCK:
		for _, s := range node.stmts {
			if s.kind == ND_VAR_DEF {
				continue
			}
			c.gen(s)

			//returnの時は余計
			if !(s.kind == ND_RETURN) {
				logger.Logln("  pop rax")
			}
		}
		return
	}

	//数字、変数、代入、参照、参照外し
	switch node.kind {
	case ND_NUM:
		logger.Logln(fmt.Sprintf("  push %d", node.val))
		return
	case ND_LVAR:
		//アドレスをスタックトップに
		c.genLval(node)

		l := findLVar(c.inFunc.locals, node.name)
		//配列ならアドレスを返す
		if l.ty.ty == TYPE_ARRAY {
			return
		}

		//アドレスから値を代入
		logger.Logln("  pop rax")
		logger.Logln("  mov rax, [rax]")
		logger.Logln("  push rax")
		return
	case ND_ASSIGN:
		c.genLval(node.lhs)
		c.gen(node.rhs)
		logger.Logln("  pop rdi")
		logger.Logln("  pop rax")
		logger.Logln("  mov [rax], rdi")
		logger.Logln("  push rdi")
		return
	case ND_ADDR:
		c.genLval(node.lhs)
		return
	case ND_DEREF:
		c.gen(node.lhs)
		logger.Logln("  pop rax")
		logger.Logln("  mov rax, [rax]")
		logger.Logln("  push rax")
		return
	}
	//ポインタの加減算
	if node.kind == ND_ADD || node.kind == ND_SUB {
		if node.lhs.kind == ND_LVAR && node.rhs.kind == ND_NUM {
			v := findLVar(c.inFunc.locals, node.lhs.name)
			node.rhs.val *= widthCheck(v)
		} else if node.lhs.kind == ND_NUM && node.rhs.kind == ND_LVAR {
			v := findLVar(c.inFunc.locals, node.rhs.name)
			node.lhs.val *= widthCheck(v)
		}
	}
	c.gen(node.lhs)
	c.gen(node.rhs)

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
