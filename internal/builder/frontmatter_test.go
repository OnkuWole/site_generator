package builder

import (
	"testing"
	"time"
)

func TestParseFrontMatter(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantTitle   string
		wantAuthor  string
		wantLayout  string
		wantTags    int
		wantContent string
	}{
		{
			name: "basic frontmatter",
			content: `---
title: "Test Post"
author: "John Doe"
layout: "post"
tags: ["tag1", "tag2"]
---

# Hello

This is content.`,
			wantTitle:   "Test Post",
			wantAuthor:  "John Doe",
			wantLayout:  "post",
			wantTags:    2,
			wantContent: "# Hello\n\nThis is content.",
		},
		{
			name: "no frontmatter",
			content: `# Just Content

No frontmatter here.`,
			wantTitle:   "",
			wantAuthor:  "",
			wantLayout:  "",
			wantTags:    0,
			wantContent: "# Just Content\n\nNo frontmatter here.",
		},
		{
			name: "with date",
			content: `---
title: "Dated Post"
date: 2024-01-15T10:00:00Z
---

Content here.`,
			wantTitle:   "Dated Post",
			wantContent: "Content here.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm, content, err := ParseFrontMatter([]byte(tt.content))
			if err != nil {
				t.Fatalf("ParseFrontMatter failed: %v", err)
			}

			if fm.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", fm.Title, tt.wantTitle)
			}

			if fm.Author != tt.wantAuthor {
				t.Errorf("Author = %q, want %q", fm.Author, tt.wantAuthor)
			}

			if fm.Layout != tt.wantLayout {
				t.Errorf("Layout = %q, want %q", fm.Layout, tt.wantLayout)
			}

			if len(fm.Tags) != tt.wantTags {
				t.Errorf("Tags count = %d, want %d", len(fm.Tags), tt.wantTags)
			}

			if string(content) != tt.wantContent {
				t.Errorf("Content = %q, want %q", string(content), tt.wantContent)
			}
		})
	}
}

func TestFrontMatterToMap(t *testing.T) {
	fm := &FrontMatter{
		Title:  "Test Title",
		Author: "Test Author",
		Date:   time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
		Layout: "post",
		Tags:   []string{"tag1", "tag2"},
		Custom: map[string]interface{}{
			"category": "tech",
			"series":   "tutorials",
		},
	}

	m := fm.ToMap()

	if m["Title"] != "Test Title" {
		t.Error("Title not mapped correctly")
	}

	if m["Author"] != "Test Author" {
		t.Error("Author not mapped correctly")
	}

	if m["Layout"] != "post" {
		t.Error("Layout not mapped correctly")
	}

	tags, ok := m["Tags"].([]string)
	if !ok || len(tags) != 2 {
		t.Error("Tags not mapped correctly")
	}

	if m["Category"] != "tech" {
		t.Error("Custom field 'category' not mapped correctly")
	}

	if m["Series"] != "tutorials" {
		t.Error("Custom field 'series' not mapped correctly")
	}

	if m["Date"] == nil {
		t.Error("Date not mapped")
	}
}

func TestParseFrontMatterDraft(t *testing.T) {
	content := `---
title: "Draft Post"
draft: true
---

Draft content.`

	fm, _, err := ParseFrontMatter([]byte(content))
	if err != nil {
		t.Fatalf("ParseFrontMatter failed: %v", err)
	}

	if !fm.Draft {
		t.Error("Draft flag not set correctly")
	}
}

func TestParseFrontMatterCustomFields(t *testing.T) {
	content := `---
title: "Custom Post"
custom_field: "custom value"
number_field: 42
---

Content.`

	fm, _, err := ParseFrontMatter([]byte(content))
	if err != nil {
		t.Fatalf("ParseFrontMatter failed: %v", err)
	}

	if fm.Custom["custom_field"] != "custom value" {
		t.Error("Custom string field not parsed")
	}

	if fm.Custom["number_field"] != 42 {
		t.Error("Custom number field not parsed")
	}
}

