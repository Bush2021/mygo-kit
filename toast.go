package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tooltips and toasts float in the theme's colors, light in the light, as
// the system's flyouts do, rather than turned over as MyGo's.
var (
	flyout       = s.LightDark(s.Hex("#f9f9f9"), s.Hex("#2c2c2c"))
	flyoutStroke = s.LightDark(s.Hex("#000000").Alpha(.06), s.Hex("#000000").Alpha(.2))
	flyoutShadow = s.Shadow(s.BoxShadow{Y: 8, Blur: 16, Color: s.RGBA(0, 0, 0, .14)})
)

// floatLook styles the window's tooltips and toasts. The viewport spans
// the window's width to center them and lets the pointer through to the
// page beside them.
func floatLook(c *ui.Context) {
	c.SetTooltipStyle(s.Of(s.BorderWidth(1), s.BorderColor(flyoutStroke)))
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(16), s.Align(s.Center), s.Gap(8)).PassThrough(true)
	}, toast)
}

// toast is a card at the window's foot: what happened, an error's title
// in Danger, and its action. It takes the pointer, so that resting on it
// holds it (the viewport's hover).
func toast(t ui.ToastParts) {
	t.Root.OnHover(func(bool) {}).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(8, 8, 8, 14), s.Radius(8), s.MaxWidth(480),
		s.Background(flyout), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(flyoutStroke), flyoutShadow)
	toastLook(t.Root)
	ui.Column().Style(s.Grow(1), s.Gap(2), s.Padding(4, 0)).Children(func() {
		title := ui.Text(t.Title).Style(s.FontWeight(s.Medium))
		if t.Type == "error" {
			title.Style(s.TextColor(s.Palette.Danger))
		}
		if t.Description != "" {
			Muted(t.Description)
		}
	})
	if t.Action != "" {
		base, hover, pressed, _ := controlFaces()
		t.ActionButton().Style(s.Padding(4, 12), s.Radius(6), s.NoShrink(true), s.Background(base), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed))).Children(func() { ui.Text(t.Action) })
	}
}
