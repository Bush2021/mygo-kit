// Package desk is what the apps do with the desktop around their windows:
// the theme they show, the main window and the tray icon. DESIGN.md says
// how these behave.
package desk

import "github.com/egoist/mygo"

// The themes a setting names.
const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// ShowTheme shows the theme name names, and the system's for any other.
func ShowTheme(name string) {
	switch name {
	case ThemeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case ThemeDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// Main is the app's main window, which it opens when it is asked for and
// there is none. Its methods belong to the main thread.
type Main struct {
	open   func() *mygo.Window
	closed func()
	win    *mygo.Window
}

// NewMain returns a Main whose window open makes. closed, when not nil,
// runs after the window has closed. A click on the Dock icon (macOS) shows
// the window when none is visible.
func NewMain(open func() *mygo.Window, closed func()) *Main {
	m := &Main{open: open, closed: closed}
	mygo.App.OnActivate(func(visible bool) {
		if !visible {
			m.Show()
		}
	})
	return m
}

// Show brings the window forward, restored if it was minimized, and opens
// it if it is closed.
func (m *Main) Show() {
	if m.win != nil {
		if m.win.IsMinimized() {
			m.win.Restore()
		}
		m.win.Show()
		m.win.Focus()
		return
	}
	m.win = m.open()
	m.win.OnClosed(func() {
		m.win = nil
		if m.closed != nil {
			m.closed()
		}
	})
}

// Toggle closes the window when the user can see it, and otherwise shows
// it: a click on the tray icon means "away" only for a window in sight.
// Whether it is the active window tells nothing there, as the click made
// the taskbar active.
func (m *Main) Toggle() {
	if m.win != nil && m.win.IsVisible() && !m.win.IsMinimized() && inSight(m.win.NativeHandle()) {
		m.win.Close()
		return
	}
	m.Show()
}

// Hidden is the argument of a launch that must not show the window, as an
// app restarting itself into the tray.
const Hidden = "--hidden"

// WantsWindow tells whether a second launch, with args, asks for the main
// window: not the login entry run again, nor a restart into the tray.
func WantsWindow(args []string) bool {
	for _, a := range args {
		if a == Hidden || a == "--mygo-opened-at-login" {
			return false
		}
	}
	return true
}

// Window is the window while it is open, and otherwise nil.
func (m *Main) Window() *mygo.Window { return m.win }

// Tray adds the app's icon to the notification area. A left click calls
// show, a Main's Toggle for an app with a main window, or opens the menu
// too when show is nil, for an app with no main
// window; a right click opens o's menu, or the one given later with
// SetMenu. The app runs on when its windows close, and the icon goes when
// it quits.
func Tray(o mygo.TrayOptions, show func()) (*mygo.Tray, error) {
	tray, err := mygo.NewTray(o)
	if err != nil {
		return nil, err
	}
	if show == nil {
		show = tray.PopUpMenu
	}
	tray.OnClick(show)
	// A listener keeps the app running when its last window closes.
	mygo.App.OnWindowAllClosed(func() {})
	// Windows keeps showing the icon of a program that has exited until the
	// pointer passes over it.
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
	return tray, nil
}
