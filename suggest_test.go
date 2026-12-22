package kit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func suggestTester(t *testing.T, dark bool) (*ui.Tester, *ui.Signal[string], *int) {
	query, chosen := ui.NewSignal(""), new(int)
	return tester(t, func() {
		Apply()
		ui.Column().Style(s.Padding(20), s.Width(340)).Children(func() {
			SuggestField(query, "Clear", func() []Suggestion {
				q := query.Get()
				if !strings.HasPrefix(q, "a") {
					return nil
				}
				return []Suggestion{{Text: "Search for " + q, Query: q}, {Text: "Ada", Detail: "ada@example.org", Query: "with:ada@example.org "}, {Text: "a@example.org", Query: "with:a@example.org "}}
			}, func() { *chosen++ }).Label("Search").Placeholder("Search")
		})
	}, dark), query, chosen
}

func TestSuggestField(t *testing.T) {
	tt, query, chosen := suggestTester(t, false)
	tt.Click("Search")
	tt.Type("a")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("ada@example.org") {
		t.Fatalf("no suggestions: %q", tt.Texts())
	}
	// Enter searches for what was typed.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if query.Peek() != "a" || *chosen != 1 || tt.HasText("ada@example.org") {
		t.Fatalf("Enter: %q, chosen %d: %q", query.Peek(), *chosen, tt.Texts())
	}
	tt.Type("d")
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if query.Peek() != "with:ada@example.org " || *chosen != 2 {
		t.Fatalf("Down, Enter: %q, chosen %d", query.Peek(), *chosen)
	}
	// Escape closes the suggestions first, then clears.
	query.Set("")
	tt.Frame()
	tt.Type("a")
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if query.Peek() != "a" || tt.HasText("ada@example.org") {
		t.Fatalf("Escape: %q: %q", query.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" {
		t.Fatalf("second Escape left %q", query.Peek())
	}
	tt.Type("b")
	tt.Frame()
	if err := tt.Click("Clear"); err != nil || query.Peek() != "" {
		t.Fatalf("Clear: %v, %q", err, query.Peek())
	}
}

// TestSuggestFieldLook compares the suggestions with their picture, as
// TestGallery does its pages.
func TestSuggestFieldLook(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt, _, _ := suggestTester(t, dark)
		tt.Click("Search")
		tt.Type("a")
		tt.Frame()
		tt.Advance(1e9)
		name := "suggest-light.png"
		if dark {
			name = "suggest-dark.png"
		}
		got, golden := tt.Image(), filepath.Join("testdata", name)
		if dir := os.Getenv("KIT_SHOTS"); dir != "" {
			save(t, filepath.Join(dir, name), got)
		}
		if os.Getenv("KIT_UPDATE") != "" {
			save(t, golden, got)
			continue
		}
		want, err := load(golden)
		if err != nil {
			t.Fatalf("%v: run with KIT_UPDATE=1 to draw it", err)
		}
		if n := differ(want, got); n > 0 {
			t.Errorf("%s: %d pixels differ", name, n)
		}
	}
}

// TestSuggestFieldIsASearchField checks that the field alone looks as
// SearchField, whose look MyGo owns.
func TestSuggestFieldIsASearchField(t *testing.T) {
	draw := func(field func(q *ui.Signal[string])) *ui.Tester {
		q := ui.NewSignal("words")
		return tester(t, func() {
			Apply()
			ui.Column().Style(s.Padding(20), s.Width(340)).Children(func() { field(q) })
		}, false)
	}
	a := draw(func(q *ui.Signal[string]) { SearchField(q).Label("Search") })
	b := draw(func(q *ui.Signal[string]) {
		SuggestField(q, "Clear", func() []Suggestion { return nil }, func() {}).Label("Search")
	})
	if dir := os.Getenv("KIT_SHOTS"); dir != "" {
		save(t, filepath.Join(dir, "field-search.png"), a.Image())
		save(t, filepath.Join(dir, "field-suggest.png"), b.Image())
	}
	if n := differ(a.Image(), b.Image()); n > 0 {
		t.Errorf("%d pixels differ", n)
	}
}
