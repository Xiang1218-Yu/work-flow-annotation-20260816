package domain

import "testing"

func TestValidateRejectsEdgeWithOneUnknownEndpoint(t *testing.T) {
	w := Workflow{Name: "x", Nodes: []Node{{ID: "a", Label: "A"}}, Edges: []Edge{{From: "a", To: "missing"}}}
	if err := w.Validate(); err == nil {
		t.Fatal("expected unknown endpoint error")
	}
}
