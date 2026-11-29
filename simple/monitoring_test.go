package simple

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Owloops/updo/aws"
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
