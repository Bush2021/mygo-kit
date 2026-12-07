package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Empty stands where a page or a list has nothing to show: an icon, a
// title saying what is missing, a sentence on what brings it when detail
// is not empty, and the actions that do, the first a ui.PrimaryButton.
func Empty(icon *ui.SVG, title, detail string, actions func()) ui.Element {
	return ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Padding(48, PageSide), s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Icon(icon).Style(s.Width(32), s.Height(32), s.TextColor(s.Palette.TextMuted), s.Margin(0, 0, 4))
		ui.Text(title).Style(s.FontWeight(600), s.TextAlign(s.Center))
		if detail != "" {
			Muted(detail).Style(s.TextAlign(s.Center), s.MaxWidth(360))
		}
		if actions != nil {
			ui.Row().Style(s.Gap(8), s.Margin(8, 0, 0)).Children(actions)
		}
	})
}
