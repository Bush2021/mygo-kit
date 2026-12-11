package settings

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestHeldFileIsNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"volume":80}`), 0o644)
	name, _ := syscall.UTF16PtrFromString(path)
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	s, v, err := Open(path, defaults, 300*time.Millisecond)
	if !errors.Is(err, ErrUnread) || v != defaults || time.Since(start) < 300*time.Millisecond {
		t.Errorf("Open = %+v, %v after %v", v, err, time.Since(start))
	}
	syscall.CloseHandle(h)
	if err := s.Save(defaults); !errors.Is(err, ErrUnread) {
		t.Errorf("Save = %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != `{"volume":80}` {
		t.Errorf("the file was overwritten: %s", data)
	}
	// Freed while Open waits, it is read.
	h, _ = syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	time.AfterFunc(200*time.Millisecond, func() { syscall.CloseHandle(h) })
	if _, v, err := Open(path, defaults, 2*time.Second); err != nil || v.Volume != 80 {
		t.Errorf("Open after release = %+v, %v", v, err)
	}
}
