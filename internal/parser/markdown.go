package parser

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// NewMarkdown creates a goldmark Markdown processor with our custom extensions.
func NewMarkdown(extensions ...goldmark.Extender) goldmark.Markdown {
	all := []goldmark.Extender{
		extension.GFM, // Adds tables, task lists, etc.
	}
	all = append(all, extensions...)

	return goldmark.New(
		goldmark.WithExtensions(all...),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
		),
	)
}

// RenderMarkdown converts Markdown text to HTML.
func RenderMarkdown(md goldmark.Markdown, src []byte) (string, error) {
	var buf bytes.Buffer
	if err := md.Convert(src, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
