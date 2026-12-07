package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icon makes an icon of the shapes of a 24-unit Lucide icon.
func Icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	iconNext     = Icon(`<path d="m9 18 6-6-6-6"/>`)
	iconDropDown = Icon(`<path d="m6 9 6 6 6-6"/>`)
	// iconTick is a check box's tick, in the box's 16 units.
	iconTick = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2"><path d="M3.52 8.32 6.72 11.36 12.48 4.96"/></svg>`))
)

// IconButton is a button that shows only glyph, with no face until the
// pointer is over it. label names it to assistive technology and to tests,
// and shows as its tooltip unless tip says more. key names it to
// automation.
func IconButton(key string, glyph *ui.SVG, label, tip string) ui.Element {
	if tip == "" {
		tip = label
	}
	return ui.Button("").Key(key).Label(label).Tooltip(tip).Style(iconButton).Children(func() { ui.Icon(glyph) })
}

var iconButton = s.Of(s.Padding(7), s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(s.Transparent),
	s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfaceHover)))

// Segmented is ui.Segmented with a thumb that slides to the segment chosen.
// id tells its thumb from the other controls' in the window, and names it
// to automation.
func Segmented(id string, selected *ui.Signal[int], labels ...string) ui.Element {
	radius := ui.Untrack(func() float32 { return ui.Current().Theme().Radius })
	inner := max(radius-2, 0)
	thumb, ink := segmentThumb()
	track, border := s.Palette.SurfaceHover, s.Palette.Border
	if systemControls {
		track, _, _, _ = controlFaces()
		border = s.Transparent
	}
	parts := ui.SegmentedBase(selected)
	return parts.Group.Key(id).Style(s.Align(s.Stretch), s.Padding(2), s.Gap(2), s.Radius(radius), s.Background(track),
		s.BorderWidth(1), s.BorderColor(border)).Children(func() {
		for i, label := range labels {
			chosen := func() bool { return selected.Get() == i }
			parts.Segment().Label(label).Style(s.Padding(4, 12), s.Radius(inner), s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Checked(s.Background(s.Transparent))).Children(func() {
				// Absolute elements paint above the flow, so only another one
				// can show above the thumb. The label in the flow keeps the
				// segment's size.
				ui.Text(label).AccessHidden(chosen).Style(s.SingleLine(true), s.Opacity(func() float64 {
					if chosen() {
						return 0
					}
					return 1
				}))
				ui.Show(chosen, func() {
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Radius(inner), s.Background(thumb),
						s.Shadow(thumbShadow), ui.Animate(&ui.Transition{Animation: slide, Position: true, Size: true, Match: segThumb{id}}))
					ui.Text(label).Style(s.SingleLine(true), s.TextColor(ink), s.Attach(s.AnchorCenter, s.AnchorCenter))
				})
			})
		}
	})
}

var thumbShadow = s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, .12)}

// SearchField is ui.SearchField shaped as the system's: a capsule on macOS.
func SearchField(query *ui.Signal[string]) *ui.TextInputElement {
	f := ui.SearchField(query)
	if searchRadius > 0 {
		f.Style(s.Radius(searchRadius))
	}
	return f
}

// Button is ui.Button with the system's face: on macOS a gray fill and no
// border, as AppKit's push buttons. Primary buttons are MyGo's on every
// system.
func Button[V ui.StringValue](label V) ui.Element {
	b := ui.Button(label)
	if systemControls {
		b.Style(pushFace())
	}
	return b
}

// pushFace is AppKit's push button face.
func pushFace() s.Attr {
	base, hover, pressed, _ := controlFaces()
	return s.Of(s.BorderColor(s.Transparent), s.Background(base), s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed)))
}

// Select is ui.Select as the system draws it: on macOS a pop-up button,
// whose options show in a menu of the system's. changed, unless nil, runs
// as the user chooses another option.
func Select(selected *ui.Signal[string], options []string, changed func()) ui.Element {
	if !systemControls {
		sel := ui.Select(selected, options)
		if changed != nil {
			sel.OnChange(changed)
		}
		return sel
	}
	return ui.Button(selected).Style(pushFace(), s.Gap(6)).Children(func() {
		ui.Icon(iconDropDown).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
	}).Menu(func(m *ui.Menu) {
		now := selected.Peek()
		for _, o := range options {
			m.Item(o).Checked(o == now).OnClick(func() {
				if o == selected.Peek() {
					return
				}
				selected.Set(o)
				if changed != nil {
					changed()
				}
			})
		}
	})
}

// Popover is ui.Popover, its panel the system's: Liquid Glass on macOS.
func Popover(anchor ui.Element, open *ui.Signal[bool], fn func(panel ui.Element), place ...ui.Placement) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		popoverLook(panel)
		fn(panel)
	}, place...)
}

// Checkbox is ui.Checkbox drawn as the system's: on macOS a gray box with no
// border until checked.
func Checkbox(checked *ui.Signal[bool], label string) ui.Element {
	if !systemControls {
		return ui.Checkbox(checked, label)
	}
	return checkFace(ui.CheckboxBase(checked), func() ui.CheckState {
		if checked.Get() {
			return ui.CheckOn
		}
		return ui.CheckOff
	}, label)
}

// CheckboxState is ui.CheckboxState drawn as Checkbox.
func CheckboxState(state *ui.Signal[ui.CheckState], label string) ui.Element {
	if !systemControls {
		return ui.CheckboxState(state, label)
	}
	return checkFace(ui.CheckboxStateBase(state), state.Get, label)
}

// checkFace draws a check box's row: its box, filled with the accent when
// state is not CheckOff, and the label.
func checkFace(row ui.Element, state func() ui.CheckState, label string) ui.Element {
	_, _, _, empty := controlFaces()
	row.Style(s.Gap(8), s.Align(s.Center)).FocusRing(false).DrawOver(func(p *ui.Painter, r ui.Rect) {
		if row.FocusVisible() {
			p.FocusRing(ui.Rect{X: r.X, Y: r.Y + (r.H-16)/2, W: 16, H: 16}, 4)
		}
	})
	return row.Children(func() {
		ui.Box().Style(s.Width(16), s.Height(16), s.Radius(4), s.NoShrink(true), s.TextColor(s.Palette.AccentText), s.Background(func() s.Color {
			if state() != ui.CheckOff {
				return s.Palette.Accent
			}
			return empty
		})).Children(func() {
			ui.Show(func() bool { return state() == ui.CheckOn }, func() {
				ui.Icon(iconTick).Style(s.Width(16), s.Height(16))
			})
			ui.Show(func() bool { return state() == ui.CheckMixed }, func() {
				ui.Box().Style(s.Width(8), s.Height(2), s.Radius(1), s.Background(s.Palette.AccentText), s.Attach(s.AnchorCenter, s.AnchorCenter))
			})
		})
		if label != "" {
			ui.Text(label)
		}
	})
}
