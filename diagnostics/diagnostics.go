// Package diagnostics provides structured runtime warning and error output.
package diagnostics

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

const (
	LevelWarning = "warning"
	LevelError   = "error"
)

// Record is a structured warning or error produced while monitoring.
type Record struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
}

// HumanFormatter writes a diagnostic when structured output is disabled.
type HumanFormatter func(writer io.Writer, level, message string)

var output = struct {
	sync.Mutex
	writer     io.Writer
	structured bool
	formatter  HumanFormatter
}{}

// Configure sets the diagnostic destination and format. A nil writer restores
// dynamic os.Stderr lookup, and a nil formatter restores plain text output.
func Configure(writer io.Writer, structured bool, formatter HumanFormatter) {
	output.Lock()
	defer output.Unlock()
	output.writer = writer
	output.structured = structured
	output.formatter = formatter
}

// Warning reports a monitoring warning without interrupting the run.
func Warning(message string) {
	write(LevelWarning, message)
}

// Error reports a monitoring error without interrupting the run.
func Error(message string) {
	write(LevelError, message)
}

func write(level, message string) {
	output.Lock()
	defer output.Unlock()

	writer := output.writer
	if writer == nil {
		writer = os.Stderr
	}
	if output.structured {
		encoder := json.NewEncoder(writer)
		encoder.SetEscapeHTML(false)
		_ = encoder.Encode(Record{
			Type:      level,
			Timestamp: time.Now(),
			Level:     level,
			Message:   message,
		})
		return
	}

	if output.formatter != nil {
		output.formatter(writer, level, message)
		return
	}
	label := "Warning"
	if level == LevelError {
		label = "Error"
	}
	_, _ = fmt.Fprintf(writer, "%s: %s\n", label, message)
}
