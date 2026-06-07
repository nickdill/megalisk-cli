package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new megalisk module in the current project",
	Args:  cobra.ExactArgs(1),
	RunE:  runCreate,
}

func runCreate(cmd *cobra.Command, args []string) error {
	name := args[0]
	base, err := os.Getwd()
	if err != nil {
		return err
	}

	moduleDir := filepath.Join(base, "modules", name, ".megalisk")
	if err := os.MkdirAll(moduleDir, 0755); err != nil {
		return fmt.Errorf("could not create module directory: %w", err)
	}

	files := map[string]string{
		filepath.Join("modules", name, ".megalisk", "setup.sh"): moduleSetupSHTemplate,
		filepath.Join("modules", name, ".megalisk", "run.sh"):   moduleRunSHTemplate,
	}

	for rel, content := range files {
		full := filepath.Join(base, rel)
		if err := os.WriteFile(full, []byte(content), 0755); err != nil {
			return fmt.Errorf("could not write %s: %w", rel, err)
		}
		fmt.Printf("  create %s\n", rel)
	}

	fmt.Printf("\nModule '%s' created.\n", name)
	fmt.Printf("Add it to megalisk.yml under 'modules:' to include it in your project.\n")
	return nil
}

const moduleSetupSHTemplate = `#!/bin/sh
set -e
# Module setup — runs once during megalisk setup
echo "[Module] Setup complete."
`

const moduleRunSHTemplate = `#!/bin/sh
set -e
# Module run — called by megalisk run
echo "[Module] Starting..."
`
