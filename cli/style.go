package cli

import (
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

type Role int

const (
	RoleDefault Role = iota
	RoleAccent
	RoleCommand
	RoleOption
	RoleMuted
	RoleInfo
	RoleSuccess
	RoleWarn
	RoleError
)

type Options struct {
	NoColor    bool
	ForceColor bool
	NoHints    bool
	Structured bool
}

type Style struct {
	enabled   bool
	trueColor bool
}

func NewStyle(writer io.Writer, options Options) Style {
	_, noColorEnv := os.LookupEnv("NO_COLOR")
	forceColor := options.ForceColor || os.Getenv("FORCE_COLOR") != ""

	enabled := false
	switch {
	case options.NoColor, noColorEnv:
		enabled = false
	case forceColor:
		enabled = true
	case os.Getenv("TERM") == "dumb":
		enabled = false
	default:
		enabled = isTerminal(writer)
	}

	return Style{
		enabled:   enabled,
		trueColor: TrueColorSupported(),
	}
}

func TrueColorSupported() bool {
	colorTerm := strings.ToLower(os.Getenv("COLORTERM"))
	return strings.Contains(colorTerm, "truecolor") || strings.Contains(colorTerm, "24bit")
}

func isTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

func (s Style) Apply(role Role, text string) string {
	if !s.enabled || text == "" || role == RoleDefault {
		return text
	}

	code := ""
	switch role {
	case RoleAccent:
		if s.trueColor {
			code = "38;2;255;108;25"
		} else {
			code = "38;5;208"
		}
	case RoleCommand:
		code = "36"
	case RoleOption, RoleWarn:
		code = "33"
	case RoleMuted:
		code = "90"
	case RoleInfo:
		code = "34"
	case RoleSuccess:
		code = "32"
	case RoleError:
		code = "31"
	default:
		return text
	}

	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
