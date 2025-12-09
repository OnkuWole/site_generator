package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/ssg/internal/version"
)

var rootCmd = &cobra.Command{
	Use:   "ssg",
	Short: "A fast and modern static site generator",
	Long: `SSG is a static site generator that converts Markdown files into a beautiful website.
	
It supports frontmatter, multiple templates, asset management, and live reloading
during development.`,
	Version: version.Version,
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(cleanCmd)
}

