//go:build !windows

package kit

const uiFont = ""

const keepsAccent = false

func desktopPalette() (palette, bool) { return palette{}, false }
