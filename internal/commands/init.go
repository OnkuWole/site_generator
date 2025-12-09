package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/user/ssg/internal/scaffold"
)

var initCmd = &cobra.Command{
	Use:   "init [directory]",
	Short: "Initialize a new site project",
	Long:  `Create a new site with sample content, templates, and assets.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	targetDir := "."
	if len(args) > 0 {
		targetDir = args[0]
	}

	// Check if directory exists and is not empty
	if exists, err := dirExists(targetDir); err != nil {
		return err
	} else if exists {
		entries, err := os.ReadDir(targetDir)
		if err != nil {
			return fmt.Errorf("failed to read directory: %w", err)
		}
		if len(entries) > 0 {
			return fmt.Errorf("directory %s is not empty", targetDir)
		}
	}

	// Create the directory if it doesn't exist
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	fmt.Printf("Initializing new site in %s\n", targetDir)

	// Scaffold the project
	if err := scaffold.CreateProject(targetDir); err != nil {
		return fmt.Errorf("failed to scaffold project: %w", err)
	}

	fmt.Println("✓ Project initialized successfully!")
	fmt.Println("\nNext steps:")
	if targetDir != "." {
		fmt.Printf("  cd %s\n", targetDir)
	}
	fmt.Println("  ssg build")
	fmt.Println("  ssg serve")

	return nil
}

func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

