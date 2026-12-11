package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Muted is secondary text: details, captions, values beside a label.
func Muted[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
}

// Heading names the panel below it.
func Heading[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontWeight(600), s.Margin(12, 0, 0), Flow)
}

// Figure shows a number that changes in place with digits of one width, so
// that it holds its width. Text with a font feature leaves MyGo's fast
// path for ASCII, so the kit does not turn it on for all text.
func Figure(e ui.Element) ui.Element { return e.Style(s.FontFeatures("tnum")) }

// Link is ui.Link, lighter on a dark surface, where Windows' accent is too
// deep for text.
func Link[V ui.StringValue](label V, url string) ui.Element {
	c := ui.Current()
	return ui.Link(label, url).Style(s.TextColor(func() s.Color {
		if t := c.Theme(); t.Dark {
			return t.Accent.Mix(s.Hex("#ffffff"), .45)
		}
		return s.Palette.Accent
	}))
}

// Back leads from a page to the one it opened from.
type Back struct {
	// Parent is the title of the page it leads to.
	Parent string
	// Label names the link to assistive technology, as "Back".
	Label string
	Go    func()
}

// PageTitle heads a page: in the same place on every page, as tall as a
// row of buttons beside it, after the page it opened from when back is
// not nil, as Windows' Settings show where a page is. Escape and Alt+Left
// then lead back too; a dialog or menu that is open takes Escape first.
func PageTitle[V ui.StringValue](title V, back *Back) ui.Element {
	if back != nil {
		ui.Shortcut(0, ui.KeyEscape, back.Go)
		ui.Shortcut(ui.Alt, ui.KeyLeft, back.Go)
	}
	return ui.Row().Key("page-title").Style(s.MinHeight(40), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).DragWindow().Children(func() {
		if back != nil {
			ui.Text(back.Parent).Key("parent").Label(back.Label).OnClick(back.Go).Style(s.FontSize(TitleSize), s.FontWeight(600),
				s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Cursor(s.CursorPointer), s.Hover(s.TextColor(s.Palette.Text)), Tint)
			ui.Icon(iconNext).Style(s.TextColor(s.Palette.TextMuted))
		}
		ui.Text(title).Style(s.FontSize(TitleSize), s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
	})
}

// Title is the PageTitle of a page that opened from none.
func Title[V ui.StringValue](title V) ui.Element { return PageTitle(title, nil) }
