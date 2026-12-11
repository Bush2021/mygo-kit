package desk

import (
	"syscall"
	"unsafe"
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	dwmapi         = syscall.NewLazyDLL("dwmapi.dll")
	getWindow      = user32.NewProc("GetWindow")
	getWindowRect  = user32.NewProc("GetWindowRect")
	getWindowLong  = user32.NewProc("GetWindowLongPtrW")
	isWindowVis    = user32.NewProc("IsWindowVisible")
	isIconic       = user32.NewProc("IsIconic")
	dwmGetWindowAt = dwmapi.NewProc("DwmGetWindowAttribute")
)

const (
	gwHwndPrev      = 3
	gwlExStyle      = ^uintptr(19) // -20
	wsExTopmost     = 0x8
	wsExToolWindow  = 0x80
	wsExTransparent = 0x20
	wsExLayered     = 0x80000
	dwmwaCloaked    = 14
)

type rect struct{ left, top, right, bottom int32 }

func (r rect) area() int64 {
	if r.right <= r.left || r.bottom <= r.top {
		return 0
	}
	return int64(r.right-r.left) * int64(r.bottom-r.top)
}

func (r rect) intersect(o rect) rect {
	return rect{max(r.left, o.left), max(r.top, o.top), min(r.right, o.right), min(r.bottom, o.bottom)}
}

func (r rect) holds(x, y int32) bool { return x >= r.left && x < r.right && y >= r.top && y < r.bottom }

func windowRect(h uintptr) (rect, bool) {
	var r rect
	ok, _, _ := getWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r, ok != 0
}

func cloaked(h uintptr) bool {
	var v uint32
	hr, _, _ := dwmGetWindowAt.Call(h, dwmwaCloaked, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	return hr == 0 && v != 0
}

// inSight tells whether the user can see the window h: not on another
// virtual desktop (cloaked), and not covered by another program's normal
// window lying over its center and hiding a third of it or more. Topmost,
// tool and click-through windows float over everything and don't count.
func inSight(h uintptr) bool {
	if h == 0 || cloaked(h) {
		return false
	}
	own, ok := windowRect(h)
	if !ok || own.area() == 0 {
		return false
	}
	cx, cy := own.left+(own.right-own.left)/2, own.top+(own.bottom-own.top)/2
	for w, _, _ := getWindow.Call(h, gwHwndPrev); w != 0; w, _, _ = getWindow.Call(w, gwHwndPrev) {
		if v, _, _ := isWindowVis.Call(w); v == 0 {
			continue
		}
		if v, _, _ := isIconic.Call(w); v != 0 {
			continue
		}
		ex, _, _ := getWindowLong.Call(w, gwlExStyle)
		if ex&(wsExTopmost|wsExToolWindow) != 0 || ex&(wsExTransparent|wsExLayered) == wsExTransparent|wsExLayered || cloaked(w) {
			continue
		}
		r, ok := windowRect(w)
		if !ok || !r.holds(cx, cy) {
			continue
		}
		if 3*r.intersect(own).area() >= own.area() {
			return false
		}
	}
	return true
}
