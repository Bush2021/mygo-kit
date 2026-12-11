package update

import (
	"context"
	"errors"
	"testing"
)

type fakeRelease struct {
	v   string
	err error
}

func (r fakeRelease) Version() string { return r.v }
func (r fakeRelease) Install(_ context.Context, progress func(done, total int64)) error {
	progress(1, 2)
	return r.err
}

func fake(t *testing.T, rel release, err error, isMetered bool) {
	oldEnabled, oldFind, oldMetered, oldMain := enabled, find, metered, onMain
	t.Cleanup(func() { enabled, find, metered, onMain = oldEnabled, oldFind, oldMetered, oldMain })
	enabled = func() bool { return true }
	find = func(context.Context) (release, error) { return rel, err }
	metered = func() bool { return isMetered }
	onMain = func(fn func()) { fn() }
}

func TestBackgroundDownloadsAndTellsOnce(t *testing.T) {
	fake(t, fakeRelease{v: "1.2.0"}, nil, false)
	dir := t.TempDir()
	var told []string
	u := start(func(v string) { told = append(told, v) }, dir)
	var seen []Phase
	u.Watch(func(s Status) { seen = append(seen, s.Phase) })
	u.check(false)
	if st := u.Status(); st.Phase != Ready || st.Version != "1.2.0" {
		t.Fatalf("status %+v", st)
	}
	if len(seen) == 0 || seen[0] != Downloading {
		t.Errorf("a background check showed %v", seen)
	}
	u.check(false)
	// The next launch knows the version was told.
	start(func(v string) { told = append(told, v) }, dir).tell("1.2.0")
	if len(told) != 1 {
		t.Errorf("told %q", told)
	}
}

func TestBackgroundFailureShowsNothing(t *testing.T) {
	fake(t, nil, errors.New("offline"), false)
	u := start(nil, t.TempDir())
	var seen []Phase
	u.Watch(func(s Status) { seen = append(seen, s.Phase) })
	u.check(false)
	if u.Status().Phase != Idle {
		t.Errorf("status %+v, seen %v", u.Status(), seen)
	}
	u.check(true)
	if st := u.Status(); st.Phase != Failed || st.Err != "offline" {
		t.Errorf("asked: %+v", st)
	}
}

func TestMeteredWaitsForTheUser(t *testing.T) {
	fake(t, fakeRelease{v: "2.0.0"}, nil, true)
	var told []string
	u := start(func(v string) { told = append(told, v) }, t.TempDir())
	u.check(false)
	if st := u.Status(); st.Phase != Available || len(told) != 1 {
		t.Fatalf("status %+v, told %q", st, told)
	}
	u.check(true)
	if st := u.Status(); st.Phase != Ready || len(told) != 1 {
		t.Errorf("status %+v, told %q", st, told)
	}
}

func TestUpToDateWhenAsked(t *testing.T) {
	fake(t, nil, nil, false)
	u := start(nil, t.TempDir())
	u.check(true)
	if u.Status().Phase != Latest {
		t.Errorf("status %+v", u.Status())
	}
}
