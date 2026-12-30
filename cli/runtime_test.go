package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
)

func resetRuntimeDiagnostics(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		ConfigureRuntimeDiagnostics(nil, Options{})
	})
}

func TestRuntimeDiagnosticsStructured(t *testing.T) {
	resetRuntimeDiagnostics(t)
	var errOut bytes.Buffer
	ConfigureRuntimeDiagnostics(&errOut, Options{NoColor: true, Structured: true})

	RuntimeWarning("response truncated")
	RuntimeError("metrics unavailable")

	lines := strings.Split(strings.TrimSpace(errOut.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("diagnostic lines = %d, want 2: %q", len(lines), errOut.String())
	}
	for i, want := range []RuntimeDiagnostic{
		{Type: runtimeLevelWarning, Level: runtimeLevelWarning, Message: "response truncated"},
		{Type: runtimeLevelError, Level: runtimeLevelError, Message: "metrics unavailable"},
	} {
		var got RuntimeDiagnostic
		if err := json.Unmarshal([]byte(lines[i]), &got); err != nil {
			t.Fatalf("diagnostic %d is not JSON: %v", i, err)
		}
		if got.Type != want.Type || got.Level != want.Level || got.Message != want.Message {
			t.Errorf("diagnostic %d = %+v, want type/level/message %+v", i, got, want)
		}
		if got.Timestamp.IsZero() {
			t.Errorf("diagnostic %d has zero timestamp", i)
		}
	}
	if strings.Contains(errOut.String(), "\x1b[") {
		t.Fatalf("structured diagnostics contain ANSI: %q", errOut.String())
	}
}

func TestRuntimeDiagnosticsHuman(t *testing.T) {
	resetRuntimeDiagnostics(t)
	var errOut bytes.Buffer
	ConfigureRuntimeDiagnostics(&errOut, Options{NoColor: true})

	RuntimeWarning("response truncated")
	RuntimeError("metrics unavailable")

	want := "[warn] response truncated\n[error] metrics unavailable\n"
	if got := errOut.String(); got != want {
		t.Fatalf("human diagnostics = %q, want %q", got, want)
	}
}

func TestRuntimeDiagnosticsDefaultUsesCurrentStderr(t *testing.T) {
	resetRuntimeDiagnostics(t)
	ConfigureRuntimeDiagnostics(nil, Options{NoColor: true})

	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	RuntimeWarning("dynamic stderr")
	_ = w.Close()
	os.Stderr = oldStderr
	output, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(output), "[warn] dynamic stderr\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestRuntimeDiagnosticsConcurrent(t *testing.T) {
	resetRuntimeDiagnostics(t)
	var errOut bytes.Buffer
	ConfigureRuntimeDiagnostics(&errOut, Options{NoColor: true, Structured: true})

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			RuntimeWarning("concurrent warning")
		}()
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(errOut.String()), "\n")
	if len(lines) != 20 {
		t.Fatalf("diagnostic lines = %d, want 20", len(lines))
	}
	for _, line := range lines {
		var diagnostic RuntimeDiagnostic
		if err := json.Unmarshal([]byte(line), &diagnostic); err != nil {
			t.Fatalf("interleaved diagnostic is not JSON: %v", err)
		}
	}
}
