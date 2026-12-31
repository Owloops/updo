package destroy

import (
	"fmt"
	"strings"

	"github.com/Owloops/updo/aws"
	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

var _defaultRegions = aws.DefaultRegions()

var DestroyCmd = &cobra.Command{
	Use:   "destroy",
	Short: "remove Lambda functions",
	Long:  "remove Lambda functions from AWS regions. Use --regions all to include every deployed region.",
	Example: `  updo aws destroy --regions us-east-1,eu-west-1
  updo aws destroy --dry-run --regions us-east-1
  updo aws destroy --regions all`,
	RunE: func(cmd *cobra.Command, args []string) error {
		regions, _ := cmd.Flags().GetStringSlice("regions")
		profile, _ := cmd.Flags().GetString("profile")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		sequential, _ := cmd.Flags().GetBool("sequential")

		if len(regions) == 1 && regions[0] == "all" {
			deployedRegions, err := aws.GetDeployedRegions(profile)
			if err != nil {
				return &cli.ExitError{Code: cli.ExitFailure, Err: fmt.Errorf("failed to discover deployed regions: %w", err)}
			}
			if len(deployedRegions) == 0 {
				utils.Log.Info("no Lambda functions found in any region")
				utils.Log.Hint("run 'updo aws deploy --regions us-east-1' to deploy a probe")
				return nil
			}
			regions = deployedRegions
			utils.Log.Info(fmt.Sprintf("discovered %d deployed regions: %s", len(regions), strings.Join(regions, ", ")))
		}

		if dryRun {
			utils.Log.Info(fmt.Sprintf("dry run: would destroy Lambda functions from regions: %s", strings.Join(regions, ", ")))
			if profile != "" {
				utils.Log.Info(fmt.Sprintf("using AWS profile: %s", profile))
			}
			utils.Log.Plain("function: updo-executor-{region}")

			if aws.IsDestroyingAllDefaultRegions(regions) {
				utils.Log.Plain("IAM role: updo-lambda-execution-role (will be deleted)")
			} else {
				utils.Log.Plain("IAM role: updo-lambda-execution-role (will remain)")
			}

			utils.Log.Hint(executionHint(regions, profile))
			return nil
		}

		if profile != "" {
			utils.Log.Info(fmt.Sprintf("using AWS profile: %s", profile))
		}

		results := aws.DestroyFromRegions(regions, aws.DeploymentOptions{
			Profile:    profile,
			Sequential: sequential,
		})

		successful, failed, failedRegions := processResults(results)

		if failed > 0 {
			utils.Log.Warn(fmt.Sprintf("destroy completed: %d successful, %d failed", successful, failed))
			utils.Log.Error(fmt.Sprintf("failed regions: %s", strings.Join(failedRegions, ", ")))
		} else {
			utils.Log.Success(fmt.Sprintf("removed Lambda functions from %d regions", successful))
			utils.Log.Hint("run 'updo aws list' to verify cleanup")
		}

		if failed > 0 {
			return &cli.ExitError{Code: cli.ExitFailure}
		}

		return nil
	},
}

func executionHint(regions []string, profile string) string {
	hint := fmt.Sprintf("run 'updo aws destroy --regions %s", strings.Join(regions, ","))
	if profile != "" {
		hint += " --profile " + profile
	}
	return hint + "' to execute the destroy"
}

func processResults(results []aws.DeploymentResult) (int, int, []string) {
	return aws.ProcessResults(results)
}

func init() {
	DestroyCmd.Flags().StringSlice("regions", _defaultRegions, "AWS regions to destroy from (use 'all' for all deployed regions)")
	DestroyCmd.Flags().String("profile", "", "AWS profile to use")
	DestroyCmd.Flags().Bool("dry-run", false, "show the destroy without executing it")
	DestroyCmd.Flags().Bool("sequential", false, "destroy regions sequentially instead of in parallel")
}
