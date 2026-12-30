package metrics

import (
	"os"
	"strings"
	"time"
)

const (
	_defaultServerURL    = "http://localhost:9090/api/v1/write"
	_defaultTimeout      = 5 * time.Second
	_defaultPushInterval = 5 * time.Second
	_defaultMetricPrefix = "updo_"
)

type Config struct {
	ServerURL    string
	Headers      map[string]string
	PushInterval time.Duration
	Username     string
	Password     string // #nosec G117 -- credentials for metrics push auth, never serialized
}

func NewConfig() Config {
	return Config{
		ServerURL:    _defaultServerURL,
		PushInterval: _defaultPushInterval,
		Headers:      make(map[string]string),
	}
}

// ConfigFromEnv resolves remote write settings. The boolean reports whether
// a server URL was supplied by the flag or the environment.
func ConfigFromEnv(serverURL string) (Config, bool) {
	cfg := NewConfig()
	if serverURL == "" {
		serverURL = os.Getenv("UPDO_PROMETHEUS_RW_SERVER_URL")
	}
	if serverURL == "" {
		return cfg, false
	}
	cfg.ServerURL = serverURL

	if username := os.Getenv("UPDO_PROMETHEUS_USERNAME"); username != "" {
		cfg.Username = username
	}
	if password := os.Getenv("UPDO_PROMETHEUS_PASSWORD"); password != "" {
		cfg.Password = password
	}
	if bearerToken := os.Getenv("UPDO_PROMETHEUS_BEARER_TOKEN"); bearerToken != "" {
		cfg.Headers["Authorization"] = "Bearer " + bearerToken
	}
	if authHeader := os.Getenv("UPDO_PROMETHEUS_AUTH_HEADER"); authHeader != "" {
		parts := strings.SplitN(authHeader, ":", 2)
		if len(parts) == 2 {
			cfg.Headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	if pushInterval := os.Getenv("UPDO_PROMETHEUS_PUSH_INTERVAL"); pushInterval != "" {
		if duration, err := time.ParseDuration(pushInterval); err == nil {
			cfg.PushInterval = duration
		}
	}
	return cfg, true
}
