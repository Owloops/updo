package monitor

import (
	"errors"
	"strings"
	"testing"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/cmd/root"
	"github.com/Owloops/updo/net"
	"github.com/Owloops/updo/stats"
	"github.com/spf13/cobra"
)

func newRunCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "monitor"}
	root.AddMonitoringFlags(cmd.Flags())
	return cmd
}

func TestRunMissingURLReturnsUsageError(t *testing.T) {
	err := Run(newRunCommand(), nil)
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("Run() error = %T, want *cli.ExitError", err)
	}
	if exitErr.Code != cli.ExitUsage || exitErr.Err == nil || exitErr.Hint == "" {
		t.Fatalf("Run() error = %+v, want usage code, message, and hint", exitErr)
	}
}

func TestRunInvalidURLReturnsUsageError(t *testing.T) {
	err := Run(newRunCommand(), []string{"://bad"})
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("Run() error = %T, want *cli.ExitError", err)
	}
	if exitErr.Code != cli.ExitUsage || !strings.Contains(exitErr.Error(), "invalid target") {
		t.Fatalf("Run() error = %v, want invalid target usage error", err)
	}
}

func TestExitResult(t *testing.T) {
	if err := exitResult(stats.Summary{AllUp: true}); err != nil {
		t.Fatalf("exitResult(up) = %v, want nil", err)
	}
	if err := exitResult(stats.Summary{Interrupted: true}); err != nil {
		t.Fatalf("exitResult(interrupted) = %v, want nil", err)
	}
	err := exitResult(stats.Summary{AllUp: false})
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != cli.ExitFailure || exitErr.Err != nil {
		t.Fatalf("exitResult(down) = %#v, want silent failure exit", err)
	}
}

func TestSimpleOptionsIncludesCommandOwnedValues(t *testing.T) {
	cfg := root.Config{
		Count:         3,
		Log:           "all",
		Regions:       []string{"us-east-1"},
		Profile:       "production",
		PrometheusURL: "https://metrics.example/write",
		IPv4:          true,
	}
	options := simpleOptions(cfg)
	if options.Count != 3 || options.Log != "all" || options.Profile != "production" || options.PrometheusURL != cfg.PrometheusURL {
		t.Fatalf("simple options = %+v", options)
	}
	if len(options.Regions) != 1 || options.Regions[0] != "us-east-1" || options.IPVersion != net.IPv4Only {
		t.Fatalf("simple region options = %+v", options)
	}
}
