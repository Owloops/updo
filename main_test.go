package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Owloops/updo/cli"
	"github.com/Owloops/updo/utils"
)

func TestReportErrorPrintsOnceWithHint(t *testing.T) {
	oldLog := utils.Log
	t.Cleanup(func() { utils.Log = oldLog })
	var out bytes.Buffer
	var errOut bytes.Buffer
	utils.ConfigureLog(&out, &errOut, cli.Options{NoColor: true})

	reportError(&cli.ExitError{Code: cli.ExitUsage, Err: errors.New("bad input"), Hint: "run 'updo --help'"})
	if out.Len() != 0 {
		t.Fatalf("error report wrote to stdout: %q", out.String())
	}
	want := "[error] bad input\n  hint: run 'updo --help'\n"
	if got := errOut.String(); got != want {
		t.Fatalf("error report = %q, want %q", got, want)
	}
}

func TestReportErrorSkipsSilentExit(t *testing.T) {
	oldLog := utils.Log
	t.Cleanup(func() { utils.Log = oldLog })
	var out bytes.Buffer
	var errOut bytes.Buffer
	utils.ConfigureLog(&out, &errOut, cli.Options{NoColor: true})

	reportError(&cli.ExitError{Code: cli.ExitFailure})
	if out.Len() != 0 || errOut.Len() != 0 {
		t.Fatalf("silent exit wrote output: stdout=%q stderr=%q", out.String(), errOut.String())
	}
}
