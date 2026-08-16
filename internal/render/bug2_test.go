package render

import (
	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"github.com/Xiang1218-Yu/work-flow/internal/service"
	"strings"
	"testing"
)

func TestMermaidKeepsEdges(t *testing.T) {
	got := Mermaid(service.Diagram{Name: "x", Nodes: []domain.Node{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, Edges: []domain.Edge{{From: "a", To: "b"}}})
	if !strings.Contains(got, "a --> b") {
		t.Fatalf("missing edge in %q", got)
	}
}
