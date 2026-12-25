package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/abelokoj/freeshowd/internal/schema"
)

func main() {
	root := "fixtures"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	doc, err := schema.LoadShowFile(filepath.Join(root, "shows", "amazing_grace.show.json"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "freeshowd starter error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("freeshowd clean-room MIT starter: loaded %q (%d slides)\n", doc.Name, len(doc.Slides))
}
