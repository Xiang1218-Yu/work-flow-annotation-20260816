package main

import (
	"fmt"
	"github.com/Xiang1218-Yu/work-flow/internal/render"
	"github.com/Xiang1218-Yu/work-flow/internal/service"
	"github.com/Xiang1218-Yu/work-flow/internal/store"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: workflow-view <workflow.json>")
		os.Exit(2)
	}
	w, e := store.FileStore{}.Load(os.Args[1])
	if e == nil {
		var d service.Diagram
		d, e = service.Compile(w)
		if e == nil {
			fmt.Print(render.Mermaid(d))
		}
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
