package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Xiang1218-Yu/work-flow/internal/web"
)

func main() {
	addr := ":8080"
	if v := os.Getenv("WORKFLOW_WEB_ADDR"); v != "" {
		addr = v
	}
	fmt.Fprintln(os.Stderr, "listening on http://localhost"+addr)
	log.Fatal(web.New().ListenAndServe(addr))
}
