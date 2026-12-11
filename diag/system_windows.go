package diag

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	rtlGetVersion = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion")
	regGetValue   = syscall.NewLazyDLL("advapi32.dll").NewProc("RegGetValueW")
)

type osVersionInfo struct {
	size, major, minor, build, platform uint32
	csd                                 [128]uint16
}

// system is "Windows 11 25H2 (26300.1234)", from the version that an
// app's manifest can't lower.
func system() string {
	v := osVersionInfo{size: uint32(unsafe.Sizeof(osVersionInfo{}))}
	rtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	name := "Windows 10"
	if v.build >= 22000 {
		name = "Windows 11"
	}
	if d := regString("DisplayVersion"); d != "" {
		name += " " + d
	}
	build := fmt.Sprint(v.build)
	if ubr, ok := regDword("UBR"); ok {
		build += fmt.Sprintf(".%d", ubr)
	}
	return name + " (" + build + ")"
}

const (
	hklm        = 0x80000002
	rrfRtRegSz  = 0x2
	rrfRtDword  = 0x10
	versionPath = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
)

func regString(name string) string {
	key, _ := syscall.UTF16PtrFromString(versionPath)
	val, _ := syscall.UTF16PtrFromString(name)
	buf := make([]uint16, 64)
	size := uint32(len(buf) * 2)
	if r, _, _ := regGetValue.Call(hklm, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(val)), rrfRtRegSz, 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func regDword(name string) (uint32, bool) {
	key, _ := syscall.UTF16PtrFromString(versionPath)
	val, _ := syscall.UTF16PtrFromString(name)
	var v uint32
	size := uint32(4)
	r, _, _ := regGetValue.Call(hklm, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(val)), rrfRtDword, 0,
		uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&size)))
	return v, r == 0
}
