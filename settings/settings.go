// Package settings keeps an app's settings in a JSON file. It writes only
// what differs from the defaults, so that a default changed in a later
// version reaches everyone who never changed it, with no migration.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"
)

// ErrUnread says the file exists but could not be read, as when another
// program held it all the while Open waited. The store then saves nothing:
// the defaults written over the file would lose the user's settings.
var ErrUnread = errors.New("settings: the file could not be read")

// Wait is how long Open waits for a file another program holds: at login,
// virus scanners, backups and sync clients often hold files for a while,
// and nobody waits for the window; once the user asked for the window,
// they do.
func Wait(atLogin bool) time.Duration {
	if atLogin {
		return 30 * time.Second
	}
	return 3 * time.Second
}

// Store is the file of settings of type T.
type Store[T any] struct {
	path     string
	defaults T
	unread   bool

	mu      sync.Mutex
	next    uint64 // the number the next Save takes
	written uint64 // the number of the last Save written
}

// Open reads the settings at path over a copy of defaults. A missing file
// gives the defaults. A value of the wrong type leaves only its field at
// the default. A file that is not JSON is kept beside as path.bad, and
// the defaults are used. A file held by another program is tried again
// for up to wait; then Open returns the defaults and ErrUnread, and the
// store refuses to save.
func Open[T any](path string, defaults T, wait time.Duration) (*Store[T], T, error) {
	s := &Store[T]{path: path, defaults: defaults}
	v := defaults
	data, err := readPatiently(path, wait)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return s, v, nil
	case err != nil:
		s.unread = true
		log.Printf("settings: cannot read %s: %v", filepath.Base(path), err)
		return s, v, fmt.Errorf("%w: %v", ErrUnread, err)
	}
	err = json.Unmarshal(data, &v)
	var typeErr *json.UnmarshalTypeError
	switch {
	case err == nil:
	case errors.As(err, &typeErr):
		// The fields of the right type were read; the others keep their
		// defaults.
		log.Printf("settings: %s: %s has a value of the wrong type", filepath.Base(path), typeErr.Field)
	default:
		log.Printf("settings: %s is damaged (%d bytes, %s), kept as .bad", filepath.Base(path), len(data), damage(data, err))
		if err := os.Rename(path, path+".bad"); err != nil {
			log.Printf("settings: cannot keep the damaged file: %v", err)
		}
		v = defaults
	}
	return s, v, nil
}

// damage says how a file is broken, without what it holds.
func damage(data []byte, err error) string {
	switch {
	case len(bytes.TrimSpace(data)) == 0:
		return "empty"
	case len(bytes.Trim(data, "\x00")) == 0:
		return "all zero bytes"
	}
	if syntax, ok := errors.AsType[*json.SyntaxError](err); ok {
		return fmt.Sprintf("not valid at byte %d", syntax.Offset)
	}
	return "not valid"
}

func readPatiently(path string, wait time.Duration) ([]byte, error) {
	deadline := time.Now().Add(wait)
	for {
		data, err := os.ReadFile(path)
		if err == nil || !held(err) || time.Now().After(deadline) {
			return data, err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Unread tells that Open could not read the file, and the store saves
// nothing until the app starts again.
func (s *Store[T]) Unread() bool { return s.unread }

// Save writes v, leaving out what equals the defaults. It writes a
// temporary file, flushes it and renames it over the old one, so that the
// file is whole whenever it is read. Saves may run at once from several
// goroutines: one that finishes after a later one writes nothing.
func (s *Store[T]) Save(v T) error {
	if s.unread {
		return ErrUnread
	}
	s.mu.Lock()
	s.next++
	n := s.next
	s.mu.Unlock()
	data, err := changed(v, s.defaults)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if n < s.written {
		return nil
	}
	if err := writeWhole(s.path, data); err != nil {
		return err
	}
	s.written = n
	return nil
}

// changed is v as JSON, without the members that equal the defaults',
// within nested objects too.
func changed(v, defaults any) ([]byte, error) {
	a, err := asJSON(v)
	if err != nil {
		return nil, err
	}
	d, err := asJSON(defaults)
	if err != nil {
		return nil, err
	}
	out, _ := a.(map[string]any)
	if def, ok := d.(map[string]any); ok && out != nil {
		prune(out, def)
	}
	return json.MarshalIndent(a, "", "\t")
}

func asJSON(v any) (any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	return out, json.Unmarshal(data, &out)
}

func prune(m, def map[string]any) {
	for k, v := range m {
		d, ok := def[k]
		if !ok {
			continue
		}
		vm, okv := v.(map[string]any)
		dm, okd := d.(map[string]any)
		if okv && okd {
			prune(vm, dm)
			if len(vm) == 0 {
				delete(m, k)
			}
			continue
		}
		if reflect.DeepEqual(v, d) {
			delete(m, k)
		}
	}
}

func writeWhole(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".partial"
	f, err := os.OpenFile(tmp, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// rename renames as os.Rename does, waiting up to two seconds for another
// program that has the file open, as one reading it does on Windows.
func rename(from, to string) error {
	start := time.Now()
	for wait := time.Millisecond; ; wait *= 2 {
		err := os.Rename(from, to)
		if err == nil || !held(err) || time.Since(start) > 2*time.Second {
			return err
		}
		time.Sleep(min(wait, 100*time.Millisecond))
	}
}
