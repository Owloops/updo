package root

import (
	"fmt"

	"github.com/Owloops/updo/cli"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	_flagURL     = "url"
	_flagConfig  = "config"
	_flagRefresh = "refresh"
	_flagTimeout = "timeout"
	_flagCount   = "count"
	_flagHeader  = "header"
	_flagRegions = "regions"
	_flagProfile = "profile"
	_flagHelp    = "help"
	_flagNoColor = "no-color"
)

const _sectionOptions = "options"

var _flagValueNames = map[string]string{
	_flagURL:         _flagURL,
	_flagConfig:      "file",
	_flagRefresh:     "seconds",
	_flagTimeout:     "seconds",
	_flagCount:       "n",
	"assert-text":    "text",
	_flagHeader:      _flagHeader,
	"request":        "method",
	"data":           "body",
	"only":           "targets",
	"skip":           "targets",
	"webhook-url":    _flagURL,
	"webhook-header": _flagHeader,
	"prometheus-url": _flagURL,
	_flagRegions:     _flagRegions,
	_flagProfile:     "name",
}

func installHelp() {
	RootCmd.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		config := helpConfigFor(cmd)
		noColor, _ := cmd.Flags().GetBool(_flagNoColor)
		logEnabled, _ := cmd.Flags().GetBool("log")
		config.NoColor = noColor || logEnabled
		if err := cli.RenderHelp(cmd, config); err != nil {
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "error displaying help: %v\n", err)
		}
	})
}

func helpConfigFor(cmd *cobra.Command) cli.HelpConfig {
	config := cli.HelpConfig{ValueNames: _flagValueNames}

	switch cmd.CommandPath() {
	case "updo":
		config.Banner = true
		config.CommandOrder = []string{"monitor", "aws", "completion"}
		config.Groups = []cli.OptionGroup{
			{Title: _sectionOptions, Flags: []string{_flagHelp, "version", _flagNoColor}},
			{Title: "monitoring options", Flags: []string{_flagURL, _flagConfig, _flagRefresh, _flagTimeout, "simple", _flagCount}},
		}
		config.Footer = "run 'updo monitor --help' for all monitoring options.\nrun 'updo <command> --help' for command-specific options and examples."
	case "updo monitor":
		config.Groups = []cli.OptionGroup{
			{Title: "target options", Flags: []string{_flagURL, _flagConfig, _flagRefresh, _flagTimeout, _flagCount, "only", "skip"}},
			{Title: "HTTP options", Flags: []string{"should-fail", "follow-redirects", "accept-redirects", "skip-ssl", "assert-text", _flagHeader, "request", "data", "ipv4", "ipv6"}},
			{Title: "output options", Flags: []string{"simple", "log", _flagNoColor, _flagHelp}},
			{Title: "notification options", Flags: []string{"receive-alert", "webhook-url", "webhook-header"}},
			{Title: "metrics options", Flags: []string{"prometheus-url"}},
			{Title: "multi-region options", Flags: []string{_flagRegions, _flagProfile}},
		}
	case "updo aws":
		config.CommandOrder = []string{"deploy", "destroy", "list"}
		config.Groups = []cli.OptionGroup{
			{Title: _sectionOptions, Flags: []string{_flagHelp, _flagNoColor}},
		}
		config.Footer = "run 'updo aws <command> --help' for command-specific options and examples."
	case "updo aws deploy", "updo aws destroy":
		config.Groups = []cli.OptionGroup{
			{Title: _sectionOptions, Flags: []string{_flagRegions, _flagProfile, "dry-run", "sequential", _flagNoColor, _flagHelp}},
		}
		config.Defaults = map[string]string{_flagRegions: "13 supported regions"}
	case "updo aws list":
		config.Groups = []cli.OptionGroup{
			{Title: _sectionOptions, Flags: []string{_flagProfile, _flagNoColor, _flagHelp}},
		}
	default:
		config.LocalOnly = true
		config.AdditionalFlags = []string{_flagNoColor}
	}

	return config
}

func HasMonitoringFlags(cmd *cobra.Command) bool {
	changed := false
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		switch flag.Name {
		case _flagHelp, "version", _flagNoColor:
			return
		default:
			changed = true
		}
	})
	return changed
}
