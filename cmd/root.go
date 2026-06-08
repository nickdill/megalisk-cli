package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

const banner = `┏┳┓┏━╸┏━╸┏━┓╻  ╻┏━┓╻┏
┃┃┃┣╸ ┃╺┓┣━┫┃  ┃┗━┓┣┻┓
╹ ╹┗━╸┗━┛╹ ╹┗━╸╹┗━┛╹ ╹`

var rootCmd = &cobra.Command{
	Use:     "mega",
	Short:   "Megalisk — monolithic container orchestration made simple",
	Version: version,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(banner)
		fmt.Println()
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(devCmd)
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(debugCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(downCmd)
}
