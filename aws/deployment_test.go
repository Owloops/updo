package aws

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
)

func TestDefaultRegionsReturnsCopy(t *testing.T) {
	first := DefaultRegions()
	first[0] = "changed"
	second := DefaultRegions()
	if second[0] == "changed" || !reflect.DeepEqual(second, _defaultRegions) {
		t.Fatalf("DefaultRegions() exposed shared state: %q", second)
	}
}

func TestProcessResults(t *testing.T) {
	oldLog := utils.Log
	t.Cleanup(func() { utils.Log = oldLog })
	var out bytes.Buffer
	var errOut bytes.Buffer
	utils.ConfigureLog(&out, &errOut, cli.Options{NoColor: true})

	results := []DeploymentResult{
		{Region: "us-east-1", Success: true},
		{Region: "eu-west-1", Error: "boom"},
	}
	successful, failed, failedRegions := ProcessResults(results)
	if successful != 1 || failed != 1 || !reflect.DeepEqual(failedRegions, []string{"eu-west-1"}) {
		t.Fatalf("ProcessResults() = %d, %d, %q", successful, failed, failedRegions)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), "[error] [eu-west-1] boom") {
		t.Fatalf("failure diagnostics were not written to stderr: stdout=%q stderr=%q", out.String(), errOut.String())
	}
}
