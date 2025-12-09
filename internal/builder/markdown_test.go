package builder

import (
	"strings"
	"testing"
)

func TestNewMarkdownConverter(t *testing.T) {
	mc := NewMarkdownConverter(true)
	if mc == nil {
		t.Fatal("NewMarkdownConverter returned nil")
	}

	if mc.md == nil {
		t.Error("Markdown converter not initialized")
	}
}

func TestConvert(t *testing.T) {
	mc := NewMarkdownConverter(false)

	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:     "heading",
			input:    "# Hello World",
			contains: []string{"<h1", "Hello World", "</h1>"},
		},
		{
			name:     "paragraph",
			input:    "This is a paragraph.",
			contains: []string{"<p>", "This is a paragraph.", "</p>"},
		},
		{
			name:     "bold",
			input:    "This is **bold** text.",
			contains: []string{"<strong>", "bold", "</strong>"},
		},
		{
			name:     "italic",
			input:    "This is *italic* text.",
			contains: []string{"<em>", "italic", "</em>"},
		},
		{
			name:     "link",
			input:    "[Link](https://example.com)",
			contains: []string{"<a", "href=\"https://example.com\"", "Link", "</a>"},
		},
		{
			name:     "unordered list",
			input:    "- Item 1\n- Item 2",
			contains: []string{"<ul>", "<li>", "Item 1", "Item 2", "</li>", "</ul>"},
		},
		{
			name:     "ordered list",
			input:    "1. First\n2. Second",
			contains: []string{"<ol>", "<li>", "First", "Second", "</li>", "</ol>"},
		},
		{
			name:     "code inline",
			input:    "Use `code` here.",
			contains: []string{"<code>", "code", "</code>"},
		},
		{
			name:     "code block",
			input:    "```\ncode block\n```",
			contains: []string{"<pre>", "<code>", "code block", "</code>", "</pre>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html, err := mc.Convert([]byte(tt.input))
			if err != nil {
				t.Fatalf("Convert failed: %v", err)
			}

			htmlStr := string(html)
			for _, want := range tt.contains {
				if !strings.Contains(htmlStr, want) {
					t.Errorf("Output missing %q. Got: %s", want, htmlStr)
				}
			}
		})
	}
}

func TestConvertTable(t *testing.T) {
	mc := NewMarkdownConverter(false)

	input := `| Header 1 | Header 2 |
|----------|----------|
| Cell 1   | Cell 2   |`

	html, err := mc.Convert([]byte(input))
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	htmlStr := string(html)
	expected := []string{"<table>", "<thead>", "<th>", "Header 1", "Header 2", "<tbody>", "<td>", "Cell 1", "Cell 2"}

	for _, want := range expected {
		if !strings.Contains(htmlStr, want) {
			t.Errorf("Output missing %q", want)
		}
	}
}

func TestConvertStrikethrough(t *testing.T) {
	mc := NewMarkdownConverter(false)

	input := "~~strikethrough~~"
	html, err := mc.Convert([]byte(input))
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	htmlStr := string(html)
	if !strings.Contains(htmlStr, "<del>") || !strings.Contains(htmlStr, "strikethrough") {
		t.Error("Strikethrough not converted correctly")
	}
}

func TestConvertTaskList(t *testing.T) {
	mc := NewMarkdownConverter(false)

	input := `- [ ] Unchecked
- [x] Checked`

	html, err := mc.Convert([]byte(input))
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	htmlStr := string(html)
	if !strings.Contains(htmlStr, "checkbox") {
		t.Error("Task list not converted correctly")
	}
}

func TestConvertWithSyntaxHighlighting(t *testing.T) {
	mc := NewMarkdownConverter(true)

	input := "```go\npackage main\n```"
	html, err := mc.Convert([]byte(input))
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	htmlStr := string(html)
	if !strings.Contains(htmlStr, "package") || !strings.Contains(htmlStr, "main") {
		t.Error("Code not present in output")
	}
}

func TestConvertHeadings(t *testing.T) {
	mc := NewMarkdownConverter(false)

	tests := []struct {
		input string
		tag   string
	}{
		{"# H1", "h1"},
		{"## H2", "h2"},
		{"### H3", "h3"},
		{"#### H4", "h4"},
		{"##### H5", "h5"},
		{"###### H6", "h6"},
	}

	for _, tt := range tests {
		html, err := mc.Convert([]byte(tt.input))
		if err != nil {
			t.Fatalf("Convert failed: %v", err)
		}

		htmlStr := string(html)
		if !strings.Contains(htmlStr, "<"+tt.tag) || !strings.Contains(htmlStr, "</"+tt.tag+">") {
			t.Errorf("Expected <%s> tags for input %q", tt.tag, tt.input)
		}
	}
}

