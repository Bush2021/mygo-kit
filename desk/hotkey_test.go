package desk

import (
	"errors"
	"slices"
	"testing"
)

// fakeKeys holds what a test's Register registered, and refuses taken.
type fakeKeys struct {
	held  []string
	taken map[string]bool
}

func (f *fakeKeys) register(acc string, _ func()) (func(), error) {
	if f.taken[acc] {
		return nil, errors.New("hot key is already registered")
	}
	f.held = append(f.held, acc)
	return func() { f.held = slices.DeleteFunc(f.held, func(s string) bool { return s == acc }) }, nil
}

func TestHotkeyKeepsTheOldWhenTheNewIsTaken(t *testing.T) {
	f := &fakeKeys{taken: map[string]bool{"Ctrl+Alt+T": true}}
	h := NewHotkey(f.register, func() {}, nil)
	h.Set("Ctrl+Alt+D")
	if err := h.Set("Ctrl+Alt+T"); !errors.Is(err, ErrTaken) {
		t.Fatalf("Set = %v", err)
	}
	if h.Keys() != "Ctrl+Alt+D" || h.Err() != nil || !slices.Equal(f.held, []string{"Ctrl+Alt+D"}) {
		t.Errorf("after a taken change: %q, %v, held %q", h.Keys(), h.Err(), f.held)
	}
	h.Set("Ctrl+Alt+E")
	if !slices.Equal(f.held, []string{"Ctrl+Alt+E"}) {
		t.Errorf("held %q", f.held)
	}
}

func TestHotkeyTakenAtStartIsRetried(t *testing.T) {
	f := &fakeKeys{taken: map[string]bool{"Ctrl+Alt+D": true}}
	changes := 0
	h := NewHotkey(f.register, func() {}, func() { changes++ })
	h.Set("Ctrl+Alt+D")
	if h.Keys() != "Ctrl+Alt+D" || !errors.Is(h.Err(), ErrTaken) || changes != 1 {
		t.Fatalf("at start: %q, %v, %d changes", h.Keys(), h.Err(), changes)
	}
	h.Retry()
	if h.Err() == nil {
		t.Error("Retry succeeded while still taken")
	}
	delete(f.taken, "Ctrl+Alt+D")
	h.Retry()
	if h.Err() != nil || !slices.Equal(f.held, []string{"Ctrl+Alt+D"}) {
		t.Errorf("after release: %v, held %q", h.Err(), f.held)
	}
}

func TestHotkeySuspendLetsTheKeysThrough(t *testing.T) {
	f := &fakeKeys{}
	h := NewHotkey(f.register, func() {}, nil)
	h.Set("Ctrl+Alt+D")
	h.Suspend(true)
	if len(f.held) != 0 {
		t.Fatalf("held while suspended: %q", f.held)
	}
	h.Set("Ctrl+Alt+D") // recorded the same keys again
	h.Suspend(false)
	if !slices.Equal(f.held, []string{"Ctrl+Alt+D"}) || h.Err() != nil {
		t.Errorf("after recording: %v, held %q", h.Err(), f.held)
	}
	// A taken combination recorded keeps the old one.
	f.taken = map[string]bool{"Ctrl+Alt+T": true}
	h.Suspend(true)
	if err := h.Set("Ctrl+Alt+T"); !errors.Is(err, ErrTaken) {
		t.Fatalf("Set while recording = %v", err)
	}
	h.Suspend(false)
	if h.Keys() != "Ctrl+Alt+D" || h.Err() != nil || !slices.Equal(f.held, []string{"Ctrl+Alt+D"}) {
		t.Errorf("after a taken recording: %q, %v, held %q", h.Keys(), h.Err(), f.held)
	}
	h.Set("")
	if len(f.held) != 0 || h.Keys() != "" {
		t.Errorf("off: %q, held %q", h.Keys(), f.held)
	}
}
