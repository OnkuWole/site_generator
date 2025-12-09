package commands

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/user/ssg/internal/config"
	"github.com/user/ssg/internal/server"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve the site locally with live reload",
	Long:  `Start a local development server and watch for file changes.`,
	RunE:  runServe,
}

var serveFlags struct {
	port      int
	sourceDir string
	outputDir string
}

func init() {
	serveCmd.Flags().IntVarP(&serveFlags.port, "port", "p", 8080, "Port to serve on")
	serveCmd.Flags().StringVarP(&serveFlags.sourceDir, "source", "s", ".", "Source directory")
	serveCmd.Flags().StringVarP(&serveFlags.outputDir, "output", "o", "dist", "Output directory")
}

func runServe(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.LoadConfig(serveFlags.sourceDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Override settings from flags
	if serveFlags.outputDir != "" {
		cfg.OutputDir = serveFlags.outputDir
	}

	// Ensure output directory is absolute
	if !filepath.IsAbs(cfg.OutputDir) {
		cfg.OutputDir = filepath.Join(serveFlags.sourceDir, cfg.OutputDir)
	}

	fmt.Printf("Starting development server on http://localhost:%d\n", serveFlags.port)
	fmt.Println("Press Ctrl+C to stop")

	// Create and start server
	srv := server.NewServer(cfg, serveFlags.port)
	return srv.Start()
}

