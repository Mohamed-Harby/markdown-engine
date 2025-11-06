package main

import (
	"fmt"
	"os"

	"github.com/Mohamed-Harby/markdown-engine/internal/parser"
	"github.com/Mohamed-Harby/markdown-engine/internal/parser/tag"
	"github.com/Mohamed-Harby/markdown-engine/internal/parser/wikilink"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: mdcli <file.md>")
		return
	}

	filePath := os.Args[1]
	content, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	md := parser.NewMarkdown(
		wikilink.Extension(),
		tag.Extension(),
	)

	html, err := parser.RenderMarkdown(md, content)
	if err != nil {
		panic(err)
	}

	fmt.Println(html)
}
