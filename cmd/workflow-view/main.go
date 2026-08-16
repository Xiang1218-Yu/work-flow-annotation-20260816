package main

import (
	"fmt"
	"github.com/Xiang1218-Yu/work-flow/internal/render"
	"github.com/Xiang1218-Yu/work-flow/internal/service"
	"github.com/Xiang1218-Yu/work-flow/internal/store"
	"os"
)

func renderWorkflow(path string) (string, error) {
	w, e := store.FileStore{}.Load(path)
	if e != nil {
		return "", e
	}
	d, e := service.Compile(w)
	if e != nil {
		return "", e
	}
	return render.Mermaid(d), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: workflow-view <workflow.json>")
		os.Exit(2)
	}
	out, e := renderWorkflow(os.Args[1])
	if e == nil {
		fmt.Print(out)
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
