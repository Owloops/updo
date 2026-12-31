package monitor

import (
	"errors"
	"fmt"
	"os"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/cmd/root"
	"github.com/Owloops/updo/config"
	"github.com/Owloops/updo/net"
	"github.com/Owloops/updo/simple"
	"github.com/Owloops/updo/stats"
	"github.com/Owloops/updo/tui"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	_exitFailure = cli.ExitFailure
	_exitUsage   = cli.ExitUsage
)

var MonitorCmd = &cobra.Command{
	Use:   "monitor [url...]",
	Short: "monitor one or more URLs",
	Long:  "check URLs at regular intervals and show status, response time, and uptime in the TUI or simple output.",
	Example: `  updo monitor https://example.com
  updo monitor https://example.com https://google.com
  updo monitor --config updo.toml
  updo monitor --refresh 10 --timeout 5 https://example.com
  updo monitor --simple --count 10 https://example.com
  updo monitor --assert-text "Welcome" https://example.com`,
	RunE: Run,
}

func Run(cmd *cobra.Command, args []string) error {
	appConfig, err := root.ReadMonitoringConfig(cmd)
	if err != nil {
		return usageError(err, "check the monitoring flags and run 'updo monitor --help'")
	}

	var targets []config.Target
	if appConfig.ConfigFile != "" {
		cfg, err := config.LoadConfig(appConfig.ConfigFile)
		if err != nil {
			return usageError(
				fmt.Errorf("loading config file: %w", err),
				"check the file path and TOML syntax, then run 'updo monitor --config <file>' again",
			)
		}
		targets = cfg.FilterTargets(appConfig.Only, appConfig.Skip)
		if appConfig.Count == 0 && cfg.Global.Count > 0 {
			appConfig.Count = cfg.Global.Count
		}
	} else {
		var urls []string
		if appConfig.URL != "" {
			urls = append(urls, appConfig.URL)
		}
		urls = append(urls, args...)
		if len(urls) == 0 {
			return usageError(
				errors.New("at least one URL or --config is required"),
				"run 'updo monitor https://example.com' or 'updo monitor --config updo.toml'",
			)
		}

		targets = make([]config.Target, 0, len(urls))
		for i, url := range urls {
			detectedURL, detectErr := net.AutoDetectProtocolWithError(url)
			if detectErr != nil {
				return usageError(
					fmt.Errorf("invalid target %q: %w", url, detectErr),
					"check the URL and run 'updo monitor --help' for examples",
				)
			}
			target := config.Target{
				URL:             detectedURL,
				Name:            fmt.Sprintf("Target-%d", i+1),
				RefreshInterval: int(appConfig.RefreshInterval.Seconds()),
				Timeout:         int(appConfig.Timeout.Seconds()),
				ShouldFail:      appConfig.ShouldFail,
				FollowRedirects: &appConfig.FollowRedirects,
				AcceptRedirects: &appConfig.AcceptRedirects,
				SkipSSL:         &appConfig.SkipSSL,
				AssertText:      appConfig.AssertText,
				ReceiveAlert:    &appConfig.ReceiveAlert,
				Headers:         appConfig.Headers,
				Method:          appConfig.Method,
				Body:            appConfig.Body,
				WebhookURL:      appConfig.WebhookURL,
				WebhookHeaders:  appConfig.WebhookHeaders,
			}
			targets = append(targets, target)
		}
	}

	if len(targets) == 0 {
		return usageError(
			errors.New("no targets to monitor after filtering"),
			"check --only/--skip or the config file settings",
		)
	}

	useSimpleMode := appConfig.Simple || !term.IsTerminal(int(os.Stdout.Fd()))
	if useSimpleMode {
		return runSimple(targets, appConfig)
	}

	summary, err := tui.StartMonitoring(targets, tui.Options{
		Count:         appConfig.Count,
		Log:           appConfig.Log,
		Regions:       appConfig.Regions,
		Profile:       appConfig.Profile,
		PrometheusURL: appConfig.PrometheusURL,
		IPVersion:     ipVersion(appConfig),
	})
	if err != nil {
		cli.RuntimeWarning(fmt.Sprintf("%v; falling back to simple output", err))
		return runSimple(targets, appConfig)
	}
	return exitResult(summary)
}

func runSimple(targets []config.Target, cfg root.Config) error {
	summary, err := simple.StartMultiTargetMonitoringWithError(targets, simpleOptions(cfg))
	if err != nil {
		return &cli.ExitError{Code: _exitFailure, Err: err}
	}
	return exitResult(summary)
}

func usageError(err error, hint string) error {
	return &cli.ExitError{Code: _exitUsage, Err: err, Hint: hint}
}

func exitResult(summary stats.Summary) error {
	if code := exitCode(summary); code != cli.ExitSuccess {
		return &cli.ExitError{Code: code}
	}
	return nil
}

func simpleOptions(cfg root.Config) simple.MonitoringOptions {
	return simple.MonitoringOptions{
		Count:         cfg.Count,
		Log:           cfg.Log,
		Regions:       cfg.Regions,
		Profile:       cfg.Profile,
		PrometheusURL: cfg.PrometheusURL,
		IPVersion:     ipVersion(cfg),
	}
}

// exitCode reports 1 when a completed run left a target down, and 0 otherwise,
// including runs the user interrupted.
func exitCode(summary stats.Summary) int {
	if summary.Interrupted || summary.AllUp {
		return cli.ExitSuccess
	}
	return _exitFailure
}

func ipVersion(cfg root.Config) net.IPVersion {
	switch {
	case cfg.IPv4:
		return net.IPv4Only
	case cfg.IPv6:
		return net.IPv6Only
	}
	return net.IPAny
}

func init() {
	root.AddMonitoringFlags(MonitorCmd.Flags())
	MonitorCmd.MarkFlagsMutuallyExclusive("ipv4", "ipv6")
}
