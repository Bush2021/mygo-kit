package desk

import "github.com/egoist/mygo/ui"

// A HotkeyIssue is what is wrong with a combination as a global shortcut.
type HotkeyIssue int

const (
	HotkeyFine HotkeyIssue = iota
	// HotkeyNeedsModifier: without Ctrl, Alt or Win the combination would
	// steal a key from typing in every program. A recorder refuses it.
	HotkeyNeedsModifier
	// HotkeySwitchesInput: Ctrl+Space switches the input method on many
	// Chinese, Japanese and Korean desktops. A recorder warns and keeps it.
	HotkeySwitchesInput
)

// CheckHotkey says what is wrong with k as a global shortcut.
func CheckHotkey(k ui.KeyShortcut) HotkeyIssue {
	switch {
	case k.IsZero():
		return HotkeyFine
	case k.Mods&(ui.Ctrl|ui.Alt|ui.Super) == 0:
		return HotkeyNeedsModifier
	case k.Mods == ui.Ctrl && k.Key == ui.KeySpace:
		return HotkeySwitchesInput
	}
	return HotkeyFine
}
