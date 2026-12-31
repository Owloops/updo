package cli

import (
	"fmt"
	"io"
	"os"
)

type Output struct {
	Out io.Writer
	Err io.Writer

	outStyle Style
	errStyle Style
	noHints  bool
}

func NewOutput(out, errOut io.Writer, options Options) *Output {
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}

	return &Output{
		Out:      out,
		Err:      errOut,
		outStyle: NewStyle(out, options),
		errStyle: NewStyle(errOut, options),
		noHints:  options.NoHints,
	}
}

func (o *Output) Plain(message string) {
	_, _ = fmt.Fprintln(o.Out, message)
}

func (o *Output) Println(args ...any) {
	_, _ = fmt.Fprintln(o.Out, args...)
}

func (o *Output) Printf(format string, args ...any) {
	_, _ = fmt.Fprintf(o.Out, format, args...)
}

func (o *Output) PrintRole(role Role, message string) {
	_, _ = fmt.Fprintln(o.Out, o.outStyle.Apply(role, message))
}

func (o *Output) Sprint(role Role, text string) string {
	return o.outStyle.Apply(role, text)
}

func (o *Output) Info(message string) {
	o.logLine(RoleInfo, "[info]", message)
}

func (o *Output) Warn(message string) {
	o.logLine(RoleWarn, "[warn]", message)
}

func (o *Output) Error(message string) {
	o.logLine(RoleError, "[error]", message)
}

func (o *Output) Success(message string) {
	o.logLine(RoleSuccess, "[ok]", message)
}

func (o *Output) Hint(message string) {
	if o.noHints {
		return
	}
	_, _ = fmt.Fprintf(o.Err, "  %s %s\n", o.errStyle.Apply(RoleMuted, "hint:"), message)
}

func (o *Output) logLine(role Role, label, message string) {
	_, _ = fmt.Fprintf(o.Err, "%s %s\n", o.errStyle.Apply(role, label), message)
}
