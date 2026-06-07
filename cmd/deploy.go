package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy to EC2 via AWS CodeDeploy (coming soon)",
	RunE:  runDeploy,
}

func runDeploy(cmd *cobra.Command, args []string) error {
	fmt.Println("'megalisk deploy' is not yet implemented.")
	fmt.Println("To deploy manually: push a tag and let your CI/CD pipeline handle it.")
	return nil
}
