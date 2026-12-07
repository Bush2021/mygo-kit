package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shell lays out a main window: the sidebar and beside it the page, both
// on the window's material (on macOS the sidebar floats as a pane of glass
// and the page is opaque), below the band of the system's window buttons,
// which moves the window. The app's name and the page's title share a line.
func Shell(sidebar, page func()) {
	c := ui.Current()
	bar := c.TitleBar()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		sidebarPane(ui.Column().Style(s.Width(SidebarWidth), s.NoShrink(true), s.Gap(8), s.Padding(func() s.Edges {
			// The header's padding and the title's taller row put both on
			// the same line.
			top := Top() + 2
			if b := bar.Get(); b.Left > 0 {
				// macOS' window buttons are over the sidebar.
				top = b.Bottom + 8 - sidebarInset
			}
			return s.Pad(top, 8, 16-sidebarInset)
		}))).DragWindow().Children(sidebar)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.ClipY)).Children(func() {
			page()
			// Above the page's first row, which drags the window itself where
			// it sits beside the window buttons (macOS).
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(func() float32 { return bar.Get().Right }), s.Height(band)).DragWindow()
		})
	})
	// On macOS the window keeps its color, and only the sidebar's glass
	// shows the material.
	if !glassSidebar {
		vibrant := c.Vibrancy()
		c.Root().Style(s.Dynamic(func() s.Attr {
			if vibrant.Get() {
				return s.Background(s.Transparent)
			}
			return s.Attr{}
		}))
	}
}

// SidebarHeader names the app at the top of the sidebar, and moves the
// window. macOS apps leave their name to the menu bar: there it is none.
func SidebarHeader(name, detail string) ui.Element {
	if !showAppName {
		return ui.Element{}
	}
	return ui.Column().Style(s.Padding(4, 12, 8), s.Gap(2)).DragWindow().Children(func() {
		ui.Text(name).Style(s.FontSize(18), s.FontWeight(600))
		if detail != "" {
			ui.Text(detail).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})
}

// NavItem is an item of a ui.Sidebar choosing into selected, styled as the
// system's (navLook): MyGo would fill the chosen one with the accent while
// the list has the focus. extra adds to the item's end, as a badge.
func NavItem(selected *ui.Signal[string], id string, icon *ui.SVG, label string, extra func()) ui.Element {
	c := ui.Current()
	chosen := func() bool { return selected.Get() == id }
	// The item draws its icon in the accent: a theme of its own gives it
	// the color navLook wants.
	return ui.Themed(func() *ui.Theme {
		t := *c.Theme()
		glyph := navGlyph(&t, chosen())
		t.Accent, t.InactiveAccent, t.AccentText = glyph, glyph, glyph
		return &t
	}).Style(s.Background(s.Transparent)).Children(func() {
		ui.SidebarItem(id, icon, label).Key(id).Style(navItem).Children(func() {
			if showsPill {
				ui.Show(chosen, func() {
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(8), s.Bottom(8), s.Width(3), s.Radius(2), s.Background(s.Palette.Accent),
						ui.Animate(&ui.Transition{Animation: slide, Position: true, Size: true, Match: navPill{}}))
				})
			}
			if extra != nil {
				extra()
			}
		})
	})
}

// Top is the room above a page's first row: the band of the window
// buttons, or on macOS, where the buttons are on the sidebar, what centers
// a title's row on them. It follows the window buttons when read in a
// binding, as TopPadding does.
func Top() float32 {
	bar := ui.Current().TitleBar().Get()
	if bar.Left > 0 {
		// The traffic lights are 14 points tall, a title's row 40.
		return max(bar.Bottom-7-20, 4)
	}
	return max(bar.Height, 8) + 4
}

// TopPadding pads a page's header row: Top above it, and the other sides
// as given.
func TopPadding(right, bottom, left float32) s.Attr {
	return s.Padding(func() s.Edges { return s.Pad(Top(), right, bottom, left) })
}

// band is the height of the band of the window buttons over the page,
// which moves the window.
func band() float32 {
	return min(ui.Current().TitleBar().Get().Height, Top())
}

// Page is a page that scrolls, its content one column as wide as the
// window. Pages that hold a table or an editor lay out their own, with a
// header row padded TopPadding(PageSide, …, PageSide).
func Page(body func()) ui.Element {
	return pageScroll().Children(func() {
		ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(body)
	})
}

// NarrowPage is a Page whose content grows no wider than ContentWidth, in
// the middle of a wider window, for pages of settings, whose rows read
// badly when far apart.
func NarrowPage(body func()) ui.Element {
	return pageScroll().Style(s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(12), s.Width(s.Fill), s.MaxWidth(ContentWidth)).Children(body)
	})
}

// pageScroll starts below the band: content scrolled under the window
// buttons would cover them, and a click on it would move the window.
func pageScroll() ui.Element {
	return ui.ScrollView().Style(s.Grow(1), s.MarginTop(band), s.Padding(func() s.Edges {
		return s.Pad(Top()-band(), PageSide, PageSide)
	}))
}
