package kit

import "github.com/egoist/mygo/ui"

// Icon makes an icon of the shapes of a 24-unit Lucide icon.
func Icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var iconNext = Icon(`<path d="m9 18 6-6-6-6"/>`)

// IconButton is a button that shows only glyph, with no face until the
// pointer is over it. label names it to assistive technology and to tests,
// and shows as its tooltip unless tip says more.
func IconButton(c *ui.Context, key string, glyph *ui.SVG, label, tip string) ui.Element {
	if tip == "" {
		tip = label
	}
	b := ui.Button(c.Key(key), "").Label(label).Tooltip(tip).Padding(7).Background(ui.Transparent).Border(1, ui.Transparent)
	if b.Hovered() {
		b.Background(c.Theme().SurfaceHover)
	}
	return b.Children(func() { ui.Icon(c, glyph) })
}

// Segmented is ui.Segmented with a thumb that slides to the segment chosen.
// id tells it from the other controls in the window.
func Segmented(c *ui.Context, id string, selected *int, labels ...string) ui.Element {
	t := c.Theme()
	radius := max(t.Radius-2, 0)
	thumb, ink := segmentThumb(t)
	track, border := t.SurfaceHover, t.Border
	if systemControls {
		track, _, _, _ = controlFaces(t)
		border = ui.Transparent
	}
	parts := ui.SegmentedBase(c.Key(id), selected, len(labels))
	return parts.Track.AlignItems(ui.Stretch).Padding(2).Gap(2).Radius(t.Radius).Background(track).Border(1, border).Children(func() {
		for i, label := range labels {
			s := parts.Segment(i).Padding(4, 12).Radius(radius)
			if i != *selected && s.Hovered() {
				s.Background(t.SurfaceHover)
			}
			s.Children(func() {
				text := ui.Text(c, label).SingleLine()
				if i != *selected {
					return
				}
				// Absolute elements paint above the flow, so only another one
				// can show above the thumb. The label in the flow keeps the
				// segment's size.
				text.Opacity(0).AccessHidden(true)
				ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Radius(radius).Background(thumb).
					Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .12)).
					Transition(ui.ElementTransition{Animation: &slide, Match: segThumb{id}})
				ui.Text(c, label).SingleLine().TextColor(ink).Attach(ui.AnchorCenter, ui.AnchorCenter)
			})
		}
	})
}

// SearchField is ui.SearchField shaped as the system's: a capsule on macOS.
func SearchField(c *ui.Context, query *string) ui.Element {
	f := ui.SearchField(c, query)
	if searchRadius > 0 {
		f.Radius(searchRadius)
	}
	return f
}

// Button is ui.Button with the system's face: on macOS a gray fill and no
// border, as AppKit's push buttons. Primary buttons are MyGo's on every
// system.
func Button(c *ui.Context, label string) ui.Element {
	b := ui.Button(c, label)
	if !systemControls {
		return b
	}
	pushFace(c, b)
	return b
}

// pushFace gives a button AppKit's push button face.
func pushFace(c *ui.Context, b ui.Element) {
	base, hover, pressed, _ := controlFaces(c.Theme())
	b.Border(1, ui.Transparent)
	switch {
	case b.Pressed():
		b.Background(pressed)
	case b.Hovered():
		b.Background(hover)
	default:
		b.Background(base)
	}
}

// Select is ui.Select as the system draws it: on macOS a pop-up button,
// whose options show in a menu of the system's. changed, unless nil, runs
// as another option is chosen.
func Select(c *ui.Context, selected *string, options []string, changed func()) ui.Element {
	if !systemControls {
		s := ui.Select(c, selected, options)
		if s.Changed() && changed != nil {
			changed()
		}
		return s
	}
	b := ui.MenuButton(c, *selected, func(m *ui.Menu) {
		for _, o := range options {
			if m.Item(o).Checked(*selected == o).Chosen() && *selected != o {
				*selected = o
				if changed != nil {
					changed()
				}
			}
		}
	})
	pushFace(c, b)
	return b
}

// Popover is ui.Popover, its panel the system's: Liquid Glass on macOS.
func Popover(c *ui.Context, anchor ui.Element, open *bool, fn func()) ui.Element {
	p := ui.Popover(c, anchor, open, fn)
	popoverLook(p)
	return p
}

// Checkbox is ui.Checkbox drawn as the system's: on macOS a gray box with no
// border until checked.
func Checkbox(c *ui.Context, checked *bool, label string) ui.Element {
	if !systemControls {
		return ui.Checkbox(c, checked, label)
	}
	state := ui.CheckOff
	if *checked {
		state = ui.CheckOn
	}
	return checkFace(c, ui.CheckboxBase(c, checked), state, label)
}

// CheckboxState is ui.CheckboxState drawn as Checkbox.
func CheckboxState(c *ui.Context, state *ui.CheckState, label string) ui.Element {
	if !systemControls {
		return ui.CheckboxState(c, state, label)
	}
	return checkFace(c, ui.CheckboxStateBase(c, state), *state, label)
}

func checkFace(c *ui.Context, row ui.Element, state ui.CheckState, label string) ui.Element {
	t := c.Theme()
	_, _, _, fill := controlFaces(t)
	if state != ui.CheckOff {
		fill = t.Accent
	}
	focus := row.FocusVisible()
	return row.Gap(8).AlignItems(ui.Center).FocusRing(false).Children(func() {
		ui.Box(c).Size(16, 16).Radius(4).Shrink(0).Background(fill).DrawOver(func(p *ui.Painter, r ui.Rect) {
			switch state {
			case ui.CheckOn:
				var tick ui.Path
				tick.MoveTo(r.X+r.W*.22, r.Y+r.H*.52).LineTo(r.X+r.W*.42, r.Y+r.H*.71).LineTo(r.X+r.W*.78, r.Y+r.H*.31)
				p.StrokePath(&tick, 2, t.AccentText)
			case ui.CheckMixed:
				p.Fill(ui.Rect{X: r.X + r.W*.25, Y: r.Y + r.H/2 - 1, W: r.W * .5, H: 2}, t.AccentText, 1)
			}
			if focus {
				p.FocusRing(r, [4]float32{4, 4, 4, 4})
			}
		})
		if label != "" {
			ui.Text(c, label)
		}
	})
}
