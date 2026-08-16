package render

import (
	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"github.com/Xiang1218-Yu/work-flow/internal/service"
	"strings"
	"testing"
)

func TestMermaidRendersNodesAndEdges(t *testing.T) {
	s := Mermaid(service.Diagram{Name: "x", Nodes: []domain.Node{{"a", "Start"}}, Edges: []domain.Edge{{"a", "a"}}})
	if !strings.Contains(s, "a[Start]") || !strings.Contains(s, "a --> a") {
		t.Fatal(s)
	}
}
