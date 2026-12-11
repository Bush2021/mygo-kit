package diag

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReport(t *testing.T) {
	r := Report("Tapescript", "1.2.0", true, Field{"Model", "Nano\nwith a `tick`\xe2\x80\xae"})
	t.Log("\n" + r)
	if !strings.HasPrefix(r, "- App: Tapescript 1.2.0 (portable)\n- System: ") {
		t.Errorf("report starts %q", r)
	}
	if !strings.Contains(r, "- Model: Nano with a 'tick' \n") {
		t.Errorf("field not cleaned: %q", r)
	}
	if strings.Count(r, "\n") != 3 {
		t.Errorf("lines: %q", r)
	}
}

func TestReportHidesHome(t *testing.T) {
	dir, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	if r := Report("A", "1", false, Field{"Models", filepath.Join(dir, "m")}); !strings.Contains(r, filepath.Join("<user>", "m")) {
		t.Error(r)
	}
}

func TestScrub(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	var b strings.Builder
	w := Scrub(&b)
	fmt.Fprintf(w, "open %s: denied; %s; %s; %s2\n",
		filepath.Join(home, "AppData", "x.json"), filepath.ToSlash(home)+"/y", home, home)
	want := "open " + filepath.Join("<user>", "AppData", "x.json") + ": denied; <user>/y; <user>; " + home + "2\n"
	if b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
	if runtime.GOOS == "windows" {
		b.Reset()
		fmt.Fprint(w, strings.ToUpper(home)+"\\z")
		if b.String() != `<user>\z` {
			t.Errorf("other case: %q", b.String())
		}
	}
}

func TestScrubAddresses(t *testing.T) {
	var b strings.Builder
	fmt.Fprint(Scrub(&b), "imap: login jane.doe+news@mail.example.co.uk failed; 1.2@3 stays")
	if want := "imap: login <address> failed; 1.2@3 stays"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
}
