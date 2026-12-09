// Package kit is how the MyGo apps of one author look and move: the
// theme, the window's frame, the surfaces pages are made of and the
// controls drawn differently from MyGo's. DESIGN.md says when to use which.
package kit

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Sizes, in DIPs.
const (
	SidebarWidth = 220
	// PageSide is the room beside a page's content.
	PageSide = 32
	// PanelRadius rounds cards and panels; controls inside them take the
	// theme's smaller one.
	PanelRadius = 12
	// TitleSize is the size of a page's title.
	TitleSize = 20
	// RowMinHeight is a setting row's height with a one-line label.
	RowMinHeight = 56
	// ContentWidth is the widest a NarrowPage's content grows, so that a
	// row's label and its control stay within one glance.
	ContentWidth = 1120
)

// Window gives a main window its frame: no title bar, the system's window
// buttons over the page, and the system's material behind it: Mica on
// Windows, Liquid Glass under the sidebar on macOS.
func Window(o mygo.WindowOptions) mygo.WindowOptions {
	o.TitleBarStyle = titleBarStyle
	o.Vibrancy = windowMaterial
	return o
}

// Apply gives the window the system's look (systemLook) in the desktop's
// accent, light or dark as the system is, and follows the desktop's
// settings as they change. Call it first in the view.
func Apply() {
	c := ui.Current()
	ui.Watch(c.Preferences, func(p, _ ui.Preferences) {
		c.SetThemes(look(ui.LightTheme(), p), look(ui.DarkTheme(), p))
	})
	floatLook(c)
}

func look(t *ui.Theme, p ui.Preferences) *ui.Theme {
	t = t.WithPreferences(p)
	systemLook(t)
	t.Inverse, t.InverseText = flyout, t.Text
	applyAccent(t)
	if keepsAccent {
		t.InactiveAccent = t.Accent
	}
	t.Font = uiFont
	return t
}
