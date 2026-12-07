package project

import (
	"os"

	"bento/core/apperr"
)

func lockPath(bundlePath string) string { return bundlePath + lockSuffix }

func acquireLock(bundlePath string) (*os.File, bool, error) {
	path := lockPath(bundlePath)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, false, apperr.Wrap(apperr.ErrInternal, "open project lock", err)
	}
	if err := lockFile(f); err != nil {
		_ = f.Close()
		// Another writer holds the lock: open read-only.
		if isLockBusy(err) {
			return nil, true, nil
		}
		return nil, false, apperr.Wrap(apperr.ErrInternal, "lock project", err)
	}
	// write holder metadata best-effort
	_ = f.Truncate(0)
	_, _ = f.Seek(0, 0)
	_, _ = f.WriteString("pid=" + itoa(os.Getpid()) + "\n")
	return f, false, nil
}

func releaseLock(f *os.File) {
	if f == nil {
		return
	}
	_ = unlockFile(f)
	_ = f.Close()
}
