package builder

import (
	"bytes"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// FrontMatter represents the YAML frontmatter of a Markdown file
type FrontMatter struct {
	Title   string    `yaml:"title"`
	Author  string    `yaml:"author"`
	Date    time.Time `yaml:"date"`
	Layout  string    `yaml:"layout"`
	Tags    []string  `yaml:"tags"`
	Draft   bool      `yaml:"draft"`
	Custom  map[string]interface{}
}

// ParseFrontMatter extracts YAML frontmatter and content from markdown
func ParseFrontMatter(content []byte) (*FrontMatter, []byte, error) {
	fm := &FrontMatter{
		Tags:   make([]string, 0),
		Custom: make(map[string]interface{}),
	}

	// Check if content starts with frontmatter delimiter
	if !bytes.HasPrefix(content, []byte("---\n")) && !bytes.HasPrefix(content, []byte("---\r\n")) {
		// No frontmatter, return entire content
		return fm, content, nil
	}

	// Find the end of frontmatter
	lines := bytes.SplitN(content, []byte("\n"), 2)
	if len(lines) < 2 {
		return fm, content, nil
	}

	remainder := lines[1]
	endDelim := []byte("\n---\n")
	endDelimAlt := []byte("\r\n---\r\n")
	endDelimAlt2 := []byte("\n---\r\n")

	endIdx := bytes.Index(remainder, endDelim)
	delimLen := len(endDelim)

	if endIdx == -1 {
		endIdx = bytes.Index(remainder, endDelimAlt)
		delimLen = len(endDelimAlt)
	}
	if endIdx == -1 {
		endIdx = bytes.Index(remainder, endDelimAlt2)
		delimLen = len(endDelimAlt2)
	}

	if endIdx == -1 {
		// No closing delimiter found
		return fm, content, nil
	}

	frontmatterData := remainder[:endIdx]
	markdownContent := remainder[endIdx+delimLen:]

	// Parse YAML into a generic map first to handle custom fields
	var rawData map[string]interface{}
	if err := yaml.Unmarshal(frontmatterData, &rawData); err != nil {
		return fm, content, err
	}

	// Parse again into structured FrontMatter
	if err := yaml.Unmarshal(frontmatterData, fm); err != nil {
		return fm, content, err
	}

	// Extract custom fields
	knownFields := map[string]bool{
		"title": true, "author": true, "date": true,
		"layout": true, "tags": true, "draft": true,
	}

	for key, value := range rawData {
		if !knownFields[key] {
			fm.Custom[key] = value
		}
	}

	return fm, markdownContent, nil
}

// ToMap converts FrontMatter to a map for template rendering
func (fm *FrontMatter) ToMap() map[string]interface{} {
	m := make(map[string]interface{})
	m["Title"] = fm.Title
	m["Author"] = fm.Author
	m["Layout"] = fm.Layout
	m["Tags"] = fm.Tags
	m["Draft"] = fm.Draft

	if !fm.Date.IsZero() {
		m["Date"] = fm.Date.Format("January 2, 2006")
		m["DateRaw"] = fm.Date
	}

	// Merge custom fields
	for k, v := range fm.Custom {
		// Capitalize first letter for template consistency
		key := strings.ToUpper(k[:1]) + k[1:]
		m[key] = v
	}

	return m
}

