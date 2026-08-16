package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Xiang1218-Yu/work-flow/internal/web"
)

func webAddress() string {
	if v := os.Getenv("WORKFLOW_WEB_ADDR"); v != "" {
		return v
	}
	return ":8080"
}

func main() {
	addr := webAddress()
	fmt.Fprintln(os.Stderr, "listening on http://localhost"+addr)
	log.Fatal(web.New().ListenAndServe(addr))
}
