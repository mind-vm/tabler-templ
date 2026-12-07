// Command llms rewrites the generated section of llms.txt (the package lists) from the Go sources and
// internal/catalog. Run it from the module root:
//
//	go run ./internal/catalog/llms
package main

import (
	"log"
	"os"
)

func main() {
	out, err := Update(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("llms.txt", out, 0o644); err != nil {
		log.Fatal(err)
	}
}
