package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

// sourceDir is set at build time via -ldflags
var sourceDir string

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Pull latest changes and rebuild the CLI",
	RunE:  runUpdate,
}

func runUpdate(cmd *cobra.Command, args []string) error {
	if sourceDir == "" {
		return fmt.Errorf("'mega update' only works for source installs.\nTo update a binary install, re-run the installer:\n  curl -fsSL https://raw.githubusercontent.com/nickdill/megalisk-cli/main/install.sh | bash")
	}

	script := filepath.Join(sourceDir, "update.sh")
	if _, err := os.Stat(script); os.IsNotExist(err) {
		return fmt.Errorf("update.sh not found at %s", script)
	}

	c := exec.Command("sh", script)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	return c.Run()
}
