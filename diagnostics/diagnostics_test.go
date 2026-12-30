package diagnostics

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"
)

func resetDiagnostics(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		Configure(nil, false, nil)
	})
}

func TestStructuredDiagnostic(t *testing.T) {
	resetDiagnostics(t)
	var errOut bytes.Buffer
	Configure(&errOut, true, nil)

	Warning("response truncated")

	var record Record
	if err := json.Unmarshal(errOut.Bytes(), &record); err != nil {
		t.Fatalf("diagnostic is not JSON: %v", err)
	}
	if record.Type != LevelWarning || record.Level != LevelWarning || record.Message != "response truncated" {
		t.Fatalf("diagnostic = %+v", record)
	}
	if record.Timestamp.IsZero() {
		t.Fatal("diagnostic has zero timestamp")
	}
}

func TestDefaultHumanDiagnosticUsesCurrentStderr(t *testing.T) {
	resetDiagnostics(t)
	Configure(nil, false, nil)

	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()

	Warning("response truncated")
	Error("metrics unavailable")
	_ = w.Close()
	os.Stderr = oldStderr
	output, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}

	want := "Warning: response truncated\nError: metrics unavailable\n"
	if got := string(output); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}
