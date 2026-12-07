package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// How long the transitions take. Menus, popups, dialogs and toasts move as
// MyGo moves them.
const (
	TintDuration   = 120 * time.Millisecond
	EnterDuration  = 180 * time.Millisecond
	ResizeDuration = 200 * time.Millisecond
)

// resize is a curve, not a spring: a spring's long tail moves an edge by
// a pixel at a time, which shows as a judder.
var resize = ui.Animation{Duration: ResizeDuration, Ease: ui.EaseOut}

// The only transitions, attributes of an element's style. What comes and
// goes inside a For, a Show or a Dynamic moves the rest with them.
var (
	// Flow moves what a row coming or going pushes around.
	Flow = ui.Animate(&ui.Transition{Animation: resize, Position: true, Size: true})
	// RowMotion is Flow for the row itself.
	RowMotion = s.Of(Flow, s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))
	// Tint fades a color that follows the pointer or a state. It is short,
	// as the pointer crosses many items on its way to one.
	Tint = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: TintDuration}, Colors: true})
	// PageEnter brings a page up into place, as Windows' Settings do. The
	// page before it goes at once, so that two never show together.
	PageEnter = s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: EnterDuration}, Colors: true, Pose: true}),
		s.Enter(s.Y(12)))
	// slide moves a marker from one item to the next: the sidebar's pill,
	// a segmented control's thumb. It keeps its speed when the choice
	// changes on the way, which a curve would not.
	slide = ui.Snappy
)

// Identities for ui.Transition's Match.
type (
	navPill  struct{}
	segThumb struct{ id string }
)
