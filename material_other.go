//go:build !darwin

package kit

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	windowMaterial = mygo.VibrancyMica
	titleBarStyle  = mygo.TitleBarHidden
	glassSidebar   = false
	showAppName    = true
	sidebarInset   = 0
	navRowPad      = 0
	searchRadius   = 0
	systemControls = false
)

func sidebarPane(e ui.Element) ui.Element { return e }

func popoverLook(ui.Element) {}

// systemLook gives t Windows 11's surfaces, translucent so that Mica shows
// through, and text colors that reach 4.5:1 on them. In a dark theme
// tooltips and toasts are gray as Windows 11's flyouts, not turned over to
// light.
func systemLook(t *ui.Theme) {
	white := ui.Hex("#ffffff")
	if t.Dark {
		t.Background = ui.Hex("#202020")
		t.Surface = white.Alpha(.06)
		t.SurfaceHover = white.Alpha(.085)
		t.SurfacePressed = white.Alpha(.12)
		t.Border = white.Alpha(.08)
		t.TextMuted = ui.Hex("#a6a6a6")
		t.Inverse, t.InverseText = ui.Hex("#2c2c2c"), t.Text
	} else {
		black := ui.Hex("#000000")
		t.Background = ui.Hex("#f3f3f3")
		t.Surface = white.Alpha(.7)
		t.SurfaceHover = black.Alpha(.04)
		t.SurfacePressed = black.Alpha(.07)
		t.Border = black.Alpha(.09)
		t.TextMuted = ui.Hex("#616169")
		t.Danger = ui.Hex("#c42b1c")
		t.Warning = ui.Hex("#9d5d00")
		t.Success = ui.Hex("#0f7b0f")
	}
}

func controlFaces(t *ui.Theme) (base, hover, pressed, check ui.Color) {
	return t.Surface, t.SurfaceHover, t.SurfacePressed, t.Background
}

// segmentThumb is the chosen segment as Windows 11's: a raised card.
func segmentThumb(t *ui.Theme) (fill, text ui.Color) {
	if t.Dark {
		return t.SurfacePressed, t.Text
	}
	return ui.Hex("#ffffff"), t.Text
}

// navLook styles a sidebar item as Windows 11's: the chosen one tinted with
// the accent and marked with a pill, the others' icons muted.
func navLook(t *ui.Theme, chosen bool) (icon, label, fill ui.Color, pill bool) {
	if chosen {
		return t.Accent, t.Accent, t.Accent.Alpha(.12), true
	}
	return t.TextMuted, ui.Color{}, ui.Color{}, false
}
