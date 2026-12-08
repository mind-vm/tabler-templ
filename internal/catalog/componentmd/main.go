// Command componentmd rewrites docs/components: one Markdown page per package (component, support
// package and block) with import path, description, exported components, props and constants, read
// from the Go sources, plus an index. Run it from the module root:
//
//	go run ./internal/catalog/componentmd
package main

import "log"

func main() {
	files, err := Generate(".")
	if err != nil {
		log.Fatal(err)
	}
	if err := Write(".", files); err != nil {
		log.Fatal(err)
	}
}
