package aws

import (
	"github.com/spf13/cobra"

	"github.com/Owloops/updo/cmd/aws/deploy"
	"github.com/Owloops/updo/cmd/aws/destroy"
	"github.com/Owloops/updo/cmd/aws/list"
)

var AWSCmd = &cobra.Command{
	Use:   "aws",
	Short: "manage AWS Lambda multi-region probes",
	Long:  "deploy, list, and remove Lambda functions used for multi-region monitoring.",
	Example: `  updo aws deploy --regions us-east-1,eu-west-1
  updo aws list
  updo aws destroy --regions all`,
}

func init() {
	AWSCmd.AddCommand(deploy.DeployCmd)
	AWSCmd.AddCommand(destroy.DestroyCmd)
	AWSCmd.AddCommand(list.ListCmd)
}
