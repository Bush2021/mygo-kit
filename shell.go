package kit

import "github.com/egoist/mygo/ui"

// Shell lays out a main window: the sidebar and beside it the page, both
// on the window's material (on macOS the sidebar floats as a pane of glass
// and the page is opaque), below the band of the system's window buttons,
// which moves the window. The app's name and the page's title share a line.
func Shell(c *ui.Context, sidebar, page func()) {
	bar := c.TitleBar()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		// The header's padding and the title's taller row put both on the
		// same line.
		top := Top(c) + 2
		if bar.Left > 0 {
			// macOS' window buttons are over the sidebar.
			top = bar.Bottom + 8 - sidebarInset
		}
		sidebarPane(ui.Column(c).Width(SidebarWidth).Shrink(0).Padding(top, 8, 16-sidebarInset).Gap(8)).DragWindow().Children(sidebar)
		ui.Column(c).Grow(1).MinWidth(0).ClipY().Children(func() {
			page()
			// Above the page's first row, which drags the window itself where
			// it sits beside the window buttons (macOS).
			ui.Box(c).Absolute().Top(0).Left(0).Right(bar.Right).Height(band(c)).DragWindow()
		})
	})
	// Last, as SetTheme sets the root's color again. On macOS the window
	// keeps its color, and only the sidebar's glass shows the material.
	if c.Vibrancy() && !glassSidebar {
		c.Root().Background(ui.Transparent)
	}
}

// SidebarHeader names the app at the top of the sidebar, and moves the
// window. macOS apps leave their name to the menu bar: there it is none.
func SidebarHeader(c *ui.Context, name, detail string) ui.Element {
	if !showAppName {
		return ui.Element{}
	}
	t := c.Theme()
	return ui.Column(c).Padding(4, 12, 8).Gap(2).DragWindow().Children(func() {
		ui.Text(c, name).FontSize(18).FontWeight(600)
		if detail != "" {
			ui.Text(c, detail).Font("monospace").FontSize(11).TextColor(t.TextMuted).SingleLine()
		}
	})
}

// NavItem is an item of a ui.Sidebar, styled as the system's (navLook):
// MyGo would fill the chosen one with the accent while the list has the
// focus. extra adds to the item's end, as a badge.
func NavItem(c *ui.Context, id string, icon *ui.SVG, label string, chosen bool, extra func()) ui.Element {
	t := c.Theme()
	glyph, text, fill, pill := navLook(t, chosen)
	item := *t
	item.Accent, item.InactiveAccent = glyph, glyph
	if chosen {
		item.AccentText = text
	}
	c.SetTheme(&item)
	row := ui.SidebarItem(c, id, icon, label)
	c.SetTheme(t)
	if navRowPad > 0 {
		row.Padding(navRowPad, 8)
	}
	if chosen {
		row.Background(fill).TextColor(text)
	}
	return row.Children(func() {
		if pill {
			ui.Box(c).Absolute().Left(0).Top(8).Bottom(8).Width(3).Radius(2).Background(t.Accent).
				Transition(ui.ElementTransition{Animation: &slide, Match: navPill{}})
		}
		if extra != nil {
			extra()
		}
	})
}

// Top is the room above a page's first row: the band of the window
// buttons, or on macOS, where the buttons are on the sidebar, what centers
// a title's row on them.
func Top(c *ui.Context) float32 {
	bar := c.TitleBar()
	if bar.Left > 0 {
		// The traffic lights are 14 points tall, a title's row 40.
		return max(bar.Bottom-7-20, 4)
	}
	return max(bar.Height, 8) + 4
}

// band is the height of the band of the window buttons over the page,
// which moves the window.
func band(c *ui.Context) float32 {
	return min(c.TitleBar().Height, Top(c))
}

// Page is a page that scrolls, its content one column as wide as the
// window. Pages that hold a table or an editor lay out their own, with a
// header row padded Top(c), PageSide.
func Page(c *ui.Context, body func()) ui.Element {
	return pageScroll(c).Children(func() {
		ui.Column(c).Gap(12).FillWidth().Children(body)
	})
}

// NarrowPage is a Page whose content grows no wider than ContentWidth, in
// the middle of a wider window, for pages of settings, whose rows read
// badly when far apart.
func NarrowPage(c *ui.Context, body func()) ui.Element {
	return pageScroll(c).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(12).FillWidth().MaxWidth(ContentWidth).Children(body)
	})
}

// pageScroll starts below the band: content scrolled under the window
// buttons would cover them, and a click on it would move the window.
func pageScroll(c *ui.Context) ui.Element {
	b := band(c)
	return ui.Scroll(c).Grow(1).MarginTop(b).Padding(Top(c)-b, PageSide, PageSide)
}
