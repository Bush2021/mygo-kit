package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Surface styles a raised box: a fill one step above the window and a
// faint ring, darker in the light and lighter in the dark, no shadow.
var Surface = s.Of(s.Radius(PanelRadius), s.Background(s.Palette.Surface), s.Shadow(ring))

var ring = s.BoxShadow{Spread: 1, Color: s.LightDark(s.RGBA(0, 0, 0, .06), s.RGBA(255, 255, 255, .07))}

// Card is a surface that holds anything.
func Card(body func()) ui.Element {
	return ui.Column().Style(Surface, s.Padding(16), s.Gap(8), Flow).Children(body)
}

// Panel holds rows as one surface, with a hairline between them.
func Panel(rows func()) ui.Element {
	return ui.Column().Style(Surface, Flow).Dividers(s.Rule{Width: 1, Color: s.Palette.Border}).Children(rows)
}

// SettingRow is a label, with a sentence below it when detail is not empty,
// and a control at its end.
func SettingRow(label, detail string, control func()) ui.Element {
	return ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center), s.MinHeight(RowMinHeight), RowMotion).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(label)
			if detail != "" {
				Muted(detail)
			}
		})
		control()
	})
}
