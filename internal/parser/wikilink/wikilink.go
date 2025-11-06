package wikilink

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Node
type WikiLink struct {
	ast.BaseInline
	Target []byte
}

func (n *WikiLink) Kind() ast.NodeKind            { return KindWikiLink }
func (n *WikiLink) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

var KindWikiLink = ast.NewNodeKind("WikiLink")

// Parser
type wikiLinkParser struct{}

func (p *wikiLinkParser) Trigger() []byte { return []byte{'['} }

func (p *wikiLinkParser) Parse(parent ast.Node, reader text.Reader, pc parser.Context) ast.Node {
	line, _ := reader.PeekLine()
	if !bytes.HasPrefix(line, []byte("[[")) {
		return nil
	}
	end := bytes.Index(line, []byte("]]"))
	if end == -1 {
		return nil
	}
	target := line[2:end]
	node := &WikiLink{Target: target}
	reader.Advance(end + 2)
	return node
}

// Renderer
type wikiLinkRenderer struct{}

func (r *wikiLinkRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindWikiLink, r.renderWikiLink)
}

func (r *wikiLinkRenderer) renderWikiLink(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*WikiLink)
	if entering {
		w.WriteString(`<a class="wikilink" href="/notes/`)
		w.Write(n.Target)
		w.WriteString(`">`)
		w.Write(n.Target)
		w.WriteString(`</a>`)
	}
	return ast.WalkContinue, nil
}

// Extension entry
func Extension() goldmark.Extender {
	return &wikiLinkExt{}
}

type wikiLinkExt struct{}

func (e *wikiLinkExt) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithInlineParsers(
		util.Prioritized(&wikiLinkParser{}, 100),
	))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&wikiLinkRenderer{}, 100),
	))
}
