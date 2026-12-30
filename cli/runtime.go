package cli

import (
	"io"

	"github.com/Owloops/updo/diagnostics"
)

const (
	runtimeLevelWarning = diagnostics.LevelWarning
	runtimeLevelError   = diagnostics.LevelError
)

// RuntimeDiagnostic is a structured warning or error produced while monitoring.
type RuntimeDiagnostic = diagnostics.Record

// ConfigureRuntimeDiagnostics sets the destination and format for runtime
// warnings and errors. A nil errOut restores dynamic os.Stderr lookup.
func ConfigureRuntimeDiagnostics(errOut io.Writer, options Options) {
	diagnostics.Configure(errOut, options.Structured, func(writer io.Writer, level, message string) {
		output := NewOutput(io.Discard, writer, options)
		if level == diagnostics.LevelWarning {
			output.Warn(message)
			return
		}
		output.Error(message)
	})
}

// RuntimeWarning reports a monitoring warning without interrupting the run.
func RuntimeWarning(message string) {
	diagnostics.Warning(message)
}

// RuntimeError reports a monitoring error without interrupting the run.
func RuntimeError(message string) {
	diagnostics.Error(message)
}
