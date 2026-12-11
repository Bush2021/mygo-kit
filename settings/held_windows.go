package settings

import (
	"errors"
	"syscall"
)

// held tells that another program has the file open without sharing it,
// or is replacing it.
func held(err error) bool {
	return errors.Is(err, syscall.ERROR_ACCESS_DENIED) || errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.Errno(33)) // sharing, lock violation
}
