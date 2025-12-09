package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove the dist directory",
	Long:  `Delete the output directory to clean up generated files.`,
	RunE:  runClean,
}

var cleanFlags struct {
	sourceDir string
	outputDir string
}

func init() {
	cleanCmd.Flags().StringVarP(&cleanFlags.sourceDir, "source", "s", ".", "Source directory")
	cleanCmd.Flags().StringVarP(&cleanFlags.outputDir, "output", "o", "dist", "Output directory")
}

func runClean(cmd *cobra.Command, args []string) error {
	outputPath := cleanFlags.outputDir
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(cleanFlags.sourceDir, outputPath)
	}

	// Check if directory exists
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		fmt.Printf("Output directory %s does not exist\n", outputPath)
		return nil
	}

	fmt.Printf("Removing %s...\n", outputPath)
	if err := os.RemoveAll(outputPath); err != nil {
		return fmt.Errorf("failed to remove directory: %w", err)
	}

	fmt.Println("✓ Cleaned successfully!")
	return nil
}

