//go:build !darwin

package kit

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	windowMaterial = mygo.VibrancyMica
	titleBarStyle  = mygo.TitleBarHidden
	glassSidebar   = false
	showAppName    = true
	sidebarInset   = 0
	searchRadius   = 0
	systemControls = false
	// showsPill marks the chosen sidebar item with a pill, as Windows 11.
	showsPill = true
)

// navItem styles a sidebar item as Windows 11's: the chosen one tinted
// with the accent.
var navItem = s.Checked(s.Background(s.Palette.Accent.Alpha(.12)), s.TextColor(s.Palette.Accent))

// navGlyph is the color of a sidebar item's icon: the accent when chosen,
// muted otherwise.
func navGlyph(t *ui.Theme, chosen bool) s.Color {
	if chosen {
		return t.Accent
	}
	return t.TextMuted
}

func sidebarPane(e ui.Element) ui.Element { return e }

func popoverLook(ui.Element) {}

// systemLook gives t Windows 11's surfaces, translucent so that Mica shows
// through, and text colors that reach 4.5:1 on them. In a dark theme
// tooltips and toasts are gray as Windows 11's flyouts, not turned over to
// light.
func systemLook(t *ui.Theme) {
	white := s.Hex("#ffffff")
	if t.Dark {
		t.Background = s.Hex("#202020")
		t.Surface = white.Alpha(.06)
		t.SurfaceHover = white.Alpha(.085)
		t.SurfacePressed = white.Alpha(.12)
		t.Border = white.Alpha(.08)
		t.TextMuted = s.Hex("#a6a6a6")
		t.Inverse, t.InverseText = s.Hex("#2c2c2c"), t.Text
	} else {
		black := s.Hex("#000000")
		t.Background = s.Hex("#f3f3f3")
		t.Surface = white.Alpha(.7)
		t.SurfaceHover = black.Alpha(.04)
		t.SurfacePressed = black.Alpha(.07)
		t.Border = black.Alpha(.09)
		t.TextMuted = s.Hex("#616169")
		t.Danger = s.Hex("#c42b1c")
		t.Warning = s.Hex("#9d5d00")
		t.Success = s.Hex("#0f7b0f")
	}
}

func controlFaces() (base, hover, pressed, check s.Color) {
	return s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Background
}

var thumbFill = s.LightDark(s.Hex("#ffffff"), s.Palette.SurfacePressed)

// segmentThumb is the chosen segment as Windows 11's: a raised card.
func segmentThumb() (fill, text s.Color) { return thumbFill, s.Palette.Text }
