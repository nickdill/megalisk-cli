package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var devCmd = &cobra.Command{
	Use:   "dev",
	Short: "Start all megalisk services in development mode",
	RunE:  runDev,
}

func runDev(cmd *cobra.Command, args []string) error {
	script := ".megalisk/dev.sh"
	if _, err := os.Stat(script); os.IsNotExist(err) {
		return fmt.Errorf("no .megalisk/dev.sh found — add a dev.sh to your .megalisk/ directory")
	}

	c := exec.Command("sh", script)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	return c.Run()
}
