package root

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
	"github.com/spf13/cobra"
)

func TestConfigureOutputHonorsStructuredAndNoColorFlags(t *testing.T) {
	oldLog := utils.Log
	t.Cleanup(func() {
		utils.Log = oldLog
		cli.ConfigureRuntimeDiagnostics(nil, cli.Options{})
	})
	t.Setenv("FORCE_COLOR", "1")

	cmd := &cobra.Command{Use: "monitor"}
	cmd.Flags().Bool("no-color", false, "")
	cmd.Flags().Bool("log", false, "")
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	if err := cmd.Flags().Set("no-color", "true"); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Flags().Set("log", "true"); err != nil {
		t.Fatal(err)
	}
	configureOutput(cmd)

	utils.Log.Error("bad input")
	utils.Log.Hint("hidden hint")
	cli.RuntimeError("metrics unavailable")

	lines := strings.Split(strings.TrimSpace(errOut.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("stderr lines = %d, want 2: %q", len(lines), errOut.String())
	}
	if got, want := lines[0], "[error] bad input"; got != want {
		t.Fatalf("command error = %q, want %q", got, want)
	}
	var diagnostic cli.RuntimeDiagnostic
	if err := json.Unmarshal([]byte(lines[1]), &diagnostic); err != nil {
		t.Fatalf("runtime error is not JSON: %v", err)
	}
	if diagnostic.Type != "error" || diagnostic.Level != "error" || diagnostic.Message != "metrics unavailable" {
		t.Fatalf("runtime diagnostic = %+v", diagnostic)
	}
	if out.Len() != 0 {
		t.Fatalf("diagnostics wrote to stdout: %q", out.String())
	}
}
