package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type inner struct {
	Width int  `json:"width"`
	Shown bool `json:"shown"`
}

type prefs struct {
	Theme  string `json:"theme"`
	Volume int    `json:"volume"`
	Pane   inner  `json:"pane"`
}

var defaults = prefs{Theme: "system", Volume: 50, Pane: inner{Width: 300, Shown: true}}

func TestSaveWritesOnlyChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, v, err := Open(path, defaults, 0)
	if err != nil || v != defaults {
		t.Fatalf("Open = %v, %v", v, err)
	}
	v.Volume, v.Pane.Width = 80, 420
	if err := s.Save(v); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	data, _ := os.ReadFile(path)
	json.Unmarshal(data, &got)
	want := map[string]any{"volume": 80.0, "pane": map[string]any{"width": 420.0}}
	if g, _ := json.Marshal(got); string(g) != mustJSON(want) {
		t.Errorf("file = %s, want %s", g, mustJSON(want))
	}
	// A default changed later reaches the fields never changed.
	later := defaults
	later.Theme = "dark"
	_, v, _ = Open(path, later, 0)
	if v.Theme != "dark" || v.Volume != 80 || v.Pane != (inner{420, true}) {
		t.Errorf("reopened = %+v", v)
	}
	if _, err := os.Stat(path + ".partial"); !errors.Is(err, os.ErrNotExist) {
		t.Error("the temporary file is left")
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestWrongTypeResetsOnlyItsField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"theme":"light","volume":"loud"}`), 0o644)
	_, v, err := Open(path, defaults, 0)
	if err != nil || v.Theme != "light" || v.Volume != 50 {
		t.Errorf("Open = %+v, %v", v, err)
	}
}

type rule struct {
	From []string `json:"from,omitempty"`
	To   string   `json:"to"`
}

type withList struct {
	Rules []rule `json:"rules"`
	Big   int64  `json:"big"`
	Pane  inner  `json:"pane"`
}

func TestListItemsStartFromNothing(t *testing.T) {
	def := withList{Rules: []rule{{From: []string{"zh"}, To: "en"}, {To: "zh"}}, Pane: inner{Width: 300, Shown: true}}
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"rules":[{"to":"ja"},{"from":["en"],"to":5}],"big":9007199254740993,"pane":{"width":"wide"}}`), 0o644)
	s, v, err := Open(path, def, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []rule{{To: "ja"}, {From: []string{"en"}}}; !reflect.DeepEqual(v.Rules, want) {
		t.Errorf("rules = %+v, want %+v", v.Rules, want)
	}
	if v.Big != 9007199254740993 || v.Pane != def.Pane {
		t.Errorf("big = %d, pane = %+v", v.Big, v.Pane)
	}
	if def.Rules[0].To != "en" || len(def.Rules) != 2 || s.defaults.Rules[0].To != "en" {
		t.Errorf("the defaults changed: %+v, %+v", def.Rules, s.defaults.Rules)
	}
}

func TestDamagedFileIsKept(t *testing.T) {
	for _, data := range []string{"", "\x00\x00\x00", `{"theme":`, `[1]`} {
		path := filepath.Join(t.TempDir(), "settings.json")
		os.WriteFile(path, []byte(data), 0o644)
		_, v, err := Open(path, defaults, 0)
		if err != nil || v != defaults {
			t.Errorf("%q: Open = %+v, %v", data, v, err)
		}
		if got, err := os.ReadFile(path + ".bad"); err != nil || string(got) != data {
			t.Errorf("%q: .bad = %q, %v", data, got, err)
		}
	}
}

func TestUnreadRefusesToSave(t *testing.T) {
	s := &Store[prefs]{path: filepath.Join(t.TempDir(), "settings.json"), defaults: defaults, unread: true}
	if err := s.Save(defaults); !errors.Is(err, ErrUnread) {
		t.Errorf("Save = %v", err)
	}
}
