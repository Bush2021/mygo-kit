package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Suggestion is a row a SuggestField offers.
type Suggestion struct {
	// Text says what the row is, and Detail, muted beside it, which one, as
	// the address of a person.
	Text, Detail string
	// Query is what the field holds once the row is chosen. No two rows
	// have the same.
	Query string
}

// SuggestField is SearchField with suggestions below it, which the ones
// suggestions returns follow while the user types; none hides them. The
// first is highlighted, for Enter, so it should be the search as typed.
// chosen runs after the user chose one. Escape closes the suggestions,
// then clears the field. clear names the button that clears it.
func SuggestField(query *ui.Signal[string], clear string, suggestions func() []Suggestion, chosen func()) *ui.TextInputElement {
	box := ui.ComboboxBase(query)
	f := box.Input.Search().AutoComplete(ui.AutoCompleteList)
	radius := float32(6)
	if searchRadius > 0 {
		radius = searchRadius
	}
	f.Style(s.Padding(6, 26, 6, 28), s.MinHeight(28), s.MinWidth(80), s.Radius(radius), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorText),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)), s.Focused(s.BorderColor(s.Palette.Accent)))
	empty := func() { f.ReplaceText(0, len([]rune(query.Peek())), "") }
	f.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || query.Peek() == "" {
			return false
		}
		empty()
		return true
	})
	f.Children(func() {
		mark := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Align(s.Center))
		ui.Row().Style(mark, s.Left(8), s.TextColor(s.Palette.TextMuted)).Children(func() {
			ui.Box().Style(s.Width(14), s.Height(14)).Draw(func(p *ui.Painter, r ui.Rect) {
				var glass ui.Path
				glass.Circle(r.X+6, r.Y+6, 4.25)
				glass.MoveTo(r.X+9.25, r.Y+9.25).LineTo(r.X+12.5, r.Y+12.5)
				p.StrokePath(&glass, 1.5, s.Palette.TextMuted)
			})
		})
		ui.Show(func() bool { return query.Get() != "" }, func() {
			ui.Row().Style(mark, s.Right(6)).Children(func() {
				ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.Background(s.Palette.TextMuted.Alpha(.5)), s.Cursor(s.CursorDefault),
					s.Hover(s.Background(s.Palette.TextMuted.Alpha(.7)))).Role(ui.RoleButton).Label(clear).OnClick(empty).Draw(func(p *ui.Painter, r ui.Rect) {
					var x ui.Path
					x.MoveTo(r.X+4.8, r.Y+4.8).LineTo(r.X+11.2, r.Y+11.2).MoveTo(r.X+11.2, r.Y+4.8).LineTo(r.X+4.8, r.Y+11.2)
					p.StrokePath(&x, 1.5, s.Palette.Background)
				})
			})
		})
	})
	box.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(4), s.Radius(8), s.MaxWidth(420), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, .16)}))
		popoverLook(panel)
		rows := func() []Suggestion {
			if !box.Filtering() {
				return nil
			}
			return suggestions()
		}
		ui.For(rows, func(g Suggestion) string { return g.Query }, func(g Suggestion) {
			box.Item(g.Query).Label(g.Text+" "+g.Detail).OnClick(chosen).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 8),
				s.MinHeight(28), s.Radius(5), s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).Children(func() {
				ui.Text(g.Text).Style(s.SingleLine(true), s.MinWidth(0))
				if g.Detail != "" {
					ui.Text(g.Detail).Style(s.SingleLine(true), s.MinWidth(0), s.Opacity(.7))
				}
			})
		})
	})
	return f
}
