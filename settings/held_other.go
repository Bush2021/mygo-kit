//go:build !windows

package settings

func held(error) bool { return false }
