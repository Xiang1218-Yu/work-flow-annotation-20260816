package service

import (
	"fmt"
	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"sort"
)

type Diagram struct {
	Name  string
	Nodes []domain.Node
	Edges []domain.Edge
}

func Compile(w domain.Workflow) (Diagram, error) {
	if err := w.Validate(); err != nil {
		return Diagram{}, err
	}
	nodes := append([]domain.Node(nil), w.Nodes...)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	return Diagram{w.Name, nodes, append([]domain.Edge(nil), w.Edges...)}, nil
}
func (d Diagram) Title() string { return fmt.Sprintf("workflow: %s", d.Name) }

func (d Diagram) NodeCount() int { return len(d.Nodes) }

func (d Diagram) EdgeCount() int { return len(d.Edges) }
