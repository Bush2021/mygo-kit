package update

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Bush2021/mygo-kit"
)

// TestPreview draws About's version row in each phase, in English and
// Chinese, into the folder KIT_SHOTS names.
func TestPreview(t *testing.T) {
	dir := os.Getenv("KIT_SHOTS")
	if dir == "" {
		t.Skip("KIT_SHOTS is not set")
	}
	fake(t, nil, nil, false)
	t.Cleanup(func() { locale = mygo.App.Locale })
	phases := []Status{
		{Phase: Idle}, {Phase: Checking}, {Phase: Latest}, {Phase: Failed, Err: "offline"},
		{Phase: Available, Version: "1.4.0"}, {Phase: Downloading, Version: "1.4.0", Progress: .42}, {Phase: Ready, Version: "1.4.0"},
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		locale = func() string { return lang }
		tt := ui.NewTester(func() {
			kit.Apply()
			kit.Page(func() {
				kit.Heading("About")
				for _, st := range phases {
					u := start(nil, "")
					u.status = st
					kit.Panel(func() {
						kit.SettingRow("Version", "", func() {
							ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
								kit.Figure(ui.Text("1.3.2"))
								Control(u)
							})
						})
					})
				}
			})
		}, 640, 720)
		tt.Frame()
		f, err := os.Create(filepath.Join(dir, "update-"+lang+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
		tt.Close()
	}
}
