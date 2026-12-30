package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/cmd/aws"
	"github.com/Owloops/updo/cmd/monitor"
	"github.com/Owloops/updo/cmd/root"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	versionStr := fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date)
	root.RootCmd.Version = versionStr
	root.RootCmd.SetVersionTemplate("updo version {{.Version}}\n")
	root.RootCmd.AddCommand(monitor.MonitorCmd)
	root.RootCmd.AddCommand(aws.AWSCmd)
	root.RootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 && cmd.CalledAs() == "updo" && root.HasMonitoringFlags(cmd) {
			return monitor.Run(cmd, args)
		}
		return cmd.Help()
	}

	if err := root.ExecuteArgs(os.Args[1:]); err != nil {
		reportError(err)
		os.Exit(cli.ExitCode(err))
	}
}

func reportError(err error) {
	var exitErr *cli.ExitError
	if errors.As(err, &exitErr) {
		if exitErr.Err == nil {
			return
		}
		utils.Log.Error(exitErr.Err.Error())
		if exitErr.Hint != "" {
			utils.Log.Hint(exitErr.Hint)
		}
		return
	}
	utils.Log.Error(err.Error())
}
