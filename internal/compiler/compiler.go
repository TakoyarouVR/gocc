package compiler

import (
	"fmt"
	"github.com/TakoyarouVR/gocc/internal/writer"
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

//pointerArithScaleはポインタ演算(ND_ADD/ND_SUB)における要素サイズのスケーリングを判定する。
//オペランドが定数の場合はその場でnode側の値を書き換えて畳み込み、
//オペランドが2つとも変数の場合は実行時にスケーリングすべきレジスタ名と倍率を返す(不要ならscaleReg=="")。
func (c *Compiler) pointerArithScale(node *Node) (scaleReg string, scaleWidth int) {
	if node.kind != ND_ADD && node.kind != ND_SUB {
		return "", 0
	}

	if node.lhs.kind == ND_LVAR && node.rhs.kind == ND_NUM {
		v := findLVar(c.inFunc.locals, node.lhs.name)
		node.rhs.val *= widthCheck(v)
		return "", 0
	}
	if node.lhs.kind == ND_NUM && node.rhs.kind == ND_LVAR {
		v := findLVar(c.inFunc.locals, node.rhs.name)
		node.lhs.val *= widthCheck(v)
		return "", 0
	}
	if node.lhs.kind == ND_LVAR && node.rhs.kind == ND_LVAR {
		//ポインタ変数 + 整数変数(添字が定数でない場合)は実行時にスケーリングする
		lv := findLVar(c.inFunc.locals, node.lhs.name)
		rv := findLVar(c.inFunc.locals, node.rhs.name)
		lvIsPtr := lv.ty.ty == TYPE_PTR || lv.ty.ty == TYPE_ARRAY
		rvIsPtr := rv.ty.ty == TYPE_PTR || rv.ty.ty == TYPE_ARRAY
		if lvIsPtr && !rvIsPtr {
			if w := widthCheck(lv); w > 1 {
				return "rdi", w
			}
		} else if rvIsPtr && !lvIsPtr {
			if w := widthCheck(rv); w > 1 {
				return "rax", w
			}
		}
	}
	return "", 0
}

func (c *Compiler) updateId(idx int) string {
	s := fmt.Sprintf(".L%s%06d", c.labels[idx], c.ids[idx])
	c.ids[idx] += 1
	return s
}

func (c *Compiler) Compile(node *Node) {
	//複数回Compile()を呼んでも同一ファイル内でラベルが重複しないよう、初回のみ初期化する
	if c.ids == nil {
		c.ids = make([]int, 3)
		c.labels = []string{"begin", "end", "else"}
	}
	c.gen(node)
}

func (c *Compiler) genLval(node *Node) {
	if !(node.kind == ND_LVAR || node.kind == ND_DEREF) {
		LogError("代入の左辺値が変数でない", nil)
	}

	//参照外しの結果が代入されるアドレスとなるとき(*p = 3　など)
	if node.kind == ND_DEREF {
		c.gen(node.lhs)
		return
	}

	//以下で変数のアドレスを取得してスタックに積む。ND_LVAR・ND_ASSIGNで利用
	writer.Writeln("  mov rax, rbp")
	writer.Writeln(fmt.Sprintf("  sub rax, %d", node.offset))
	writer.Writeln("  push rax")
}

func prologue(node *Node) {
	writer.Writeln(fmt.Sprintf("%s:", node.name))
	writer.Writeln("  push rbp")
	writer.Writeln("  mov rbp, rsp")
	// 変数の領域を確保する
	writer.Writeln(fmt.Sprintf("  sub rsp, %d", node.locals.offset))
}

func epilogue() {
	writer.Writeln("  mov rsp, rbp")
	writer.Writeln("  pop rbp")
	writer.Writeln("  ret")
}

func epilogueReturn() {
	writer.Writeln("  pop rax")
	epilogue()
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
					writer.Writeln(fmt.Sprintf("  pop %s", r))
				}
			}
		}

		writer.Writeln("  push rbp")
		writer.Writeln("  mov rbp, rsp")

		//16byte境界にRSPをalign
		writer.Writeln("  and rsp, -16")
		writer.Writeln("  sub rsp, 32")

		writer.Writeln(fmt.Sprintf("  call %s", node.name))
		writer.Writeln("  mov rsp, rbp")
		writer.Writeln("  pop rbp")
		writer.Writeln("  push rax")
		return
	} else if node.kind == ND_FUNC_DEF {
		c.inFunc = node
		prologue(node)

		if node.argNum != 0 {
			l := len(CALL_REGS)
			i := 0
			for {
				if i < node.argNum {
					writer.Writeln("  mov rax, rbp")
					writer.Writeln(fmt.Sprintf("  sub rax, %d", (i+1)*8))
					writer.Writeln(fmt.Sprintf("  mov [rax], %s", CALL_REGS[l-i-1]))
					i += 1
				} else {
					break
				}
			}
		}

		c.gen(node.lhs)
		//明示的なreturnが無い場合でも次の関数のコードに落ち込まないようにする
		epilogue()
		return
	}

	switch node.kind {
	case ND_IF:
		c.gen(node.lhs)
		writer.Writeln("  pop rax")
		writer.Writeln("  cmp rax, 0")
		if node.rhs.kind == ND_ELSE {
			elseId := c.updateId(ELSE)
			writer.Writeln(fmt.Sprintf("  je %s", elseId))
			c.gen(node.rhs.lhs)
			endId := c.updateId(END)
			writer.Writeln(fmt.Sprintf("  jmp %s", endId))
			writer.Writeln(elseId + ":")
			c.gen(node.rhs.rhs)
			writer.Writeln(endId + ":")
		} else {
			endId := c.updateId(END)
			writer.Writeln(fmt.Sprintf("  je %s", endId))
			c.gen(node.rhs)
			writer.Writeln(endId + ":")
		}
		return
	case ND_WHILE:
		beginId := c.updateId(BEGIN)
		endId := c.updateId(END)
		writer.Writeln(beginId + ":")
		c.gen(node.lhs)
		writer.Writeln("  pop rax")
		writer.Writeln("  cmp rax, 0")
		writer.Writeln(fmt.Sprintf("  je %s", endId))
		c.gen(node.rhs)
		writer.Writeln(fmt.Sprintf("  jmp %s", beginId))
		writer.Writeln(endId + ":")
		return
	case ND_FOR:
		c.gen(node.forInit)
		beginId := c.updateId(BEGIN)
		endId := c.updateId(END)
		writer.Writeln(beginId + ":")
		c.gen(node.lhs)
		writer.Writeln("  pop rax")
		writer.Writeln("  cmp rax, 0")
		writer.Writeln(fmt.Sprintf("  je %s", endId))
		c.gen(node.rhs)
		c.gen(node.forUpdate)
		writer.Writeln(fmt.Sprintf("  jmp %s", beginId))
		writer.Writeln(endId + ":")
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
				writer.Writeln("  pop rax")
			}
		}
		return
	}

	//数字、変数、代入、参照、参照外し
	switch node.kind {
	case ND_NUM:
		writer.Writeln(fmt.Sprintf("  push %d", node.val))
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
		writer.Writeln("  pop rax")
		writer.Writeln("  mov rax, [rax]")
		writer.Writeln("  push rax")
		return
	case ND_ASSIGN:
		c.genLval(node.lhs)
		c.gen(node.rhs)
		writer.Writeln("  pop rdi")
		writer.Writeln("  pop rax")
		writer.Writeln("  mov [rax], rdi")
		writer.Writeln("  push rdi")
		return
	case ND_ADDR:
		c.genLval(node.lhs)
		return
	case ND_DEREF:
		c.gen(node.lhs)
		writer.Writeln("  pop rax")
		writer.Writeln("  mov rax, [rax]")
		writer.Writeln("  push rax")
		return
	}
	//ポインタの加減算
	scaleReg, scaleWidth := c.pointerArithScale(node)
	c.gen(node.lhs)
	c.gen(node.rhs)

	writer.Writeln("  pop rdi")
	writer.Writeln("  pop rax")
	if scaleReg != "" {
		writer.Writeln(fmt.Sprintf("  imul %s, %d", scaleReg, scaleWidth))
	}

	//算術
	switch node.kind {
	case ND_ADD:
		writer.Writeln("  add rax, rdi")
	case ND_SUB:
		writer.Writeln("  sub rax, rdi")
	case ND_MUL:
		writer.Writeln("  imul rax, rdi")
	case ND_DIV:
		writer.Writeln("  cqo")
		writer.Writeln("  idiv rdi")
	case ND_EQ:
		writer.Writeln("  cmp rax, rdi")
		writer.Writeln("  sete al")
		writer.Writeln("  movzx rax, al")
	case ND_NEQ:
		writer.Writeln("  cmp rax, rdi")
		writer.Writeln("  setne al")
		writer.Writeln("  movzx rax, al")
	case ND_LT:
		writer.Writeln("  cmp rax, rdi")
		writer.Writeln("  setl al")
		writer.Writeln("  movzx rax, al")
	case ND_LTE:
		writer.Writeln("  cmp rax, rdi")
		writer.Writeln("  setle al")
		writer.Writeln("  movzx rax, al")
	default:
		panic("Unexpected node kind")
	}

	writer.Writeln("  push rax")
}
