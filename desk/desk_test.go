package desk

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCheckHotkey(t *testing.T) {
	for _, c := range []struct {
		k    ui.KeyShortcut
		want HotkeyIssue
	}{
		{ui.KeyShortcut{}, HotkeyFine},
		{ui.KeyShortcut{Mods: ui.Ctrl | ui.Alt, Key: ui.KeySpace}, HotkeyFine},
		{ui.KeyShortcut{Key: ui.KeyF1}, HotkeyNeedsModifier},
		{ui.KeyShortcut{Mods: ui.Shift, Key: ui.KeyF12}, HotkeyNeedsModifier},
		{ui.KeyShortcut{Mods: ui.Ctrl, Key: ui.KeySpace}, HotkeySwitchesInput},
	} {
		if got := CheckHotkey(c.k); got != c.want {
			t.Errorf("CheckHotkey(%v) = %v, want %v", c.k, got, c.want)
		}
	}
}

func TestWantsWindow(t *testing.T) {
	for _, c := range []struct {
		args []string
		want bool
	}{
		{[]string{"app.exe"}, true},
		{[]string{"app.exe", "file.mp4"}, true},
		{[]string{"app.exe", Hidden}, false},
		{[]string{"app.exe", "--mygo-opened-at-login"}, false},
	} {
		if got := WantsWindow(c.args); got != c.want {
			t.Errorf("WantsWindow(%q) = %v", c.args, got)
		}
	}
}
