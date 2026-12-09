package kit

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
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
	// searchRadius makes search fields capsules, as AppKit's.
	searchRadius = 999
	// systemControls draws buttons and check boxes as AppKit's.
	systemControls = true
	showsPill      = false
)

// navItem styles a sidebar item as Finder's: rows 24 points tall, the
// chosen one on a gray fill.
var navItem = s.Of(s.Padding(4, 8), s.Checked(s.Background(s.Palette.Text.Alpha(.08)), s.TextColor(s.Palette.Text)))

// navGlyph is the color of a sidebar item's icon: every icon in the accent,
// as Finder's.
func navGlyph(t *ui.Theme, _ bool) s.Color { return t.Accent }

// popoverLook makes a popover's panel a pane of Liquid Glass, as AppKit's
// popovers on macOS 26 and later. The shader draws it, as the system's
// glass would show only the window behind the page.
func popoverLook(p ui.Element) {
	p.Material(glass.Glass{}).Style(s.Radius(16), s.BorderColor(s.Transparent))
}

// toastLook makes a toast a pane of Liquid Glass, as the popovers.
func toastLook(t ui.Element) { popoverLook(t) }

func sidebarPane(e ui.Element) ui.Element {
	return e.Style(s.Margin(sidebarInset), s.Radius(18)).Material(glass.Glass{Native: true})
}

// systemLook keeps MyGo's colors and sizes, which are AppKit's.
func systemLook(*ui.Theme) {}

// AppKit's fills, measured on macOS 27: a push button's and a segmented
// track's, hovered and pressed, and an unchecked check box's. They have no
// border.
var (
	faceBase    = ink(.075)
	faceHover   = ink(.11)
	facePressed = ink(.16)
	faceCheck   = ink(.1)
)

func ink(a float32) s.Color {
	return s.LightDark(s.Hex("#000000").Alpha(a), s.Hex("#ffffff").Alpha(a))
}

func controlFaces() (base, hover, pressed, check s.Color) {
	return faceBase, faceHover, facePressed, faceCheck
}

// segmentThumb is the chosen segment as AppKit's: filled with the accent.
func segmentThumb() (fill, text s.Color) { return s.Palette.Accent, s.Palette.AccentText }
