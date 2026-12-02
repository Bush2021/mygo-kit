package kit

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

// On macOS the sidebar floats as a pane of the system's Liquid Glass over
// the window's color, with the window buttons on it, as in Mail and Finder
// on macOS 26.
const (
	windowMaterial = mygo.VibrancySidebar
	titleBarStyle  = mygo.TitleBarHiddenInset
	glassSidebar   = true
	showAppName    = false
	sidebarInset   = 8
)

// popoverLook makes a popover's panel a pane of Liquid Glass, as AppKit's
// popovers on macOS 26 and later. The shader draws it, as the system's
// glass would show only the window behind the page.
func popoverLook(p ui.Element) {
	p.Material(glass.Glass{}).Radius(16).Border(1, ui.Transparent)
}

func sidebarPane(e ui.Element) ui.Element {
	return e.Margin(sidebarInset).Radius(18).Material(glass.Glass{Native: true})
}

// navRowPad and searchRadius size a sidebar's rows and a search field as
// AppKit's: rows 24 points tall, search fields capsules.
const (
	navRowPad    = 4
	searchRadius = 999
	// systemControls draws buttons and check boxes as AppKit's.
	systemControls = true
)

// systemLook keeps MyGo's colors and sizes, which are AppKit's.
func systemLook(*ui.Theme) {}

// controlFaces are AppKit's fills, measured on macOS 27: a push button's
// and a segmented track's, hovered and pressed, and an unchecked check box's.
// They have no border.
func controlFaces(t *ui.Theme) (base, hover, pressed, check ui.Color) {
	ink := ui.Hex("#000000")
	if t.Dark {
		ink = ui.Hex("#ffffff")
	}
	return ink.Alpha(.075), ink.Alpha(.11), ink.Alpha(.16), ink.Alpha(.1)
}

// segmentThumb is the chosen segment as AppKit's: filled with the accent.
func segmentThumb(t *ui.Theme) (fill, text ui.Color) { return t.Accent, t.AccentText }

// navLook styles a sidebar item as Finder's: every icon in the accent, the
// chosen item on a gray fill.
func navLook(t *ui.Theme, chosen bool) (icon, label, fill ui.Color, pill bool) {
	if chosen {
		return t.Accent, t.Text, t.Text.Alpha(.08), false
	}
	return t.Accent, ui.Color{}, ui.Color{}, false
}
