package metrics

import (
	"testing"
	"time"
)

var prometheusEnvironmentKeys = []string{
	"UPDO_PROMETHEUS_RW_SERVER_URL",
	"UPDO_PROMETHEUS_USERNAME",
	"UPDO_PROMETHEUS_PASSWORD",
	"UPDO_PROMETHEUS_BEARER_TOKEN",
	"UPDO_PROMETHEUS_AUTH_HEADER",
	"UPDO_PROMETHEUS_PUSH_INTERVAL",
}

func clearPrometheusEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range prometheusEnvironmentKeys {
		t.Setenv(key, "")
	}
}

func TestConfigFromEnv(t *testing.T) {
	clearPrometheusEnvironment(t)
	t.Setenv("UPDO_PROMETHEUS_RW_SERVER_URL", "https://env.example/write")
	t.Setenv("UPDO_PROMETHEUS_USERNAME", "user")
	t.Setenv("UPDO_PROMETHEUS_PASSWORD", "pass")
	t.Setenv("UPDO_PROMETHEUS_BEARER_TOKEN", "token")
	t.Setenv("UPDO_PROMETHEUS_AUTH_HEADER", " X-Custom : value ")
	t.Setenv("UPDO_PROMETHEUS_PUSH_INTERVAL", "2s")

	cfg, enabled := ConfigFromEnv("")
	if !enabled || cfg.ServerURL != "https://env.example/write" {
		t.Fatalf("environment config = %+v, enabled=%v", cfg, enabled)
	}
	if cfg.Username != "user" || cfg.Password != "pass" || cfg.PushInterval != 2*time.Second {
		t.Fatalf("environment auth config = %+v", cfg)
	}
	if cfg.Headers["Authorization"] != "Bearer token" || cfg.Headers["X-Custom"] != "value" {
		t.Fatalf("environment headers = %q", cfg.Headers)
	}

	cfg, enabled = ConfigFromEnv("https://flag.example/write")
	if !enabled || cfg.ServerURL != "https://flag.example/write" {
		t.Fatalf("flag did not take precedence: %+v, enabled=%v", cfg, enabled)
	}
}

func TestConfigFromEnvDisabled(t *testing.T) {
	clearPrometheusEnvironment(t)
	cfg, enabled := ConfigFromEnv("")
	if enabled {
		t.Fatal("ConfigFromEnv() enabled remote write without a URL")
	}
	if cfg.ServerURL != _defaultServerURL || cfg.PushInterval != _defaultPushInterval {
		t.Fatalf("disabled config lost defaults: %+v", cfg)
	}
}

func TestConfigFromEnvIgnoresInvalidOptionalValues(t *testing.T) {
	clearPrometheusEnvironment(t)
	t.Setenv("UPDO_PROMETHEUS_RW_SERVER_URL", "https://env.example/write")
	t.Setenv("UPDO_PROMETHEUS_AUTH_HEADER", "malformed")
	t.Setenv("UPDO_PROMETHEUS_PUSH_INTERVAL", "not-a-duration")

	cfg, enabled := ConfigFromEnv("")
	if !enabled || cfg.PushInterval != _defaultPushInterval || len(cfg.Headers) != 0 {
		t.Fatalf("invalid optional values changed config: %+v, enabled=%v", cfg, enabled)
	}
}
