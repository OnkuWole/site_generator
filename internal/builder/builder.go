package builder

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/user/ssg/internal/config"
)

// Page represents a single page in the site
type Page struct {
	SourcePath   string
	OutputPath   string
	FrontMatter  *FrontMatter
	Content      []byte
	HTMLContent  []byte
	RelativePath string
	URL          string
}

// Builder handles the site building process
type Builder struct {
	config    *config.Config
	converter *MarkdownConverter
	renderer  *TemplateRenderer
	pages     []*Page
}

// NewBuilder creates a new site builder
func NewBuilder(cfg *config.Config) *Builder {
	return &Builder{
		config:    cfg,
		converter: NewMarkdownConverter(cfg.SyntaxHighlight),
		pages:     make([]*Page, 0),
	}
}

// Build builds the entire site
func (b *Builder) Build() error {
	// Clean output directory
	if err := os.RemoveAll(b.config.OutputDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to clean output directory: %w", err)
	}

	// Create output directory
	if err := os.MkdirAll(b.config.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Load templates
	renderer, err := NewTemplateRenderer(b.config.TemplatePath())
	if err != nil {
		// If templates directory doesn't exist, use embedded default
		return fmt.Errorf("failed to load templates: %w", err)
	}
	b.renderer = renderer

	// Process content files
	if err := b.processContent(); err != nil {
		return fmt.Errorf("failed to process content: %w", err)
	}

	// Copy assets
	if err := b.copyAssets(); err != nil {
		return fmt.Errorf("failed to copy assets: %w", err)
	}

	return nil
}

// processContent processes all markdown files in the content directory
func (b *Builder) processContent() error {
	contentDir := b.config.ContentPath()

	if _, err := os.Stat(contentDir); os.IsNotExist(err) {
		return fmt.Errorf("content directory does not exist: %s", contentDir)
	}

	return filepath.Walk(contentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Only process markdown files
		ext := filepath.Ext(path)
		if ext != ".md" && ext != ".markdown" {
			return nil
		}

		return b.processFile(path, contentDir)
	})
}

// processFile processes a single markdown file
func (b *Builder) processFile(path string, contentDir string) error {
	// Read file content
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", path, err)
	}

	// Parse frontmatter
	fm, markdown, err := ParseFrontMatter(content)
	if err != nil {
		return fmt.Errorf("failed to parse frontmatter in %s: %w", path, err)
	}

	// Skip draft pages
	if fm.Draft {
		fmt.Printf("Skipping draft: %s\n", path)
		return nil
	}

	// Convert markdown to HTML
	html, err := b.converter.Convert(markdown)
	if err != nil {
		return fmt.Errorf("failed to convert markdown in %s: %w", path, err)
	}

	// Determine output path
	relPath, err := filepath.Rel(contentDir, path)
	if err != nil {
		return err
	}

	// Change extension to .html
	outputPath := strings.TrimSuffix(relPath, filepath.Ext(relPath)) + ".html"
	outputPath = filepath.Join(b.config.OutputDir, outputPath)

	// Determine URL
	url := strings.TrimSuffix(relPath, filepath.Ext(relPath))
	url = strings.ReplaceAll(url, string(filepath.Separator), "/")
	if !strings.HasPrefix(url, "/") {
		url = "/" + url
	}

	// Create page
	page := &Page{
		SourcePath:   path,
		OutputPath:   outputPath,
		FrontMatter:  fm,
		Content:      markdown,
		HTMLContent:  html,
		RelativePath: relPath,
		URL:          url,
	}

	b.pages = append(b.pages, page)

	// Render page
	if err := b.renderPage(page); err != nil {
		return fmt.Errorf("failed to render page %s: %w", path, err)
	}

	fmt.Printf("  ✓ %s -> %s\n", relPath, outputPath)
	return nil
}

// renderPage renders a page using the appropriate template
func (b *Builder) renderPage(page *Page) error {
	// Determine which layout to use
	layout := page.FrontMatter.Layout
	if layout == "" {
		layout = b.config.DefaultLayout
	}

	// Check if template exists
	if !b.renderer.HasTemplate(layout) {
		return fmt.Errorf("template not found: %s", layout)
	}

	// Prepare template data
	data := map[string]interface{}{
		"Content":   string(page.HTMLContent),
		"Site":      b.getSiteData(),
		"Page":      page.FrontMatter.ToMap(),
		"URL":       page.URL,
		"PageTitle": page.FrontMatter.Title,
	}

	// Render template
	rendered, err := b.renderer.Render(layout, data)
	if err != nil {
		return err
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(page.OutputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write output file
	if err := os.WriteFile(page.OutputPath, rendered, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// getSiteData returns site-level data for templates
func (b *Builder) getSiteData() map[string]interface{} {
	return map[string]interface{}{
		"Title":   b.config.SiteTitle,
		"BaseURL": b.config.BaseURL,
		"Pages":   b.getPagesList(),
	}
}

// getPagesList returns a list of all pages for navigation
func (b *Builder) getPagesList() []map[string]interface{} {
	pages := make([]map[string]interface{}, 0, len(b.pages))
	for _, page := range b.pages {
		pages = append(pages, map[string]interface{}{
			"Title": page.FrontMatter.Title,
			"URL":   page.URL,
			"Date":  page.FrontMatter.Date,
			"Tags":  page.FrontMatter.Tags,
		})
	}
	return pages
}

// copyAssets copies all assets to the output directory
func (b *Builder) copyAssets() error {
	assetDir := b.config.AssetPath()

	if _, err := os.Stat(assetDir); os.IsNotExist(err) {
		// No assets directory, skip
		return nil
	}

	return filepath.Walk(assetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Determine relative path
		relPath, err := filepath.Rel(assetDir, path)
		if err != nil {
			return err
		}

		// Determine output path
		outputPath := filepath.Join(b.config.OutputDir, "assets", relPath)

		// Create output directory
		outputDir := filepath.Dir(outputPath)
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return err
		}

		// Copy file
		return copyFile(path, outputPath)
	})
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	return destFile.Sync()
}

