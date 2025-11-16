package compiler

type NodeKind int

const (
	ND_ADD = iota
	ND_SUB
	ND_MUL
	ND_DIV
	ND_NUM
	ND_EQ
	ND_NEQ
	ND_LT
	ND_LTE
	ND_ASSIGN
	ND_LVAR
	ND_RETURN
	ND_IF
	ND_ELSE
	ND_WHILE
	ND_FOR
	ND_BLOCK
	ND_FUNC
	ND_FUNC_DEF
	ND_ADDR
	ND_DEREF
	ND_VAR_DEF
)

type Node struct {
	kind      NodeKind
	lhs       *Node
	rhs       *Node
	val       int
	offset    int
	name      string
	args      []*Node
	argNum    int
	funcTy    *Type
	locals    *LVar
	stmts     []*Node
	forInit   *Node
	forUpdate *Node
}

func newNode(kind NodeKind, lhs *Node, rhs *Node) *Node {
	n := new(Node)
	n.kind = kind
	n.lhs = lhs
	n.rhs = rhs
	return n
}

func newNodeNum(val int) *Node {
	n := new(Node)
	n.kind = ND_NUM
	n.val = val
	return n
}
