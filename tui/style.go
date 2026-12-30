package tui

import (
	"math"
	"strconv"

	ui "github.com/Owloops/termui/v3"
	"github.com/Owloops/updo/cli"
	uw "github.com/Owloops/updo/widgets"
	"github.com/gdamore/tcell/v2"
)

const (
	_gradientSteps = 48
	_rgbColorBits  = 64
)

var _orangeGradient = []gradientStop{
	{at: 0, red: 0xff, green: 0x6c, blue: 0x19},
	{at: 1, red: 0xff, green: 0xd0, blue: 0x55},
}

type gradientStop struct {
	at               float64
	red, green, blue int32
}

type palette struct {
	text        ui.Style
	strong      ui.Style
	muted       ui.Style
	faint       ui.Style
	accent      ui.Style
	accentBar   ui.Style
	chart       []ui.Style
	selected    ui.Style
	good        ui.Style
	warn        ui.Style
	bad         ui.Style
	info        ui.Style
	stageColors map[string]ui.Color
}

func newPalette() palette {
	accent := brandColor()
	return palette{
		text:        ui.NewStyle(ui.ColorClear),
		strong:      ui.NewStyle(ui.ColorClear, ui.ColorClear, ui.ModifierBold),
		muted:       ui.NewStyle(uw.RoleMuted.Color()),
		faint:       ui.NewStyle(uw.RoleFaint.Color()),
		accent:      ui.NewStyle(accent, ui.ColorClear, ui.ModifierBold),
		accentBar:   ui.NewStyle(ui.ColorBlack, accent),
		chart:       chartGradient(),
		selected:    ui.NewStyle(uw.RoleSelection.Color(), uw.RoleSelectionBackground.Color(), ui.ModifierBold),
		good:        ui.NewStyle(uw.RoleSuccess.Color(), ui.ColorClear, ui.ModifierBold),
		warn:        ui.NewStyle(uw.RoleWarning.Color(), ui.ColorClear, ui.ModifierBold),
		bad:         ui.NewStyle(uw.RoleError.Color(), ui.ColorClear, ui.ModifierBold),
		info:        ui.NewStyle(uw.RoleInfo.Color(), ui.ColorClear, ui.ModifierBold),
		stageColors: uw.DefaultStageColors(),
	}
}

func brandColor() ui.Color {
	if cli.TrueColorSupported() {
		return rgbColor(0xff, 0x6c, 0x19)
	}
	return uw.RoleAccent.Color()
}

// Bold black renders as bright black in many terminals, which washes out on a coloured pill.
func pill(style ui.Style) ui.Style {
	return ui.NewStyle(ui.ColorBlack, style.Fg)
}

func chartGradient() []ui.Style {
	if strconv.IntSize < _rgbColorBits || !cli.TrueColorSupported() {
		return []ui.Style{ui.NewStyle(uw.RoleAccent.Color())}
	}

	gradient := make([]ui.Style, 0, _gradientSteps)
	for step := range _gradientSteps {
		position := float64(step) / float64(_gradientSteps-1)
		gradient = append(gradient, ui.NewStyle(gradientColor(_orangeGradient, position)))
	}
	return gradient
}

func gradientColor(stops []gradientStop, position float64) ui.Color {
	low, high := stops[0], stops[len(stops)-1]
	for i := 1; i < len(stops); i++ {
		if position <= stops[i].at {
			low, high = stops[i-1], stops[i]
			break
		}
	}

	ratio := (position - low.at) / (high.at - low.at)
	mix := func(from, to int32) int32 {
		return from + int32(math.Round(float64(to-from)*ratio))
	}
	return rgbColor(mix(low.red, high.red), mix(low.green, high.green), mix(low.blue, high.blue))
}

func rgbColor(red, green, blue int32) ui.Color {
	rgb := tcell.NewRGBColor(red, green, blue)
	return ui.Color(rgb) //nolint:gosec // RGB colours carry flag bits above 32, which chartGradient checks fit in int
}
