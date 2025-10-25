package internal

type NodeKind int

const (
	Unknown NodeKind = iota
	ND_ADD
	ND_SUB
	ND_MUL
	ND_DIV
	ND_NUM
)

type Node struct {
	kind NodeKind
	lhs  *Node
	rhs  *Node
	val  int
}

func NewNode(kind NodeKind, lhs *Node, rhs *Node) *Node {
	n := new(Node)
	n.kind = kind
	n.lhs = lhs
	n.rhs = lhs
	return n
}

func NewNodeNum(val int) *Node {
	n := new(Node)
	n.kind = ND_NUM
	n.val = val
	return n
}
