package render

import (
	"fmt"
	"github.com/Xiang1218-Yu/work-flow/internal/service"
	"strings"
)

func Mermaid(d service.Diagram) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	for _, n := range d.Nodes {
		fmt.Fprintf(&b, "  %s[%s]\n", n.ID, n.Label)
	}

	return b.String()
}
