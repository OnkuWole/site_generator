package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the site configuration
type Config struct {
	SiteTitle       string            `yaml:"site_title"`
	BaseURL         string            `yaml:"base_url"`
	ContentDir      string            `yaml:"content_dir"`
	TemplateDir     string            `yaml:"template_dir"`
	AssetDir        string            `yaml:"asset_dir"`
	OutputDir       string            `yaml:"output_dir"`
	DefaultLayout   string            `yaml:"default_layout"`
	SyntaxHighlight bool              `yaml:"syntax_highlight"`
	Metadata        map[string]string `yaml:"metadata"`
	SourceDir       string            `yaml:"-"` // Not in config file
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		SiteTitle:       "My Static Site",
		BaseURL:         "/",
		ContentDir:      "content",
		TemplateDir:     "templates",
		AssetDir:        "assets",
		OutputDir:       "dist",
		DefaultLayout:   "base",
		SyntaxHighlight: true,
		Metadata:        make(map[string]string),
	}
}

// LoadConfig loads configuration from a file or returns default config
func LoadConfig(sourceDir string) (*Config, error) {
	cfg := DefaultConfig()
	cfg.SourceDir = sourceDir

	configPath := filepath.Join(sourceDir, "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// No config file, use defaults
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	cfg.SourceDir = sourceDir
	return cfg, nil
}

// ContentPath returns the absolute path to the content directory
func (c *Config) ContentPath() string {
	if filepath.IsAbs(c.ContentDir) {
		return c.ContentDir
	}
	return filepath.Join(c.SourceDir, c.ContentDir)
}

// TemplatePath returns the absolute path to the template directory
func (c *Config) TemplatePath() string {
	if filepath.IsAbs(c.TemplateDir) {
		return c.TemplateDir
	}
	return filepath.Join(c.SourceDir, c.TemplateDir)
}

// AssetPath returns the absolute path to the asset directory
func (c *Config) AssetPath() string {
	if filepath.IsAbs(c.AssetDir) {
		return c.AssetDir
	}
	return filepath.Join(c.SourceDir, c.AssetDir)
}

