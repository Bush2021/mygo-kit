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
