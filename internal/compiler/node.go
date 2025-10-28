package compiler

type NodeKind int

const (
	Unknown NodeKind = iota
	ND_ADD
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
)

type Node struct {
	kind   NodeKind
	lhs    *Node
	rhs    *Node
	val    int
	offset int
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
