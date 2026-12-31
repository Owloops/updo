package cli

import (
	"bytes"
	"os"
	"testing"
)

func clearColorEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{"NO_COLOR", "FORCE_COLOR", "TERM", "COLORTERM"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}
}

func TestStyleColorPrecedence(t *testing.T) {
	tests := []struct {
		name       string
		options    Options
		noColor    bool
		forceColor bool
		term       string
		want       string
	}{
		{name: "non terminal", want: "monitor"},
		{name: "forced color", forceColor: true, want: "\x1b[36mmonitor\x1b[0m"},
		{name: "explicit disable beats force", options: Options{NoColor: true, ForceColor: true}, forceColor: true, want: "monitor"},
		{name: "environment disable beats force", noColor: true, forceColor: true, want: "monitor"},
		{name: "dumb terminal", term: "dumb", want: "monitor"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			clearColorEnvironment(t)
			if test.noColor {
				t.Setenv("NO_COLOR", "1")
			}
			if test.forceColor {
				t.Setenv("FORCE_COLOR", "1")
			}
			if test.term != "" {
				t.Setenv("TERM", test.term)
			}

			style := NewStyle(&bytes.Buffer{}, test.options)
			if got := style.Apply(RoleCommand, "monitor"); got != test.want {
				t.Fatalf("Apply() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestStyleAccentColor(t *testing.T) {
	t.Run("truecolor", func(t *testing.T) {
		clearColorEnvironment(t)
		t.Setenv("FORCE_COLOR", "1")
		t.Setenv("COLORTERM", "truecolor")

		style := NewStyle(&bytes.Buffer{}, Options{})
		want := "\x1b[38;2;255;108;25mupdo\x1b[0m"
		if got := style.Apply(RoleAccent, "updo"); got != want {
			t.Fatalf("Apply() = %q, want %q", got, want)
		}
	})

	t.Run("indexed fallback", func(t *testing.T) {
		clearColorEnvironment(t)
		t.Setenv("FORCE_COLOR", "1")

		style := NewStyle(&bytes.Buffer{}, Options{})
		want := "\x1b[38;5;208mupdo\x1b[0m"
		if got := style.Apply(RoleAccent, "updo"); got != want {
			t.Fatalf("Apply() = %q, want %q", got, want)
		}
	})
}

func TestOutputSeparatesDataAndDiagnostics(t *testing.T) {
	clearColorEnvironment(t)
	var out bytes.Buffer
	var errOut bytes.Buffer
	output := NewOutput(&out, &errOut, Options{NoColor: true})

	output.Plain("result")
	output.PrintRole(RoleSuccess, "up")
	output.Info("information")
	output.Warn("warning")
	output.Error("failure")
	output.Success("done")
	output.Hint("run 'updo monitor https://example.com'")

	if got, want := out.String(), "result\nup\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	wantErr := "[info] information\n" +
		"[warn] warning\n" +
		"[error] failure\n" +
		"[ok] done\n" +
		"  hint: run 'updo monitor https://example.com'\n"
	if got := errOut.String(); got != wantErr {
		t.Errorf("stderr = %q, want %q", got, wantErr)
	}
}

func TestOutputColorsEachStreamIndependently(t *testing.T) {
	clearColorEnvironment(t)
	var out bytes.Buffer
	var errOut bytes.Buffer
	output := NewOutput(&out, &errOut, Options{ForceColor: true})

	output.PrintRole(RoleCommand, "monitor")
	output.Error("failure")

	if got, want := out.String(), "\x1b[36mmonitor\x1b[0m\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if got, want := errOut.String(), "\x1b[31m[error]\x1b[0m failure\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestOutputSuppressesHintsInStructuredMode(t *testing.T) {
	clearColorEnvironment(t)
	var out bytes.Buffer
	var errOut bytes.Buffer
	output := NewOutput(&out, &errOut, Options{NoHints: true})

	output.Hint("run 'updo monitor https://example.com'")
	if errOut.Len() != 0 {
		t.Fatalf("structured mode wrote a human hint: %q", errOut.String())
	}
}
