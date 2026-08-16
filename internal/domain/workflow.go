package domain

type Node struct{ ID, Label string }
type Edge struct{ From, To string }
type Workflow struct {
	Name  string
	Nodes []Node
	Edges []Edge
}
