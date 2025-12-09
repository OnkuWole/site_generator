package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/user/ssg/internal/builder"
	"github.com/user/ssg/internal/config"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the static site",
	Long:  `Parse Markdown files, apply templates, and generate the static site in the dist directory.`,
	RunE:  runBuild,
}

var buildFlags struct {
	sourceDir string
	outputDir string
}

func init() {
	buildCmd.Flags().StringVarP(&buildFlags.sourceDir, "source", "s", ".", "Source directory")
	buildCmd.Flags().StringVarP(&buildFlags.outputDir, "output", "o", "dist", "Output directory")
}

func runBuild(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.LoadConfig(buildFlags.sourceDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Override output dir if specified
	if buildFlags.outputDir != "" {
		cfg.OutputDir = buildFlags.outputDir
	}

	// Ensure output directory is absolute
	if !filepath.IsAbs(cfg.OutputDir) {
		cfg.OutputDir = filepath.Join(buildFlags.sourceDir, cfg.OutputDir)
	}

	fmt.Println("Building site...")
	fmt.Printf("Source: %s\n", buildFlags.sourceDir)
	fmt.Printf("Output: %s\n", cfg.OutputDir)

	// Create builder
	b := builder.NewBuilder(cfg)

	// Build the site
	if err := b.Build(); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	fmt.Println("✓ Site built successfully!")
	return nil
}

