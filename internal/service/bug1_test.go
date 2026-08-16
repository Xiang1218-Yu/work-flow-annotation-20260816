package service

import (
	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"testing"
)

func TestWorkflowNodesAreSortedAscending(t *testing.T) {
	d, err := Compile(domain.Workflow{Name: "release", Nodes: []domain.Node{{ID: "b", Label: "Build"}, {ID: "a", Label: "Approve"}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Nodes[0].ID; got != "a" {
		t.Fatalf("first node=%q, want a", got)
	}
}
