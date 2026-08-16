package service

import (
	"github.com/Xiang1218-Yu/work-flow/internal/domain"
	"testing"
)

func TestCompileSortsNodes(t *testing.T) {
	d, e := Compile(domain.Workflow{Name: "release", Nodes: []domain.Node{{"b", "Build"}, {"a", "Approve"}}})
	if e != nil || d.Nodes[0].ID != "a" {
		t.Fatalf("diagram=%+v err=%v", d, e)
	}
}
