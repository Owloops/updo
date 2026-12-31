package widgets

import (
	"testing"

	ui "github.com/Owloops/termui/v3"
)

func TestMarkupStyleUsesPaletteColor(t *testing.T) {
	tests := []struct {
		name  string
		style ui.Style
		want  string
	}{
		{name: "info", style: ui.NewStyle(ui.ColorBlue), want: "[INF](fg:blue)"},
		{name: "success", style: ui.NewStyle(ui.ColorGreen), want: "[INF](fg:green)"},
		{name: "warning", style: ui.NewStyle(ui.ColorYellow), want: "[INF](fg:yellow)"},
		{name: "error", style: ui.NewStyle(ui.ColorRed), want: "[INF](fg:red)"},
		{name: "RGB fallback", style: ui.NewStyle(ui.Color(999999)), want: "[INF](fg:clear)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := MarkupStyle(test.style, "INF"); got != test.want {
				t.Fatalf("MarkupStyle() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDefaultStageColorsReturnsIndependentMaps(t *testing.T) {
	first := DefaultStageColors()
	first[StageWait] = ui.ColorRed
	second := DefaultStageColors()
	if got, want := second[StageWait], ui.ColorCyan; got != want {
		t.Fatalf("StageWait color = %v, want %v", got, want)
	}
}
