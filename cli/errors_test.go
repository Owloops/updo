package cli

import (
	"errors"
	"fmt"
	"testing"
)

func TestExitCode(t *testing.T) {
	usage := &ExitError{Code: ExitUsage, Err: errors.New("bad input")}
	if got := ExitCode(usage); got != ExitUsage {
		t.Fatalf("ExitCode(usage) = %d, want %d", got, ExitUsage)
	}
	if got := ExitCode(fmt.Errorf("wrapped: %w", usage)); got != ExitUsage {
		t.Fatalf("ExitCode(wrapped) = %d, want %d", got, ExitUsage)
	}
	if got := ExitCode(errors.New("runtime")); got != ExitFailure {
		t.Fatalf("ExitCode(runtime) = %d, want %d", got, ExitFailure)
	}
	if got := ExitCode(nil); got != ExitSuccess {
		t.Fatalf("ExitCode(nil) = %d, want %d", got, ExitSuccess)
	}
}

func TestExitErrorMessageAndUnwrap(t *testing.T) {
	cause := errors.New("cause")
	err := &ExitError{Code: ExitFailure, Err: cause}
	if got := err.Error(); got != "cause" {
		t.Fatalf("Error() = %q, want cause", got)
	}
	if !errors.Is(err, cause) {
		t.Fatal("ExitError does not unwrap its cause")
	}
	silent := &ExitError{Code: ExitFailure}
	if got := silent.Error(); got != "exit status 1" {
		t.Fatalf("silent Error() = %q, want exit status 1", got)
	}
}
