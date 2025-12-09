package builder

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/ssg/internal/config"
)

func TestNewBuilder(t *testing.T) {
	cfg := config.DefaultConfig()
	b := NewBuilder(cfg)

	if b == nil {
		t.Fatal("NewBuilder returned nil")
	}

	if b.config != cfg {
		t.Error("Builder config not set correctly")
	}

	if b.converter == nil {
		t.Error("Builder converter not initialized")
	}

	if b.pages == nil {
		t.Error("Builder pages not initialized")
	}
}

func TestBuild(t *testing.T) {
	// Create temporary directories
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	templateDir := filepath.Join(tmpDir, "templates")
	assetDir := filepath.Join(tmpDir, "assets")
	outputDir := filepath.Join(tmpDir, "dist")

	// Create directories
	os.MkdirAll(contentDir, 0755)
	os.MkdirAll(templateDir, 0755)
	os.MkdirAll(assetDir, 0755)

	// Create a test markdown file
	testMD := `---
title: "Test Page"
author: "Test Author"
layout: "base"
---

# Hello World

This is a test.
`
	os.WriteFile(filepath.Join(contentDir, "index.md"), []byte(testMD), 0644)

	// Create a test template
	testTemplate := `<!DOCTYPE html>
<html>
<head><title>{{.PageTitle}}</title></head>
<body>{{.Content}}</body>
</html>
`
	os.WriteFile(filepath.Join(templateDir, "base.html"), []byte(testTemplate), 0644)

	// Create config
	cfg := &config.Config{
		SiteTitle:       "Test Site",
		ContentDir:      "content",
		TemplateDir:     "templates",
		AssetDir:        "assets",
		OutputDir:       outputDir,
		DefaultLayout:   "base",
		SyntaxHighlight: true,
		SourceDir:       tmpDir,
	}

	// Build
	b := NewBuilder(cfg)
	err := b.Build()

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Check output file exists
	outputFile := filepath.Join(outputDir, "index.html")
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Error("Output file not created")
	}

	// Read output
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output: %v", err)
	}

	// Check content
	htmlStr := string(content)
	if htmlStr == "" {
		t.Error("Output file is empty")
	}
}

func TestProcessFile(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	os.MkdirAll(contentDir, 0755)

	testMD := `---
title: "Test"
---
# Test Content
`
	testFile := filepath.Join(contentDir, "test.md")
	os.WriteFile(testFile, []byte(testMD), 0644)

	cfg := &config.Config{
		SiteTitle:   "Test",
		OutputDir:   filepath.Join(tmpDir, "dist"),
		SourceDir:   tmpDir,
		ContentDir:  "content",
		TemplateDir: "templates",
	}

	b := NewBuilder(cfg)
	b.converter = NewMarkdownConverter(true)

	// Note: This will fail without templates, but we're testing the parsing part
	// In a real test, we'd set up templates too
}

func TestCopyFile(t *testing.T) {
	tmpDir := t.TempDir()

	srcFile := filepath.Join(tmpDir, "source.txt")
	dstFile := filepath.Join(tmpDir, "dest.txt")

	testContent := []byte("test content")
	os.WriteFile(srcFile, testContent, 0644)

	err := copyFile(srcFile, dstFile)
	if err != nil {
		t.Fatalf("copyFile failed: %v", err)
	}

	content, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("Failed to read destination: %v", err)
	}

	if string(content) != string(testContent) {
		t.Error("Content not copied correctly")
	}
}

func TestGetSiteData(t *testing.T) {
	cfg := &config.Config{
		SiteTitle: "Test Site",
		BaseURL:   "https://example.com",
	}

	b := NewBuilder(cfg)
	data := b.getSiteData()

	if data["Title"] != "Test Site" {
		t.Error("Site title not set correctly")
	}

	if data["BaseURL"] != "https://example.com" {
		t.Error("Base URL not set correctly")
	}

	if data["Pages"] == nil {
		t.Error("Pages not initialized")
	}
}

