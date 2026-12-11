package desk

import (
	"errors"
	"fmt"

	"github.com/egoist/mygo"
)

// ErrTaken says that Windows or another program holds a shortcut. MyGo
// tells no cause, and a combination it could parse fails for little else.
var ErrTaken = errors.New("the shortcut is taken")

// Register makes acc call fn and returns what undoes it.
type Register func(acc string, fn func()) (off func(), err error)

// Global registers a system-wide shortcut with MyGo.
func Global(acc string, fn func()) (func(), error) {
	if err := mygo.GlobalShortcut.Register(acc, fn); err != nil {
		return nil, err
	}
	return func() { mygo.GlobalShortcut.Unregister(acc) }, nil
}

// Hotkey is a global shortcut the user chooses, which runs press. Its
// methods belong to the main thread.
type Hotkey struct {
	register Register
	press    func()
	changed  func()
	// want is the shortcut chosen, held the one registered: they differ
	// while the chosen one is taken, or recording suspends it.
	want, held string
	off        func()
	err        error
	suspended  bool
}

// NewHotkey returns a Hotkey that register (Global, or a test's) makes
// run press, and that calls changed, when not nil, whenever its shortcut
// or its error changes.
func NewHotkey(register Register, press, changed func()) *Hotkey {
	return &Hotkey{register: register, press: press, changed: changed}
}

// Keys is the shortcut chosen, "" for none.
func (h *Hotkey) Keys() string { return h.want }

// Err is why the chosen shortcut does not work, wrapping ErrTaken when
// another program holds it, or nil.
func (h *Hotkey) Err() error { return h.err }

// Set makes keys the shortcut, "" for none. The new keys are registered
// before the old ones go: when they fail while the old ones work, the old
// ones stay the shortcut and the error is returned. With none working, as
// at start, keys stay chosen and Err says why they don't work, until
// Retry.
func (h *Hotkey) Set(keys string) error {
	if keys == "" {
		h.release()
		h.want, h.err = "", nil
		h.notify()
		return nil
	}
	if keys == h.held {
		h.want, h.err = keys, nil
		h.notify()
		return nil
	}
	off, err := h.register(keys, h.press)
	if err != nil {
		err = fmt.Errorf("%w: %v", ErrTaken, err)
		if (h.held != "" || h.suspended && h.want != "") && h.err == nil {
			// The old keys work, or will once recording ends.
			return err
		}
		h.release()
		h.want, h.err = keys, err
		h.notify()
		return err
	}
	h.release()
	h.want, h.held, h.off, h.err, h.suspended = keys, keys, off, nil, false
	h.notify()
	return nil
}

// Retry registers the chosen shortcut again when it failed: the program
// that held it may have quit. Call it when the main window shows or takes
// the focus.
func (h *Hotkey) Retry() {
	if h.err != nil && h.want != "" && !h.suspended {
		h.Set(h.want)
	}
}

// Suspend lets the shortcut's keys through while on, so that a recorder
// can take them, and registers them again when off.
func (h *Hotkey) Suspend(on bool) {
	if on == h.suspended {
		return
	}
	h.suspended = on
	if on {
		h.release()
		return
	}
	if want := h.want; want != "" && want != h.held {
		h.want = ""
		h.Set(want)
	}
}

func (h *Hotkey) release() {
	if h.off != nil {
		h.off()
	}
	h.held, h.off = "", nil
}

func (h *Hotkey) notify() {
	if h.changed != nil {
		h.changed()
	}
}
