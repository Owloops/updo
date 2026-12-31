package root

import (
	"errors"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:           "updo",
	Short:         "monitor website availability and response time",
	Long:          "monitor website availability, response time, SSL certificate expiry, and alerts.",
	SilenceErrors: true,
	SilenceUsage:  true,
	Example: `  updo monitor https://example.com
  updo monitor --config updo.toml
  updo --url https://example.com
  updo aws deploy --regions us-east-1,eu-west-1`,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return cmd.Help()
	},
}

func Execute() error {
	return execute(nil)
}

func ExecuteArgs(args []string) error {
	return execute(args)
}

func execute(args []string) error {
	if args != nil {
		RootCmd.SetArgs(args)
	}
	cmd, err := RootCmd.ExecuteC()
	if err == nil {
		return nil
	}
	if cmd == nil {
		cmd = RootCmd
	}
	var exitErr *cli.ExitError
	typedExit := errors.As(err, &exitErr)
	if args != nil && !typedExit {
		// Routing failures can happen before Cobra parses any flags. Recover
		// the root output flags so error reporting honors no-color and log.
		_ = RootCmd.ParseFlags(args)
	}
	configureOutput(cmd)
	if typedExit {
		return err
	}
	return &cli.ExitError{
		Code: cli.ExitUsage,
		Err:  err,
		Hint: "run 'updo --help' for usage.",
	}
}

func init() {
	AddMonitoringFlags(RootCmd.Flags())
	RootCmd.MarkFlagsMutuallyExclusive("ipv4", "ipv6")
	RootCmd.PersistentFlags().Bool("no-color", false, "disable colored output")

	RootCmd.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		configureOutput(cmd)
	}

	installHelp()
}

func configureOutput(cmd *cobra.Command) {
	noColor := false
	if cmd.Flags().Lookup("no-color") != nil {
		noColor, _ = cmd.Flags().GetBool("no-color")
	}
	logEnabled := false
	if cmd.Flags().Lookup("log") != nil {
		logEnabled, _ = cmd.Flags().GetBool("log")
	}
	options := cli.Options{
		NoColor:    noColor || logEnabled,
		NoHints:    logEnabled,
		Structured: logEnabled,
	}
	utils.ConfigureLog(cmd.OutOrStdout(), cmd.ErrOrStderr(), options)
	cli.ConfigureRuntimeDiagnostics(cmd.ErrOrStderr(), options)
}
