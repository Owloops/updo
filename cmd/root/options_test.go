package root

import (
	"reflect"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func newOptionsCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "monitor"}
	AddMonitoringFlags(cmd.Flags())
	cmd.Flags().Bool("no-color", false, "")
	return cmd
}

func TestMonitoringFlagSetsAreIndependent(t *testing.T) {
	rootCmd := newOptionsCommand()
	monitorCmd := newOptionsCommand()

	if err := rootCmd.Flags().Set("url", "https://root.example"); err != nil {
		t.Fatal(err)
	}
	if err := rootCmd.Flags().Set("count", "4"); err != nil {
		t.Fatal(err)
	}
	if got, _ := monitorCmd.Flags().GetString("url"); got != "" {
		t.Fatalf("monitor url changed through root flag set: %q", got)
	}
	if got, _ := monitorCmd.Flags().GetInt("count"); got != 0 {
		t.Fatalf("monitor count changed through root flag set: %d", got)
	}

	if err := monitorCmd.Flags().Set("url", "https://monitor.example"); err != nil {
		t.Fatal(err)
	}
	if got, _ := rootCmd.Flags().GetString("url"); got != "https://root.example" {
		t.Fatalf("root url changed through monitor flag set: %q", got)
	}
}

func TestReadMonitoringConfig(t *testing.T) {
	cmd := newOptionsCommand()
	values := map[string]string{
		"url":            "https://example.com",
		"refresh":        "7",
		"timeout":        "3",
		"count":          "2",
		"log":            "true",
		"no-color":       "true",
		"regions":        "us-east-1,eu-west-1",
		"profile":        "production",
		"only":           "one,two",
		"request":        "POST",
		"prometheus-url": "https://metrics.example/write",
	}
	for name, value := range values {
		if err := cmd.Flags().Set(name, value); err != nil {
			t.Fatalf("set %s: %v", name, err)
		}
	}
	for _, value := range []string{"X-One: 1", "X-Two: 2"} {
		if err := cmd.Flags().Set("header", value); err != nil {
			t.Fatalf("set header: %v", err)
		}
	}

	cfg, err := ReadMonitoringConfig(cmd)
	if err != nil {
		t.Fatalf("ReadMonitoringConfig() error: %v", err)
	}
	if cfg.URL != "https://example.com" || cfg.RefreshInterval != 7*time.Second || cfg.Timeout != 3*time.Second {
		t.Fatalf("basic config was not read: %+v", cfg)
	}
	if cfg.Count != 2 || cfg.Log != "all" || !cfg.NoColor || cfg.Method != "POST" {
		t.Fatalf("output config was not read: %+v", cfg)
	}
	if !reflect.DeepEqual(cfg.Headers, []string{"X-One: 1", "X-Two: 2"}) {
		t.Fatalf("headers = %q", cfg.Headers)
	}
	if !reflect.DeepEqual(cfg.Only, []string{"one", "two"}) {
		t.Fatalf("only = %q", cfg.Only)
	}
	if !reflect.DeepEqual(cfg.Regions, []string{"us-east-1", "eu-west-1"}) || cfg.Profile != "production" {
		t.Fatalf("region config was not read: %+v", cfg)
	}
	if cfg.PrometheusURL != "https://metrics.example/write" {
		t.Fatalf("Prometheus URL = %q", cfg.PrometheusURL)
	}
}

func TestReadMonitoringConfigReturnsFlagErrors(t *testing.T) {
	cmd := &cobra.Command{Use: "monitor"}
	if _, err := ReadMonitoringConfig(cmd); err == nil {
		t.Fatal("ReadMonitoringConfig() succeeded without monitoring flags")
	}
}
