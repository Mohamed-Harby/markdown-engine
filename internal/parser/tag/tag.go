package tag

import (
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Tag struct {
	ast.BaseInline
	Name []byte
}

func (n *Tag) Kind() ast.NodeKind            { return KindTag }
func (n *Tag) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

var KindTag = ast.NewNodeKind("Tag")

type tagParser struct{}

func (p *tagParser) Trigger() []byte { return []byte{'#'} }

func (p *tagParser) Parse(parent ast.Node, reader text.Reader, pc parser.Context) ast.Node {
	line, _ := reader.PeekLine()
	if len(line) < 2 || !unicode.IsLetter(rune(line[1])) {
		return nil
	}
	end := 1
	for end < len(line) && (unicode.IsLetter(rune(line[end])) || unicode.IsDigit(rune(line[end])) || line[end] == '_') {
		end++
	}
	tag := line[1:end]
	node := &Tag{Name: tag}
	reader.Advance(end)
	return node
}

type tagRenderer struct{}

func (r *tagRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindTag, r.renderTag)
}

func (r *tagRenderer) renderTag(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*Tag)
	if entering {
		w.WriteString(`<span class="tag">#`)
		w.Write(n.Name)
		w.WriteString(`</span>`)
	}
	return ast.WalkContinue, nil
}

func Extension() goldmark.Extender {
	return &tagExt{}
}

type tagExt struct{}

func (e *tagExt) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithInlineParsers(
		util.Prioritized(&tagParser{}, 100),
	))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&tagRenderer{}, 100),
	))
}
