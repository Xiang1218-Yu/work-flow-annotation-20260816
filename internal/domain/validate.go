package domain

import "fmt"

func (w Workflow) Validate() error {
	if w.Name == "" {
		return fmt.Errorf("workflow name is required")
	}
	ids := map[string]bool{}
	for _, n := range w.Nodes {
		if n.ID == "" || n.Label == "" || ids[n.ID] {
			return fmt.Errorf("invalid node")
		}
		ids[n.ID] = true
	}
	if len(ids) == 0 {
		return fmt.Errorf("workflow needs a node")
	}
	for _, e := range w.Edges {
		if !ids[e.From] && !ids[e.To] {
			return fmt.Errorf("edge references unknown node")
		}
	}
	return nil
}
