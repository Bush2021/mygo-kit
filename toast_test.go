package kit

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestToast shows a toast in the theme's colors, whose action runs.
func TestToast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		undone := false
		page := ui.NewSignal("parts")
		tt := tester(t, func() {
			gallery(page, func() {})
			c := ui.Current()
			ui.Button("Archive").OnClick(func() {
				c.AddToast(ui.Toast{Title: "Archived 3 messages.", Action: "Undo", Timeout: time.Minute, OnAction: func() { undone = true }})
			})
		}, dark)
		if err := tt.Click("Archive"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if !tt.HasText("Archived 3 messages.") {
			t.Fatalf("no toast: %q", tt.Texts())
		}
		if dir := os.Getenv("KIT_SHOTS"); dir != "" {
			name := "toast-light.png"
			if dark {
				name = "toast-dark.png"
			}
			save(t, filepath.Join(dir, name), tt.Image())
		}
		if err := tt.Click("Undo"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if !undone || tt.HasText("Archived 3 messages.") {
			t.Errorf("undone %v: %q", undone, tt.Texts())
		}
		if dir := os.Getenv("KIT_SHOTS"); dir != "" {
			tt.Hover("Reload")
			tt.Advance(2 * time.Second)
			name := "tooltip-light.png"
			if dark {
				name = "tooltip-dark.png"
			}
			save(t, filepath.Join(dir, name), tt.Image())
		}
	}
}

// TestToastHold has the pointer beside a toast reach the page, so that it
// leaves the toast's time running, and the pointer on it stop its time.
func TestToastHold(t *testing.T) {
	const said = "Archived 3 messages."
	tt := tester(t, func() {
		gallery(ui.NewSignal("parts"), func() {})
		c := ui.Current()
		ui.Button("Archive").OnClick(func() {
			c.AddToast(ui.Toast{Title: said, Timeout: 10 * time.Second})
		})
	}, false)
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	r, ok := tt.Find(said)
	if !ok {
		t.Fatalf("no toast: %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 4, Y: r.Y + r.H/2})
	tt.Advance(15 * time.Second)
	if tt.HasText(said) {
		t.Fatal("the pointer beside the toast holds it")
	}
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Hover(said); err != nil {
		t.Fatal(err)
	}
	tt.Advance(15 * time.Second)
	if !tt.HasText(said) {
		t.Error("the pointer on the toast leaves its time running")
	}
}
