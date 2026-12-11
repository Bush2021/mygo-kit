// Package diag gives what a bug report needs from the user's machine,
// and keeps what names the user out of what the app writes in its logs.
package diag

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Field is a line of a report: a name and its value.
type Field struct{ Name, Value string }

// Report is the text "Copy diagnostic information" puts on the clipboard,
// for a bug report: the app, its version and how it is installed, the
// system, and fields of the app's own, such as a service's state. Values
// are cut to 256 characters, the user's profile folder is <user>, and
// characters that could break the Markdown list or hide text are made
// spaces.
func Report(app, version string, portable bool, fields ...Field) string {
	kind := "installed"
	if portable {
		kind = "portable"
	}
	all := append([]Field{
		{"App", app + " " + version + " (" + kind + ")"},
		{"System", system() + ", " + runtime.GOARCH},
	}, fields...)
	var b strings.Builder
	for _, f := range all {
		fmt.Fprintf(&b, "- %s: %s\n", clean(f.Name), clean(f.Value))
	}
	return b.String()
}

func clean(s string) string {
	s = string(hide([]byte(s)))
	s = strings.Map(func(r rune) rune {
		switch {
		case r < 0x20, r == 0x7f, r >= 0x200e && r <= 0x200f, r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069:
			return ' '
		case r == '`':
			return '\''
		}
		return r
	}, s)
	if r := []rune(s); len(r) > 256 {
		s = string(r[:256]) + "…"
	}
	return s
}

// Scrub writes to w what the log writes, with the user's profile folder
// as <user> wherever it appears, as in the paths errors carry, and email
// addresses as <address>. The log
// package writes a line at a time, so no path is split between writes.
func Scrub(w io.Writer) io.Writer { return scrubber{w} }

type scrubber struct{ w io.Writer }

func (s scrubber) Write(p []byte) (int, error) {
	if _, err := s.w.Write(hide(p)); err != nil {
		return 0, err
	}
	return len(p), nil
}

// home matches the user's profile folder, in either kind of slash and,
// on Windows, any case; nil when there is none.
var home = func() *regexp.Regexp {
	dir, err := os.UserHomeDir()
	if err != nil || len(dir) < 4 {
		return nil
	}
	expr := regexp.QuoteMeta(dir) + "|" + regexp.QuoteMeta(filepath.ToSlash(dir))
	if runtime.GOOS == "windows" {
		expr = "(?i)" + expr
	}
	return regexp.MustCompile("(?:" + expr + `)([\\/]|\b|$)`)
}()

// address matches an email address, which names a person.
var address = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}`)

func hide(p []byte) []byte {
	if home != nil {
		p = home.ReplaceAll(p, []byte("<user>$1"))
	}
	return address.ReplaceAll(p, []byte("<address>"))
}
