package widgets

import (
	"fmt"

	ui "github.com/Owloops/termui/v3"
)

// Role is a semantic color role shared by TUI widgets and markup adapters.
type Role int

const (
	RoleDefault Role = iota
	RoleAccent
	RoleMuted
	RoleFaint
	RoleSelection
	RoleSelectionBackground
	RoleInfo
	RoleSuccess
	RoleWarning
	RoleError
)

func (r Role) Color() ui.Color {
	switch r {
	case RoleAccent:
		return 208
	case RoleMuted:
		return 245
	case RoleFaint:
		return 240
	case RoleSelection:
		return 255
	case RoleSelectionBackground:
		return 237
	case RoleInfo:
		return ui.ColorBlue
	case RoleSuccess:
		return ui.ColorGreen
	case RoleWarning:
		return ui.ColorYellow
	case RoleError:
		return ui.ColorRed
	default:
		return ui.ColorClear
	}
}

// MarkupName returns the closest color supported by termui's markup parser.
// Direct widget rendering uses Color instead, so RGB styles are not lost.
func (r Role) MarkupName() string {
	switch r {
	case RoleAccent, RoleWarning:
		return "yellow"
	case RoleInfo:
		return "blue"
	case RoleSuccess:
		return "green"
	case RoleError:
		return "red"
	case RoleDefault:
		return "clear"
	default:
		return "white"
	}
}

// Markup applies a semantic role using termui's styled-text syntax.
func Markup(role Role, text string) string {
	return markupWithName(role.MarkupName(), text)
}

// MarkupStyle adapts a direct style to termui's limited markup color set.
// RGB colors fall back to clear because the parser cannot represent them.
func MarkupStyle(style ui.Style, text string) string {
	name := "clear"
	switch style.Fg {
	case ui.ColorBlack:
		name = "black"
	case ui.ColorRed:
		name = "red"
	case ui.ColorGreen:
		name = "green"
	case ui.ColorYellow:
		name = "yellow"
	case ui.ColorBlue:
		name = "blue"
	case ui.ColorMagenta:
		name = "magenta"
	case ui.ColorCyan:
		name = "cyan"
	case ui.ColorWhite:
		name = "white"
	}
	return markupWithName(name, text)
}

func markupWithName(name, text string) string {
	return fmt.Sprintf("[%s](fg:%s)", text, name)
}

// DefaultStageColors returns the semantic colors used by timing waterfalls.
func DefaultStageColors() map[string]ui.Color {
	return map[string]ui.Color{
		StageWait:     ui.ColorCyan,
		StageDNS:      ui.ColorYellow,
		StageTCP:      ui.ColorRed,
		StageTLS:      ui.ColorMagenta,
		StageTTFB:     ui.ColorBlue,
		StageDownload: ui.ColorGreen,
	}
}
