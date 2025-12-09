package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.SiteTitle != "My Static Site" {
		t.Error("Default site title incorrect")
	}

	if cfg.ContentDir != "content" {
		t.Error("Default content dir incorrect")
	}

	if cfg.TemplateDir != "templates" {
		t.Error("Default template dir incorrect")
	}

	if cfg.AssetDir != "assets" {
		t.Error("Default asset dir incorrect")
	}

	if cfg.OutputDir != "dist" {
		t.Error("Default output dir incorrect")
	}

	if cfg.DefaultLayout != "base" {
		t.Error("Default layout incorrect")
	}

	if !cfg.SyntaxHighlight {
		t.Error("Syntax highlighting should be enabled by default")
	}
}

func TestLoadConfigNoFile(t *testing.T) {
	tmpDir := t.TempDir()

	cfg, err := LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// Should return default config
	if cfg.SiteTitle != "My Static Site" {
		t.Error("Should return default config when file doesn't exist")
	}

	if cfg.SourceDir != tmpDir {
		t.Error("SourceDir not set correctly")
	}
}

func TestLoadConfigWithFile(t *testing.T) {
	tmpDir := t.TempDir()

	configContent := `site_title: "Custom Site"
base_url: "https://example.com"
content_dir: "posts"
syntax_highlight: false
`

	configPath := filepath.Join(tmpDir, "config.yaml")
	err := os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}

	cfg, err := LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.SiteTitle != "Custom Site" {
		t.Errorf("SiteTitle = %q, want %q", cfg.SiteTitle, "Custom Site")
	}

	if cfg.BaseURL != "https://example.com" {
		t.Error("BaseURL not loaded correctly")
	}

	if cfg.ContentDir != "posts" {
		t.Error("ContentDir not loaded correctly")
	}

	if cfg.SyntaxHighlight {
		t.Error("SyntaxHighlight should be false")
	}

	if cfg.SourceDir != tmpDir {
		t.Error("SourceDir not set correctly")
	}
}

func TestContentPath(t *testing.T) {
	cfg := &Config{
		SourceDir:  "/home/user/site",
		ContentDir: "content",
	}

	path := cfg.ContentPath()
	expected := filepath.Join("/home/user/site", "content")

	if path != expected {
		t.Errorf("ContentPath = %q, want %q", path, expected)
	}
}

func TestTemplatePath(t *testing.T) {
	cfg := &Config{
		SourceDir:   "/home/user/site",
		TemplateDir: "templates",
	}

	path := cfg.TemplatePath()
	expected := filepath.Join("/home/user/site", "templates")

	if path != expected {
		t.Errorf("TemplatePath = %q, want %q", path, expected)
	}
}

func TestAssetPath(t *testing.T) {
	cfg := &Config{
		SourceDir: "/home/user/site",
		AssetDir:  "assets",
	}

	path := cfg.AssetPath()
	expected := filepath.Join("/home/user/site", "assets")

	if path != expected {
		t.Errorf("AssetPath = %q, want %q", path, expected)
	}
}

func TestAbsolutePaths(t *testing.T) {
	cfg := &Config{
		SourceDir:   "/home/user/site",
		ContentDir:  "/absolute/content",
		TemplateDir: "/absolute/templates",
		AssetDir:    "/absolute/assets",
	}

	if cfg.ContentPath() != "/absolute/content" {
		t.Error("Absolute ContentPath not preserved")
	}

	if cfg.TemplatePath() != "/absolute/templates" {
		t.Error("Absolute TemplatePath not preserved")
	}

	if cfg.AssetPath() != "/absolute/assets" {
		t.Error("Absolute AssetPath not preserved")
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()

	invalidContent := `site_title: "Test
invalid yaml here
`

	configPath := filepath.Join(tmpDir, "config.yaml")
	os.WriteFile(configPath, []byte(invalidContent), 0644)

	_, err := LoadConfig(tmpDir)
	if err == nil {
		t.Error("Should return error for invalid YAML")
	}
}

func TestLoadConfigWithMetadata(t *testing.T) {
	tmpDir := t.TempDir()

	configContent := `site_title: "Test Site"
metadata:
  author: "John Doe"
  email: "john@example.com"
`

	configPath := filepath.Join(tmpDir, "config.yaml")
	os.WriteFile(configPath, []byte(configContent), 0644)

	cfg, err := LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Metadata["author"] != "John Doe" {
		t.Error("Metadata author not loaded")
	}

	if cfg.Metadata["email"] != "john@example.com" {
		t.Error("Metadata email not loaded")
	}
}

