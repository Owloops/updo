package deploy

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

func TestDeployExamplesUseAWSCommandPath(t *testing.T) {
	if !strings.Contains(DeployCmd.Example, "updo aws deploy") {
		t.Fatalf("deploy examples do not use the AWS command path:\n%s", DeployCmd.Example)
	}
	if strings.Contains(DeployCmd.Example, "updo deploy") {
		t.Fatalf("deploy examples contain the old invalid command path:\n%s", DeployCmd.Example)
	}
}

func TestExecutionHint(t *testing.T) {
	got := executionHint([]string{"us-east-1", "eu-west-1"}, "production")
	want := "run 'updo aws deploy --regions us-east-1,eu-west-1 --profile production' to execute the deployment"
	if got != want {
		t.Fatalf("executionHint() = %q, want %q", got, want)
	}
}

func TestDryRunSeparatesPlanAndDiagnostics(t *testing.T) {
	oldLog := utils.Log
	t.Cleanup(func() { utils.Log = oldLog })
	var out bytes.Buffer
	var errOut bytes.Buffer
	utils.ConfigureLog(&out, &errOut, cli.Options{NoColor: true})

	cmd := &cobra.Command{Use: "deploy"}
	cmd.Flags().StringSlice("regions", nil, "")
	cmd.Flags().String("profile", "", "")
	cmd.Flags().Bool("dry-run", false, "")
	cmd.Flags().Bool("sequential", false, "")
	for name, value := range map[string]string{
		"regions": "us-east-1,eu-west-1",
		"profile": "production",
		"dry-run": "true",
	} {
		if err := cmd.Flags().Set(name, value); err != nil {
			t.Fatalf("set %s: %v", name, err)
		}
	}

	if err := DeployCmd.RunE(cmd, nil); err != nil {
		t.Fatalf("dry run returned an error: %v", err)
	}
	if got := out.String(); !strings.Contains(got, "function: updo-executor-{region}") || strings.Contains(got, "[info]") || strings.Contains(got, "hint:") {
		t.Fatalf("plan data was not kept on stdout:\n%s", got)
	}
	if got := errOut.String(); !strings.Contains(got, "[info] dry run:") || !strings.Contains(got, "hint: run 'updo aws deploy --regions us-east-1,eu-west-1 --profile production'") {
		t.Fatalf("diagnostics and hint were not kept on stderr:\n%s", got)
	}
}
