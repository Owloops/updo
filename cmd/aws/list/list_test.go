package list

import (
	"strings"
	"testing"
)

func TestMonitoringHintUsesSupportedFlag(t *testing.T) {
	got := monitoringHint([]string{"us-east-1", "eu-west-1"})
	want := "run 'updo monitor --regions us-east-1,eu-west-1 https://example.com' to monitor these regions"
	if got != want {
		t.Fatalf("monitoringHint() = %q, want %q", got, want)
	}
	if strings.Contains(got, "--aws-regions") {
		t.Fatalf("monitoring hint uses the removed flag: %q", got)
	}
}
