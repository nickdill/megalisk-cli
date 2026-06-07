package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build docker images for all modules (coming soon)",
	RunE:  runBuild,
}

func runBuild(cmd *cobra.Command, args []string) error {
	fmt.Println("'megalisk build' is not yet implemented.")
	fmt.Println("To build manually: docker build -t <image> <module-dir>")
	return nil
}
