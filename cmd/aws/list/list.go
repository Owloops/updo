package list

import (
	"fmt"
	"strings"

	"github.com/Owloops/updo/aws"
	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

var ListCmd = &cobra.Command{
	Use:   "list",
	Short: "list deployed Lambda functions",
	Long:  "list regions with deployed updo Lambda functions.",
	Example: `  updo aws list
  updo aws list --profile my-profile`,
	RunE: func(cmd *cobra.Command, args []string) error {
		profile, _ := cmd.Flags().GetString("profile")

		if profile != "" {
			utils.Log.Info(fmt.Sprintf("using AWS profile: %s", profile))
		}

		spinnerStop := make(chan bool)
		go utils.Log.Spinner("checking deployed regions...", spinnerStop)

		regions, err := aws.GetDeployedRegions(profile)

		spinnerStop <- true
		close(spinnerStop)

		if err != nil {
			return &cli.ExitError{Code: cli.ExitFailure, Err: fmt.Errorf("failed to discover deployed regions: %w", err)}
		}

		if len(regions) == 0 {
			utils.Log.Info("no updo Lambda functions found in any region")
			utils.Log.Hint("run 'updo aws deploy --regions us-east-1' to deploy a probe")
			return nil
		}

		utils.Log.Success(fmt.Sprintf("found updo Lambda functions in %d regions", len(regions)))
		for _, region := range regions {
			utils.Log.Plain(fmt.Sprintf("  %s", utils.Log.Region(region)))
		}

		utils.Log.Hint(monitoringHint(regions))
		utils.Log.Hint("run 'updo aws destroy --regions all' to remove them")

		return nil
	},
}

func monitoringHint(regions []string) string {
	return fmt.Sprintf("run 'updo monitor --regions %s https://example.com' to monitor these regions", joinRegions(regions))
}

func joinRegions(regions []string) string {
	return strings.Join(regions, ",")
}

func init() {
	ListCmd.Flags().String("profile", "", "AWS profile to use")
}
