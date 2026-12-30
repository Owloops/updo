package deploy

import (
	"fmt"
	"strings"

	"github.com/Owloops/updo/aws"
	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

var _defaultRegions = aws.DefaultRegions()

var DeployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "deploy Lambda functions",
	Long:  "deploy Lambda functions for multi-region monitoring. AWS credentials are required.",
	Example: `  updo aws deploy --regions us-east-1,eu-west-1
  updo aws deploy --dry-run --regions us-east-1`,
	RunE: func(cmd *cobra.Command, args []string) error {
		regions, _ := cmd.Flags().GetStringSlice("regions")
		profile, _ := cmd.Flags().GetString("profile")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		sequential, _ := cmd.Flags().GetBool("sequential")

		if dryRun {
			utils.Log.Info(fmt.Sprintf("dry run: would deploy Lambda functions to regions: %s", strings.Join(regions, ", ")))
			if profile != "" {
				utils.Log.Info(fmt.Sprintf("using AWS profile: %s", profile))
			}
			utils.Log.Plain("function: updo-executor-{region}")
			utils.Log.Plain("IAM role: updo-lambda-execution-role (created if not exists)")
			utils.Log.Plain("runtime: provided.al2023 (ARM64)")
			utils.Log.Plain("memory: 128 MB, timeout: 30s")
			utils.Log.Hint(executionHint(regions, profile))
			return nil
		}

		if profile != "" {
			utils.Log.Info(fmt.Sprintf("using AWS profile: %s", profile))
		}

		results := aws.DeployToRegions(regions, aws.DeploymentOptions{
			Profile:    profile,
			Sequential: sequential,
		})

		successful, failed, failedRegions := processResults(results)

		if failed > 0 {
			utils.Log.Warn(fmt.Sprintf("deployment completed: %d successful, %d failed", successful, failed))
			utils.Log.Error(fmt.Sprintf("failed regions: %s", strings.Join(failedRegions, ", ")))
		} else {
			utils.Log.Success(fmt.Sprintf("deployed Lambda functions to %d regions", successful))
			utils.Log.Hint(fmt.Sprintf("run 'updo monitor --regions %s https://example.com' to start monitoring", strings.Join(regions, ",")))
		}

		if failed > 0 {
			return &cli.ExitError{Code: cli.ExitFailure}
		}

		return nil
	},
}

func executionHint(regions []string, profile string) string {
	hint := fmt.Sprintf("run 'updo aws deploy --regions %s", strings.Join(regions, ","))
	if profile != "" {
		hint += " --profile " + profile
	}
	return hint + "' to execute the deployment"
}

func processResults(results []aws.DeploymentResult) (int, int, []string) {
	return aws.ProcessResults(results)
}

func init() {
	DeployCmd.Flags().StringSlice("regions", _defaultRegions, "AWS regions to deploy to")
	DeployCmd.Flags().String("profile", "", "AWS profile to use")
	DeployCmd.Flags().Bool("dry-run", false, "show the deployment without executing it")
	DeployCmd.Flags().Bool("sequential", false, "deploy regions sequentially instead of in parallel")
}
