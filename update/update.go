// Package update keeps an app current without interrupting the user. It
// checks a minute after the app starts and daily, downloads a new version
// at once (on a metered network only when the user asks), and tells of it
// once. The new version runs when the user restarts the app from About or
// the tray, or at the next launch. When a new version fails to start and
// MyGo puts the one before back, it tells of that once too.
package update

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/Bush2021/mygo-kit/settings"
)

// Phase is where an update stands.
type Phase int

const (
	// Idle: no check has found anything yet, or the app cannot update
	// itself (Enabled).
	Idle Phase = iota
	Checking
	// Latest: the check the user asked for found nothing newer.
	Latest
	// Failed: the check or download the user asked for failed.
	Failed
	// Available: a new version waits for the user to download it, as the
	// network is metered.
	Available
	Downloading
	// Ready: the new version is installed and runs after a restart.
	Ready
)

// Status is what About and the tray show. It is comparable, for a signal.
type Status struct {
	Phase    Phase
	Version  string
	Progress float64
	Err      string
}

// Updater is the app's updates. Its methods are safe from any goroutine.
type Updater struct {
	notify  func(version string)
	enabled bool

	mu      sync.Mutex
	status  Status
	busy    bool
	watches map[int]func(Status)
	next    int
	told    *settings.Store[told]
	toldVer string
	// back is the version that failed to start, for Message.
	back string
}

type told struct {
	Version string `json:"version,omitempty"`
}

// first is how long after start the first check waits, so that it does
// not slow the start. By settled, the window of an app that opens one
// shows, for the toast.
const settled, first, every = 5 * time.Second, time.Minute, 24 * time.Hour

// release is a newer version a check found.
type release interface {
	Version() string
	Install(ctx context.Context, progress func(done, total int64)) error
}

type mygoRelease struct{ *mygo.Update }

func (r mygoRelease) Version() string { return r.Update.Version }

// What the updater asks the system, which tests replace.
var (
	enabled = mygo.Updater.Enabled
	find    = func(ctx context.Context) (release, error) {
		up, err := mygo.Updater.Check(ctx)
		if up == nil || err != nil {
			return nil, err
		}
		return mygoRelease{up}, nil
	}
	metered    = func() bool { return mygo.Network.Status().Metered }
	onMain     = mygo.RunOnMain
	rolledBack = mygo.Updater.RolledBack
)

// Start begins checking. notify is called on the main thread once for each
// new version the app has downloaded, or found on a metered network, and
// for one that failed to start and was undone: a toast when the window is
// in front, a notification otherwise, with the texts of Message.
func Start(notify func(version string)) *Updater {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		dir = ""
	}
	u := start(notify, dir)
	if u.enabled {
		go func() {
			time.Sleep(settled)
			u.tellBack()
			time.Sleep(first - settled)
			// An app started into the tray shows no window. Unconfirmed, a
			// new version that ran well is undone if the computer then
			// loses power.
			mygo.Updater.ConfirmStart()
			for {
				u.check(false)
				time.Sleep(every)
			}
		}()
	}
	return u
}

func start(notify func(string), dir string) *Updater {
	u := &Updater{notify: notify, enabled: enabled(), watches: map[int]func(Status){}}
	if dir != "" {
		// The update window's choices, from before the app had this
		// package.
		os.Remove(filepath.Join(dir, "updater.json"))
		if st, t, err := settings.Open(filepath.Join(dir, "updates.json"), told{}, 0); err == nil {
			u.told, u.toldVer = st, t.Version
		}
	}
	return u
}

// Enabled reports whether the app can update itself: not a development
// build, nor one where it cannot write its folder.
func (u *Updater) Enabled() bool { return u.enabled }

// Status is where the update stands now.
func (u *Updater) Status() Status {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status
}

// Watch calls fn on the main thread whenever the status changes, until
// off.
func (u *Updater) Watch(fn func(Status)) (off func()) {
	u.mu.Lock()
	defer u.mu.Unlock()
	id := u.next
	u.next++
	u.watches[id] = fn
	return func() {
		u.mu.Lock()
		delete(u.watches, id)
		u.mu.Unlock()
	}
}

// Check checks now, as the user asked: it says when the app is up to date
// or the check failed, and downloads what it finds whatever the network.
func (u *Updater) Check() {
	if u.enabled {
		go u.check(true)
	}
}

// Download downloads the version a check found on a metered network.
func (u *Updater) Download() { u.Check() }

// Restart quits the app, as the user does, and starts the new version.
func (u *Updater) Restart() { mygo.App.Relaunch() }

func (u *Updater) set(s Status) {
	u.mu.Lock()
	u.status = s
	fns := make([]func(Status), 0, len(u.watches))
	for _, fn := range u.watches {
		fns = append(fns, fn)
	}
	u.mu.Unlock()
	onMain(func() {
		for _, fn := range fns {
			fn(s)
		}
	})
}

func (u *Updater) check(user bool) {
	u.mu.Lock()
	if u.busy || u.status.Phase == Ready {
		u.mu.Unlock()
		return
	}
	u.busy = true
	before := u.status
	u.mu.Unlock()
	defer func() {
		u.mu.Lock()
		u.busy = false
		u.mu.Unlock()
	}()
	// A background check shows nothing until it finds a version.
	quiet := func(s Status) {
		if user {
			u.set(s)
		} else if s.Phase != Checking {
			u.set(before)
		}
	}
	quiet(Status{Phase: Checking})
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	up, err := find(ctx)
	switch {
	case err != nil:
		log.Printf("update: %v", err)
		quiet(Status{Phase: Failed, Err: errText(err)})
		return
	case up == nil:
		quiet(Status{Phase: Latest})
		return
	}
	version := up.Version()
	if !user && metered() {
		u.set(Status{Phase: Available, Version: version})
		u.tell(version)
		return
	}
	u.set(Status{Phase: Downloading, Version: version})
	last := time.Time{}
	err = up.Install(ctx, func(done, total int64) {
		if total > 0 && time.Since(last) > 250*time.Millisecond {
			last = time.Now()
			u.set(Status{Phase: Downloading, Version: version, Progress: float64(done) / float64(total)})
		}
	})
	if err != nil {
		log.Printf("update %s: %v", version, err)
		if user {
			u.set(Status{Phase: Failed, Version: version, Err: errText(err)})
		} else {
			u.set(before)
		}
		return
	}
	log.Printf("update %s installed; it runs after a restart", version)
	u.set(Status{Phase: Ready, Version: version})
	u.tell(version)
}

// tell calls notify once for each version, across launches.
func (u *Updater) tell(version string) {
	u.mu.Lock()
	if u.toldVer == version {
		u.mu.Unlock()
		return
	}
	u.toldVer = version
	u.mu.Unlock()
	if u.told != nil {
		if err := u.told.Save(told{Version: version}); err != nil {
			log.Printf("update: %v", err)
		}
	}
	if u.notify != nil {
		onMain(func() { u.notify(version) })
	}
}

// tellBack calls notify with the version that failed to start, on the
// first launch after it was undone.
func (u *Updater) tellBack() {
	version := rolledBack()
	if version == "" {
		return
	}
	log.Printf("update %s did not start; the version before is back", version)
	u.mu.Lock()
	u.back = version
	u.mu.Unlock()
	if u.notify != nil {
		onMain(func() { u.notify(version) })
	}
}

func errText(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timed out"
	}
	return err.Error()
}
