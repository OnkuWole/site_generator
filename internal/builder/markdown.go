package builder

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	highlighting "github.com/yuin/goldmark-highlighting"
)

// MarkdownConverter handles conversion of Markdown to HTML
type MarkdownConverter struct {
	md goldmark.Markdown
}

// NewMarkdownConverter creates a new Markdown converter
func NewMarkdownConverter(syntaxHighlight bool) *MarkdownConverter {
	extensions := []goldmark.Extender{
		extension.GFM,        // GitHub Flavored Markdown
		extension.Table,      // Tables
		extension.Strikethrough,
		extension.Linkify,
		extension.TaskList,
	}

	if syntaxHighlight {
		extensions = append(extensions, highlighting.NewHighlighting(
			highlighting.WithStyle("monokai"),
			highlighting.WithFormatOptions(),
		))
	}

	md := goldmark.New(
		goldmark.WithExtensions(extensions...),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
			html.WithUnsafe(), // Allow raw HTML
		),
	)

	return &MarkdownConverter{md: md}
}

// Convert converts Markdown content to HTML
func (mc *MarkdownConverter) Convert(markdown []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := mc.md.Convert(markdown, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

