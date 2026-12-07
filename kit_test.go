package kit

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The pictures do not follow the desktop's accent.
func init() { lookupPalette = func() (palette, bool) { return palette{}, false } }

var (
	iconCircle = Icon(`<circle cx="12" cy="12" r="9"/>`)
	iconSquare = Icon(`<rect x="4" y="4" width="16" height="16" rx="2"/>`)
	iconReload = Icon(`<path d="M21 12a9 9 0 1 1-9-9"/>`)
)

// gallery shows every part of the kit on the page named page.
func gallery(page *ui.Signal[string], back func()) {
	choice, on := ui.NewSignal(0), ui.NewSignal(true)
	Apply()
	Shell(func() {
		SidebarHeader("Kit", "0.1.0")
		ui.Sidebar(page, func() {
			NavItem(page, "parts", iconCircle, "Parts", nil)
			NavItem(page, "empty", iconSquare, "Empty", func() { ui.Badge("2") })
		}).Style(s.Grow(1), s.Background(s.Transparent))
	}, func() {
		ui.DynamicOn(page.Get, func(name string) {
			switch name {
			case "empty":
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Row().Style(TopPadding(PageSide, 0, PageSide)).Children(func() { Title("Empty") })
					Empty(iconSquare, "No items yet", "Items you add show here.", func() {
						ui.PrimaryButton("Add")
						ui.Button("Import")
					})
				})
			default:
				Page(func() {
					PageTitle("Parts", &Back{Parent: "Gallery", Label: "Back", Go: back})
					Card(func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							Figure(ui.Text("184.0 KB/s").Style(s.FontSize(22), s.FontWeight(600), s.Grow(1)))
							IconButton("reload", iconReload, "Reload", "")
						})
						Muted("A detail")
					})
					Heading("Heading")
					Panel(func() {
						SettingRow("Switch", "A sentence below the label.", func() { ui.Switch(on, "") })
						SettingRow("Choice", "", func() { Segmented("choice", choice, "One", "Two", "Three") })
					})
				})
			}
		})
	})
}

func tester(t *testing.T, view func(), dark bool) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, 800, 560, ui.TesterOptions{Dark: dark})
	tt.SetTitleBar(ui.TitleBar{Height: 32, Right: 138, Bottom: 32})
	tt.Frame()
	tt.Advance(time.Second)
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("signals read once in a body: %v", u)
		}
	})
	return tt
}

// TestGallery draws each page of the gallery, light and dark, and compares
// it with its picture in testdata. KIT_UPDATE=1 draws the pictures again;
// KIT_SHOTS=<folder> saves the pages drawn there too.
func TestGallery(t *testing.T) {
	for _, name := range []string{"parts", "empty"} {
		for _, dark := range []bool{false, true} {
			page := ui.NewSignal(name)
			tt := tester(t, func() { gallery(page, func() {}) }, dark)
			shot := name + "-light.png"
			if dark {
				shot = name + "-dark.png"
			}
			got := tt.Image()
			if dir := os.Getenv("KIT_SHOTS"); dir != "" {
				save(t, filepath.Join(dir, shot), got)
			}
			golden := filepath.Join("testdata", shot)
			if os.Getenv("KIT_UPDATE") != "" {
				save(t, golden, got)
				continue
			}
			want, err := load(golden)
			if err != nil {
				t.Fatalf("%v: run with KIT_UPDATE=1 to draw it", err)
			}
			if n := differ(want, got); n > 0 {
				out := filepath.Join(t.TempDir(), shot)
				save(t, out, got)
				t.Errorf("%s: %d pixels differ from %s; the page is in %s", shot, n, golden, out)
			}
		}
	}
}

// TestBack leads back on Escape and Alt+Left, but not while a dialog
// takes Escape.
func TestBack(t *testing.T) {
	backs := 0
	page, open := ui.NewSignal("parts"), ui.NewSignal(false)
	tt := tester(t, func() {
		gallery(page, func() { backs++ })
		ui.Dialog(open, func(ui.Element) { ui.Text("Dialog") })
	}, false)
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Alt, ui.KeyLeft)
	if backs != 2 {
		t.Fatalf("%d of two keys led back", backs)
	}
	open.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || backs != 2 {
		t.Fatalf("Escape over a dialog: open %v, %d times back", open.Peek(), backs-2)
	}
}

// TestChoose moves between the sidebar's pages and a segmented control's
// segments.
func TestChoose(t *testing.T) {
	page := ui.NewSignal("parts")
	tt := tester(t, func() { gallery(page, func() {}) }, false)
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	if !tt.Checked("Two") {
		t.Fatal("Two is not chosen after a click")
	}
	tt.Click("Empty")
	if page.Peek() != "empty" {
		t.Fatalf("a click on Empty chose %q", page.Peek())
	}
	if _, ok := tt.Find("No items yet"); !ok {
		t.Fatal("the Empty page did not show")
	}
}

// TestPageScrollsBelowTheBand scrolls a long page and checks that none of
// it passes under the band of the window buttons, which moves the window.
func TestPageScrollsBelowTheBand(t *testing.T) {
	tt := tester(t, func() {
		Apply()
		Shell(func() {}, func() {
			Page(func() {
				Title("Long")
				ui.Box().Style(s.Height(2000), s.Width(s.Fill), s.Background(s.Palette.Accent))
			})
		})
	}, false)
	before := tt.Image()
	top, _ := tt.Find("Long")
	tt.Scroll(ui.Point{X: 400, Y: 300}, 0, 400)
	if r, _ := tt.Find("Long"); r.Y >= top.Y {
		t.Fatalf("the page did not scroll: its title at %v, then %v", top.Y, r.Y)
	}
	after := tt.Image()
	if dir := os.Getenv("KIT_SHOTS"); dir != "" {
		save(t, filepath.Join(dir, "scrolled.png"), after)
	}
	band := image.Rect(int(SidebarWidth), 0, 800-138, 32)
	if n := differ(before.SubImage(band), after.SubImage(band)); n > 0 {
		t.Fatalf("%d pixels of the page show under the band", n)
	}
}

// differ counts the pixels of a and b more than a little apart.
func differ(a, b image.Image) int {
	if a.Bounds() != b.Bounds() {
		return a.Bounds().Dx() * a.Bounds().Dy()
	}
	n := 0
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			r1, g1, b1, a1 := a.At(x, y).RGBA()
			r2, g2, b2, a2 := b.At(x, y).RGBA()
			for _, d := range [][2]uint32{{r1, r2}, {g1, g2}, {b1, b2}, {a1, a2}} {
				if max(d[0], d[1])-min(d[0], d[1]) > 3<<8 {
					n++
					break
				}
			}
		}
	}
	return n
}

func load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func save(t *testing.T, path string, img image.Image) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
