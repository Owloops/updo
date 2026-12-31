package simple

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Owloops/updo/aws"
	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/config"
	"github.com/Owloops/updo/net"
	"github.com/Owloops/updo/stats"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	fn()

	_ = w.Close()
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()
	return buf.String()
}

func TestStartMultiTargetMonitoringCountWithRegions(t *testing.T) {
	orig := _invokeMultiRegion
	defer func() { _invokeMultiRegion = orig }()

	_invokeMultiRegion = func(url string, _ net.NetworkConfig, regions []string, _ string) []aws.RegionResult {
		// Stagger Slow so Fast's regions land first; Slow is down so premature
		// exit also produces a wrong AllUp summary.
		isUp := true
		statusCode := 200
		if url == "https://slow.example" {
			time.Sleep(40 * time.Millisecond)
			isUp = false
			statusCode = 503
		}
		results := make([]aws.RegionResult, 0, len(regions))
		for _, region := range regions {
			results = append(results, aws.RegionResult{
				Region: region,
				Result: net.WebsiteCheckResult{
					URL:          url,
					IsUp:         isUp,
					StatusCode:   statusCode,
					ResponseTime: 10 * time.Millisecond,
				},
			})
		}
		return results
	}

	targets := []config.Target{
		{
			Name:            "Fast",
			URL:             "https://fast.example",
			RefreshInterval: 1,
			Regions:         []string{"us-east-1", "eu-west-1", "ap-southeast-1"},
		},
		{
			Name:            "Slow",
			URL:             "https://slow.example",
			RefreshInterval: 1,
			Regions:         []string{"us-east-1", "eu-west-1", "ap-southeast-1"},
		},
	}

	var summary stats.Summary
	out := captureStdout(t, func() {
		summary = StartMultiTargetMonitoring(targets, MonitoringOptions{Count: 1, Log: "json"})
	})

	if summary.AllUp {
		t.Error("AllUp = true, want false (Slow target is down and should have been checked)")
	}
	if got := strings.Count(out, `"type":"check"`); got != 6 {
		t.Errorf("check log count = %d, want 6 (2 targets x 3 regions)", got)
	}
	if !strings.Contains(out, `"type":"metrics"`) {
		t.Error("missing final summary log entry")
	}
}

func TestStartMultiTargetMonitoringCountWithLambdaError(t *testing.T) {
	orig := _invokeMultiRegion
	defer func() { _invokeMultiRegion = orig }()

	_invokeMultiRegion = func(_ string, _ net.NetworkConfig, regions []string, _ string) []aws.RegionResult {
		results := make([]aws.RegionResult, 0, len(regions))
		for _, region := range regions {
			results = append(results, aws.RegionResult{
				Region: region,
				Error:  errors.New("lambda failed"),
			})
		}
		return results
	}

	targets := []config.Target{
		{
			Name:            "One",
			URL:             "https://one.example",
			RefreshInterval: 1,
			Regions:         []string{"us-east-1", "eu-west-1"},
		},
	}

	out := captureStdout(t, func() {
		StartMultiTargetMonitoring(targets, MonitoringOptions{Count: 1, Log: "json"})
	})

	if !strings.Contains(out, `"type":"metrics"`) {
		t.Error("missing final metrics summary when all region invocations fail")
	}
}

func TestStartMultiTargetMonitoringPrometheusURL(t *testing.T) {
	tests := []struct {
		name    string
		useFlag bool
		useEnv  bool
	}{
		{name: "from flag", useFlag: true},
		{name: "from environment", useEnv: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var pushes atomic.Int32
			prometheus := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				pushes.Add(1)
				w.WriteHeader(http.StatusNoContent)
			}))
			defer prometheus.Close()

			site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			defer site.Close()

			options := MonitoringOptions{Count: 1}
			if tc.useFlag {
				options.PrometheusURL = prometheus.URL
			}
			envURL := ""
			if tc.useEnv {
				envURL = prometheus.URL
			}
			t.Setenv("UPDO_PROMETHEUS_RW_SERVER_URL", envURL)

			captureStdout(t, func() {
				StartMultiTargetMonitoring([]config.Target{{
					URL:             site.URL,
					Name:            "Site",
					RefreshInterval: 1,
					Timeout:         5,
				}}, options)
			})

			if pushes.Load() == 0 {
				t.Error("Expected metrics to be pushed to Prometheus, got no request")
			}
		})
	}
}

func TestResponseTruncationWarningIsStructured(t *testing.T) {
	var errOut bytes.Buffer
	cli.ConfigureRuntimeDiagnostics(&errOut, cli.Options{NoColor: true, Structured: true})
	t.Cleanup(func() {
		cli.ConfigureRuntimeDiagnostics(nil, cli.Options{})
	})

	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("too large"))
	}))
	defer site.Close()

	limit := int64(4)
	target := config.Target{
		URL:             site.URL,
		Name:            "Site",
		RefreshInterval: 1,
		Timeout:         5,
		BodySizeLimit:   &limit,
	}
	var runErr error
	out := captureStdout(t, func() {
		_, runErr = StartMultiTargetMonitoringWithError([]config.Target{target}, MonitoringOptions{Count: 1, Log: "json"})
	})
	if runErr != nil {
		t.Fatalf("monitoring returned an error: %v", runErr)
	}
	if !strings.Contains(out, `"type":"check"`) || !strings.Contains(out, `"type":"metrics"`) {
		t.Fatalf("stdout lost check or metrics records: %q", out)
	}

	var diagnostic cli.RuntimeDiagnostic
	if err := json.Unmarshal(errOut.Bytes(), &diagnostic); err != nil {
		t.Fatalf("truncation warning is not JSON: %v, output %q", err, errOut.String())
	}
	if diagnostic.Type != "warning" || diagnostic.Level != "warning" {
		t.Fatalf("truncation diagnostic type/level = %q/%q", diagnostic.Type, diagnostic.Level)
	}
	if !strings.Contains(diagnostic.Message, site.URL) || !strings.Contains(diagnostic.Message, "truncated") {
		t.Fatalf("truncation diagnostic message = %q", diagnostic.Message)
	}
}
