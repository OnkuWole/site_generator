package builder

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TemplateRenderer handles template rendering
type TemplateRenderer struct {
	templates map[string]*template.Template
	baseDir   string
}

// NewTemplateRenderer creates a new template renderer
func NewTemplateRenderer(templateDir string) (*TemplateRenderer, error) {
	tr := &TemplateRenderer{
		templates: make(map[string]*template.Template),
		baseDir:   templateDir,
	}

	if err := tr.loadTemplates(); err != nil {
		return nil, err
	}

	return tr, nil
}

// loadTemplates loads all templates from the template directory
func (tr *TemplateRenderer) loadTemplates() error {
	if _, err := os.Stat(tr.baseDir); os.IsNotExist(err) {
		return fmt.Errorf("template directory does not exist: %s", tr.baseDir)
	}

	funcMap := template.FuncMap{
		"formatDate": func(t time.Time, format string) string {
			return t.Format(format)
		},
		"now": time.Now,
		"join": strings.Join,
		"lower": strings.ToLower,
		"upper": strings.ToUpper,
		"title": strings.Title,
	}

	return filepath.Walk(tr.baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if ext != ".html" && ext != ".tmpl" {
			return nil
		}

		relPath, err := filepath.Rel(tr.baseDir, path)
		if err != nil {
			return err
		}

		// Use base name without extension as template name
		name := strings.TrimSuffix(relPath, ext)
		name = strings.ReplaceAll(name, string(filepath.Separator), "/")

		tmpl, err := template.New(name).Funcs(funcMap).ParseFiles(path)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", path, err)
		}

		tr.templates[name] = tmpl
		return nil
	})
}

// Render renders a template with the given data
func (tr *TemplateRenderer) Render(templateName string, data map[string]interface{}) ([]byte, error) {
	tmpl, ok := tr.templates[templateName]
	if !ok {
		return nil, fmt.Errorf("template not found: %s", templateName)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to render template %s: %w", templateName, err)
	}

	return buf.Bytes(), nil
}

// HasTemplate checks if a template exists
func (tr *TemplateRenderer) HasTemplate(name string) bool {
	_, ok := tr.templates[name]
	return ok
}

