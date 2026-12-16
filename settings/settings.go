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
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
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
	data, err := readPatiently(path, wait)
	switch {
	case errors.Is(err, os.ErrNotExist):
		v, _, _ := read[T](nil, defaults)
		return s, v, nil
	case err != nil:
		s.unread = true
		log.Printf("settings: cannot read %s: %v", filepath.Base(path), err)
		v, _, _ := read[T](nil, defaults)
		return s, v, fmt.Errorf("%w: %v", ErrUnread, err)
	}
	var v T
	file, err := parse(data)
	if err == nil {
		var wrong []string
		v, wrong, err = read[T](file, defaults)
		for _, field := range wrong {
			log.Printf("settings: %s: %s has a value of the wrong type", filepath.Base(path), field)
		}
	}
	if err != nil {
		log.Printf("settings: %s is damaged (%d bytes, %s), kept as .bad", filepath.Base(path), len(data), damage(data, err))
		if err := os.Rename(path, path+".bad"); err != nil {
			log.Printf("settings: cannot keep the damaged file: %v", err)
		}
		v, _, _ = read[T](nil, defaults)
	}
	return s, v, nil
}

// errNotObject says that a file holds JSON, but not an object of
// settings.
var errNotObject = errors.New("not an object")

func parse(data []byte) (map[string]any, error) {
	var file any
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	d.Decode(&file)
	m, ok := file.(map[string]any)
	if !ok {
		return nil, errNotObject
	}
	return m, nil
}

// read gives the settings that file holds over a copy of defaults: an
// object in the file goes member by member over the default's, and any
// other value replaces it whole, so that the items of a list start from
// nothing rather than from the default items at their place. A value of
// the wrong type is dropped from file, where the default then shows
// through, and named in wrong.
func read[T any](file map[string]any, defaults T) (v T, wrong []string, err error) {
	data, err := json.Marshal(defaults)
	if err != nil {
		return v, nil, err
	}
	var def any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&def); err != nil {
		return v, nil, err
	}
	for {
		merged, err := json.Marshal(merge(def, file))
		if err != nil {
			return v, wrong, err
		}
		v = *new(T)
		err = json.Unmarshal(merged, &v)
		typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err)
		if !ok {
			return v, wrong, err
		}
		if !drop(file, strings.Split(typeErr.Field, ".")) {
			return v, wrong, err
		}
		wrong = append(wrong, typeErr.Field)
	}
}

// merge is file over def: the members of objects merge, and any other
// value of file replaces def's.
func merge(def any, file map[string]any) any {
	if file == nil {
		return def
	}
	d, ok := def.(map[string]any)
	if !ok {
		return file
	}
	out := make(map[string]any, len(d)+len(file))
	maps.Copy(out, d)
	for k, f := range file {
		if fm, ok := f.(map[string]any); ok {
			out[k] = merge(d[k], fm)
		} else {
			out[k] = f
		}
	}
	return out
}

// drop removes the value at path from file, and reports whether there was
// one. An item of a list becomes null.
func drop(file map[string]any, path []string) bool {
	var node any = file
	for i, key := range path {
		last := i == len(path)-1
		switch n := node.(type) {
		case map[string]any:
			if _, ok := n[key]; !ok {
				return false
			}
			if last {
				delete(n, key)
				return true
			}
			node = n[key]
		case []any:
			j, err := strconv.Atoi(key)
			if err != nil || j < 0 || j >= len(n) {
				return false
			}
			if last {
				n[j] = nil
				return true
			}
			node = n[j]
		default:
			return false
		}
	}
	return false
}

// damage says how a file is broken, without what it holds.
func damage(data []byte, err error) string {
	switch {
	case len(bytes.TrimSpace(data)) == 0:
		return "empty"
	case len(bytes.Trim(data, "\x00")) == 0:
		return "all zero bytes"
	case errors.Is(err, errNotObject):
		return "not an object"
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
