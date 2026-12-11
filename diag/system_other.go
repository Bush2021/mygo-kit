//go:build !windows

package diag

import "runtime"

func system() string { return runtime.GOOS }
