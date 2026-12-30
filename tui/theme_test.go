package tui

import (
	"testing"

	ui "github.com/Owloops/termui/v3"
	"github.com/Owloops/updo/config"
	"github.com/Owloops/updo/net"
)

func TestTargetRowUsesActivePalette(t *testing.T) {
	manager := NewManager([]config.Target{{Name: "one", URL: "http://one.test"}}, Options{})
	key := manager.keyRegistry.GetAllKeys()[0]

	if got, want := manager.targetRow(key, "local"), "[◉](fg:yellow) local"; got != want {
		t.Fatalf("pending row = %q, want %q", got, want)
	}
	manager.targetData[key.String()] = TargetData{Result: net.WebsiteCheckResult{IsUp: true}}
	if got, want := manager.targetRow(key, "local"), "[◉](fg:green) local"; got != want {
		t.Fatalf("up row = %q, want %q", got, want)
	}
	manager.targetData[key.String()] = TargetData{Result: net.WebsiteCheckResult{IsUp: false}}
	if got, want := manager.targetRow(key, "local"), "[◉](fg:red) local"; got != want {
		t.Fatalf("down row = %q, want %q", got, want)
	}
}

func TestLevelTagUsesActivePalette(t *testing.T) {
	pal := newPalette()
	if got, want := levelTagWithPalette(LogLevelInfo, pal), "[INF](fg:blue)"; got != want {
		t.Fatalf("info tag = %q, want %q", got, want)
	}
	if got, want := levelTagWithPalette(LogLevelWarning, pal), "[WRN](fg:yellow)"; got != want {
		t.Fatalf("warning tag = %q, want %q", got, want)
	}
	if got, want := levelTagWithPalette(LogLevelError, pal), "[ERR](fg:red)"; got != want {
		t.Fatalf("error tag = %q, want %q", got, want)
	}

	pal.info = ui.NewStyle(ui.ColorMagenta)
	if got, want := levelTagWithPalette(LogLevelInfo, pal), "[INF](fg:magenta)"; got != want {
		t.Fatalf("custom info tag = %q, want %q", got, want)
	}
}
