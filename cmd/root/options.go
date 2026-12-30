package root

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	_defaultRefresh = 5
	_defaultTimeout = 10
	_defaultMethod  = "GET"
)

type Config struct {
	URL             string
	ConfigFile      string
	RefreshInterval time.Duration
	Timeout         time.Duration
	ShouldFail      bool
	FollowRedirects bool
	AcceptRedirects bool
	SkipSSL         bool
	AssertText      string
	ReceiveAlert    bool
	Simple          bool
	Count           int
	Headers         []string
	Method          string
	Body            string
	Log             string
	NoColor         bool
	Only            []string
	Skip            []string
	WebhookURL      string
	WebhookHeaders  []string
	PrometheusURL   string
	IPv4            bool
	IPv6            bool
	Regions         []string
	Profile         string
}

// AddMonitoringFlags registers the canonical monitoring flags on flags. The
// root command uses a local set for compatibility, while monitor owns its own set.
func AddMonitoringFlags(flags *pflag.FlagSet) {
	flags.StringP("url", "u", "", "target URL or IP address")
	flags.StringP("config", "C", "", "TOML config file")
	flags.IntP("refresh", "r", _defaultRefresh, "refresh interval in seconds")
	flags.IntP("timeout", "t", _defaultTimeout, "HTTP request timeout in seconds")
	flags.BoolP("should-fail", "f", false, "invert the successful status code range")
	flags.BoolP("follow-redirects", "l", true, "follow redirects")
	flags.Bool("accept-redirects", false, "accept redirects (3xx) as successful responses")
	flags.BoolP("skip-ssl", "s", false, "skip SSL certificate verification")
	flags.StringP("assert-text", "a", "", "text to assert in the response body")
	flags.BoolP("receive-alert", "n", true, "enable alert notifications")
	flags.Bool("simple", false, "use simple output instead of the TUI")
	flags.IntP("count", "c", 0, "number of checks to perform (0 = infinite)")
	flags.StringArrayP("header", "H", nil, "HTTP header to send (repeatable, format: 'Header-Name: value')")
	flags.StringP("request", "X", _defaultMethod, "HTTP request method")
	flags.StringP("data", "d", "", "HTTP request body")
	flags.StringSlice("only", nil, "monitor only specific targets by name or URL")
	flags.StringSlice("skip", nil, "skip specific targets by name or URL")
	flags.String("webhook-url", "", "webhook URL for notifications")
	flags.StringArray("webhook-header", nil, "webhook header to send (repeatable)")
	flags.String("prometheus-url", "", "Prometheus remote write endpoint URL")
	flags.BoolP("ipv4", "4", false, "use IPv4 only")
	flags.BoolP("ipv6", "6", false, "use IPv6 only")
	flags.Bool("log", false, "write structured JSON logs")
	flags.StringSlice("regions", nil, "AWS regions for multi-region checks")
	flags.String("profile", "", "AWS profile for Lambda invocations")
}

// ReadMonitoringConfig builds a fresh configuration from a command's flags.
func ReadMonitoringConfig(cmd *cobra.Command) (Config, error) {
	var cfg Config
	flags := cmd.Flags()
	var err error

	readString := func(name string, destination *string) {
		if err == nil {
			*destination, err = flags.GetString(name)
		}
	}
	readBool := func(name string, destination *bool) {
		if err == nil {
			*destination, err = flags.GetBool(name)
		}
	}
	readInt := func(name string, destination *int) {
		if err == nil {
			*destination, err = flags.GetInt(name)
		}
	}
	readStringSlice := func(name string, destination *[]string) {
		if err == nil {
			*destination, err = flags.GetStringSlice(name)
		}
	}
	readStringArray := func(name string, destination *[]string) {
		if err == nil {
			*destination, err = flags.GetStringArray(name)
		}
	}

	readString("url", &cfg.URL)
	readString("config", &cfg.ConfigFile)
	readBool("should-fail", &cfg.ShouldFail)
	readBool("follow-redirects", &cfg.FollowRedirects)
	readBool("accept-redirects", &cfg.AcceptRedirects)
	readBool("skip-ssl", &cfg.SkipSSL)
	readString("assert-text", &cfg.AssertText)
	readBool("receive-alert", &cfg.ReceiveAlert)
	readBool("simple", &cfg.Simple)
	readInt("count", &cfg.Count)
	readStringArray("header", &cfg.Headers)
	readString("request", &cfg.Method)
	readString("data", &cfg.Body)
	readStringSlice("only", &cfg.Only)
	readStringSlice("skip", &cfg.Skip)
	readString("webhook-url", &cfg.WebhookURL)
	readStringArray("webhook-header", &cfg.WebhookHeaders)
	readString("prometheus-url", &cfg.PrometheusURL)
	readBool("ipv4", &cfg.IPv4)
	readBool("ipv6", &cfg.IPv6)
	readStringSlice("regions", &cfg.Regions)
	readString("profile", &cfg.Profile)

	var refresh, timeout int
	var logEnabled bool
	readInt("refresh", &refresh)
	readInt("timeout", &timeout)
	readBool("log", &logEnabled)
	if flags.Lookup("no-color") != nil {
		readBool("no-color", &cfg.NoColor)
	}
	if err != nil {
		return Config{}, fmt.Errorf("reading monitoring options: %w", err)
	}

	cfg.RefreshInterval = time.Duration(refresh) * time.Second
	cfg.Timeout = time.Duration(timeout) * time.Second
	if logEnabled {
		cfg.Log = "all"
	}
	return cfg, nil
}
