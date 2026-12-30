package simple

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/config"
	"github.com/Owloops/updo/net"
	"github.com/Owloops/updo/stats"
	"github.com/Owloops/updo/utils"
)

func TestOutputManagerPrintsHeaderAndStatusText(t *testing.T) {
	oldLog := utils.Log
	t.Cleanup(func() { utils.Log = oldLog })
	var out bytes.Buffer
	var errOut bytes.Buffer
	utils.ConfigureLog(&out, &errOut, cli.Options{NoColor: true})

	target := config.Target{Name: "Example", URL: "http://example.com"}
	manager := NewOutputManager([]config.Target{target}, net.IPAny)
	manager.PrintHeader()
	manager.PrintResult(TargetResult{
		Target: target,
		Result: net.WebsiteCheckResult{
			IsUp:         true,
			StatusCode:   200,
			ResolvedIP:   "192.0.2.1",
			ResponseTime: 25 * time.Millisecond,
		},
		Stats:    stats.Stats{UptimePercent: 100},
		Sequence: 1,
	})
	manager.PrintResult(TargetResult{
		Target: target,
		Result: net.WebsiteCheckResult{
			IsUp:            false,
			StatusCode:      503,
			ResponseTime:    40 * time.Millisecond,
			AssertText:      "ready",
			AssertionPassed: false,
		},
		Stats:    stats.Stats{UptimePercent: 0},
		Sequence: 2,
	})

	got := out.String()
	for _, want := range []string{
		"updo http://example.com",
		"up from 192.0.2.1 seq=1 time=25ms status=200 uptime=100.0%",
		"down seq=2 time=40ms status=503 (assertion failed) uptime=0.0%",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output does not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\x1b[") {
		t.Fatalf("no-color output contains ANSI sequences:\n%q", got)
	}
	if errOut.Len() != 0 {
		t.Fatalf("routine results wrote diagnostics to stderr: %q", errOut.String())
	}
}
