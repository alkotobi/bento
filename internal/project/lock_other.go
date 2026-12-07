//go:build !unix

package project

import (
	"errors"
	"os"
)

func lockFile(_ *os.File) error   { return nil }
func unlockFile(_ *os.File) error { return nil }
func isLockBusy(_ error) bool     { return errors.Is(errors.ErrUnsupported, errors.ErrUnsupported) }
