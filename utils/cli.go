package utils

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Owloops/updo/cli"
)

const (
	_defaultBarWidth = 40
	_statusBarWidth  = 30
	_spinnerInterval = 100 * time.Millisecond
)

var (
	_spinnerChars = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
)

type CLI struct {
	printer *cli.Output
}

var Log = CLI{}

func NewCLI() CLI {
	return CLI{}
}

func NewCLIWithWriters(out, errOut io.Writer, options cli.Options) CLI {
	return CLI{printer: cli.NewOutput(out, errOut, options)}
}

func ConfigureLog(out, errOut io.Writer, options cli.Options) {
	Log = NewCLIWithWriters(out, errOut, options)
}

func (c CLI) output() *cli.Output {
	if c.printer != nil {
		return c.printer
	}
	return cli.NewOutput(os.Stdout, os.Stderr, cli.Options{})
}

func (c CLI) Error(msg string) {
	c.output().Error(msg)
}

func (c CLI) Warn(msg string) {
	c.output().Warn(msg)
}

func (c CLI) Info(msg string) {
	c.output().Info(msg)
}

func (c CLI) Success(msg string) {
	c.output().Success(msg)
}

func (c CLI) Hint(msg string) {
	c.output().Hint(msg)
}

func (c CLI) Plain(msg string) {
	c.output().Plain(msg)
}

func (c CLI) Println(args ...any) {
	c.output().Println(args...)
}

func (c CLI) Printf(format string, args ...any) {
	c.output().Printf(format, args...)
}

func (c CLI) PrintRole(role cli.Role, msg string) {
	c.output().PrintRole(role, msg)
}

func (c CLI) Sprint(role cli.Role, text string) string {
	return c.output().Sprint(role, text)
}

func (c CLI) Region(region string) string {
	return fmt.Sprintf("[%s]", region)
}

func (c CLI) Progress(current, total int, prefix string) {
	writer := c.output().Err
	if total == 0 {
		emptyBar := strings.Repeat("░", _defaultBarWidth)
		_, _ = fmt.Fprintf(writer, "\r%s [%s] %d/%d (0.0%%)", prefix, emptyBar, current, total)
		return
	}

	percent := float64(current) / float64(total) * 100
	filledWidth := int(float64(_defaultBarWidth) * float64(current) / float64(total))

	bar := strings.Repeat("█", filledWidth) + strings.Repeat("░", _defaultBarWidth-filledWidth)
	_, _ = fmt.Fprintf(writer, "\r%s [%s] %d/%d (%.1f%%)", prefix, bar, current, total, percent)

	if current == total {
		_, _ = fmt.Fprintln(writer)
	}
}

func (c CLI) ProgressWithStatus(current, total int, prefix, status string) {
	writer := c.output().Err
	percent := float64(current) / float64(total) * 100
	filledWidth := int(float64(_statusBarWidth) * float64(current) / float64(total))

	bar := strings.Repeat("█", filledWidth) + strings.Repeat("░", _statusBarWidth-filledWidth)
	_, _ = fmt.Fprintf(writer, "\r%s [%s] %d/%d (%.1f%%) - %s", prefix, bar, current, total, percent, status)

	if current == total {
		_, _ = fmt.Fprintln(writer)
	}
}

func (c CLI) Spinner(message string, stopCh <-chan bool) {
	writer := c.output().Err
	i := 0

	for {
		select {
		case <-stopCh:
			_, _ = fmt.Fprintf(writer, "\r%s\n", message)
			return
		default:
			_, _ = fmt.Fprintf(writer, "\r%s %s", _spinnerChars[i%len(_spinnerChars)], message)
			i++
			time.Sleep(_spinnerInterval)
		}
	}
}
